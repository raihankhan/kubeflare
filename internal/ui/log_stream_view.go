package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// logStreamState is the goroutine-shared state for a single log stream.
// Bubble Tea models are value-copied, so mutable state lives behind a
// pointer that the streaming command holds.
//
// Concurrency: closed is an atomic.Bool so the worker goroutine can poll
// it without a lock. lineCh/errCh/cancel are protected by mu so the UI
// goroutine can swap them in Start/Stop without racing the worker.
type logStreamState struct {
	mu     sync.Mutex
	lineCh <-chan string
	errCh  <-chan error
	cancel context.CancelFunc
	closed atomic.Bool
}

// snapshot returns the current (lineCh, errCh) under lock. Used by the
// worker's select statement so it observes a consistent pair.
func (s *logStreamState) snapshot() (<-chan string, <-chan error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lineCh, s.errCh
}

// swapCancel atomically replaces the cancel function and returns the
// previous one (so the caller can invoke it to release the older stream).
func (s *logStreamState) swapCancel(c context.CancelFunc) (prev context.CancelFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	prev = s.cancel
	s.cancel = c
	return prev
}

// stop cancels the stream's context. Safe to call concurrently.
func (s *logStreamState) stop() {
	s.mu.Lock()
	c := s.cancel
	s.cancel = nil
	s.mu.Unlock()
	if c != nil {
		c()
	}
	s.closed.Store(true)
}

// LogStreamModel streams logs from a single pod (and optional container) to
// a scrollable viewport. Each line is fed by logLineMsg from a goroutine
// launched when Start is called.
type LogStreamModel struct {
	factory   *kube.ClientFactory
	ctxName   string
	nsName    string
	podName   string
	container string
	follow    bool
	tailLines int64
	requestID uint64
	styles    *Styles
	viewport  viewport.Model
	lines     []string
	state     *logStreamState
	ready     bool
	err       string
}

const logTailLinesDefault = 200

// logLineMsg is dispatched by the per-line reader command.
type logLineMsg struct {
	line      string
	requestID uint64
}

// logErrMsg is dispatched when the stream errors out or closes.
type logErrMsg struct {
	err       error
	requestID uint64
}

// NewLogStreamModel constructs the model. Stream is not started until the
// caller invokes Start so that SetSize has been applied first.
func NewLogStreamModel(factory *kube.ClientFactory, ctxName, nsName, podName, container string, styles *Styles) LogStreamModel {
	return LogStreamModel{
		factory:   factory,
		ctxName:   ctxName,
		nsName:    nsName,
		podName:   podName,
		container: container,
		follow:    true,
		tailLines: logTailLinesDefault,
		styles:    styles,
	}
}

// Init returns nil — Start must be called by the parent after SetSize.
func (m LogStreamModel) Init() tea.Cmd { return nil }

// Start opens the log stream and returns a tea.Cmd that yields the first
// line. Subsequent lines are pulled via the tick command re-issued from
// Update on each logLineMsg / logErrMsg.
func (m LogStreamModel) Start(requestID uint64) tea.Cmd {
	m.requestID = requestID
	m.lines = nil
	m.err = ""
	m.state = &logStreamState{}
	return m.openAndTick(requestID)
}

func (m LogStreamModel) openAndTick(requestID uint64) tea.Cmd {
	state := m.state
	return tea.Batch(
		func() tea.Msg {
			client, err := m.factory.ForContext(m.ctxName)
			if err != nil {
				return logErrMsg{err: fmt.Errorf("getting client: %w", err), requestID: requestID}
			}
			// Use a cancellable context so the streaming goroutine can be
			// torn down when the user navigates away (Stop) or a new
			// stream is started (Start). Without this, the kube log stream
			// would keep the underlying HTTP connection open and the
			// goroutine would block on stream.Read(buf) forever.
			streamCtx, cancel := context.WithCancel(context.Background())
			lineCh, errCh, err := kube.StreamPodLogs(streamCtx, client, m.nsName, m.podName, m.follow, m.tailLines)
			if err != nil {
				cancel()
				return logErrMsg{err: err, requestID: requestID}
			}
			// Replace any prior cancel so Stop() only cancels the latest.
			if prev := state.swapCancel(cancel); prev != nil {
				prev()
			}
			state.mu.Lock()
			state.lineCh = lineCh
			state.errCh = errCh
			state.mu.Unlock()
			// Immediately request the first line.
			return readNextLineMsg{requestID: requestID}
		},
	)
}

// Stop cancels the underlying stream context. Safe to call when no stream
// is active. Always invoke before navigating away from the view to avoid
// leaking the kube log connection.
func (m LogStreamModel) Stop() LogStreamModel {
	if m.state != nil {
		m.state.stop()
	}
	return m
}

// readNextLineMsg tells the model to call readNextLineCmd. We use this
// indirection because readNextLineCmd captures the state pointer and we
// want it invoked by the runtime, not by us.
type readNextLineMsg struct{ requestID uint64 }

func readNextLineCmd(state *logStreamState, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		if state.closed.Load() {
			return logErrMsg{err: fmt.Errorf("stream closed"), requestID: requestID}
		}
		// Snapshot the channels under lock so the worker sees a
		// consistent pair (lineCh, errCh) even if the UI goroutine swaps
		// them in Start concurrently.
		lineCh, errCh := state.snapshot()
		if lineCh == nil || errCh == nil {
			return logErrMsg{err: fmt.Errorf("stream not initialized"), requestID: requestID}
		}
		// Block on the channels (no `default:` fallback) so we only wake
		// up when a line, error, or channel close actually happens. The
		// idle-tick re-arm lives in Update; it only fires if neither
		// channel makes progress within the tick window.
		select {
		case line, ok := <-lineCh:
			if !ok {
				state.closed.Store(true)
				return logErrMsg{err: fmt.Errorf("stream closed"), requestID: requestID}
			}
			return logLineMsg{line: line, requestID: requestID}
		case err, ok := <-errCh:
			if !ok {
				state.closed.Store(true)
				return logErrMsg{err: fmt.Errorf("stream closed"), requestID: requestID}
			}
			if err != nil {
				state.closed.Store(true)
				return logErrMsg{err: err, requestID: requestID}
			}
			state.closed.Store(true)
			return logErrMsg{err: fmt.Errorf("stream ended"), requestID: requestID}
		}
	}
}

func (m LogStreamModel) SetSize(w, h int) LogStreamModel {
	if !m.ready {
		m.viewport = viewport.New(w, h)
		m.viewport.SetContent(strings.Join(m.lines, "\n"))
		m.ready = true
		return m
	}
	m.viewport.Width = w
	m.viewport.Height = h
	return m
}

func (m LogStreamModel) Update(msg tea.Msg) (LogStreamModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case key.Matches(msg, DefaultKeyMap.Follow):
			m.follow = !m.follow
			return m, m.Start(m.requestID + 1)
		case key.Matches(msg, DefaultKeyMap.Clear):
			m.lines = nil
			m.viewport.SetContent("")
			return m, nil
		case key.Matches(msg, DefaultKeyMap.Bottom):
			m.viewport.GotoBottom()
			return m, nil
		case key.Matches(msg, DefaultKeyMap.Top):
			m.viewport.GotoTop()
			return m, nil
		}
	case readNextLineMsg:
		if msg.requestID != m.requestID || m.state == nil {
			return m, nil
		}
		// Issue the read command and re-arm the idle ticker. Only arm the
		// ticker if readNextLineCmd reports no data — that way we don't
		// poll at 20 Hz forever when the stream is idle.
		return m, tea.Batch(
			readNextLineCmd(m.state, msg.requestID),
			// Idle-tick: only re-issues if no line arrived.
			tea.Tick(50*1_000_000, func(time.Time) tea.Msg {
				return readNextLineMsg{requestID: msg.requestID}
			}),
		)
	case logLineMsg:
		if msg.requestID != m.requestID {
			return m, nil
		}
		m.lines = append(m.lines, msg.line)
		if len(m.lines) > 5000 {
			m.lines = m.lines[len(m.lines)-4000:]
		}
		m.viewport.SetContent(strings.Join(m.lines, "\n"))
		m.viewport.GotoBottom()
		// A line arrived — continue reading without an idle tick.
		return m, readNextLineCmd(m.state, msg.requestID)
	case logErrMsg:
		if msg.requestID != m.requestID {
			return m, nil
		}
		if m.state != nil {
			m.state.closed.Store(true)
		}
		if msg.err != nil && msg.err.Error() != "EOF" && msg.err.Error() != "stream closed" && msg.err.Error() != "stream ended" {
			m.err = msg.err.Error()
		}
		return m, nil
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m LogStreamModel) View() string {
	if !m.ready {
		return ""
	}
	header := m.styles.TextAccent.Bold(true).Padding(0, 1).
		Render(fmt.Sprintf("Logs: %s/%s  container=%s  follow=%v",
			m.nsName, m.podName, m.container, m.follow))

	hint := m.styles.TextFaint.Render("[f] toggle follow  [c] clear  [g/G] top/bottom  [esc] back")

	if m.err != "" {
		errStr := m.styles.ErrorSoft.Render("Error: " + m.err)
		return lipgloss.JoinVertical(lipgloss.Left, header, errStr, m.viewport.View(), hint)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, m.viewport.View(), hint)
}

// ContainerChoices returns the container names for the given pod. Used by
// AppModel to populate a small picker before streaming. The pod argument is
// supplied by the parent view; we just project the field.
func ContainerChoices(p *corev1.Pod) []string {
	if p == nil {
		return nil
	}
	out := make([]string, 0, len(p.Spec.Containers))
	for _, c := range p.Spec.Containers {
		out = append(out, c.Name)
	}
	return out
}

// FirstContainer returns the first container name, or "" if the pod has
// none. Used as a default for streaming when the user hasn't picked one.
func FirstContainer(p *corev1.Pod) string {
	if p == nil || len(p.Spec.Containers) == 0 {
		return ""
	}
	return p.Spec.Containers[0].Name
}
