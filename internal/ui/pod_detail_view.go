package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// PodDetailModel shows pod metadata, conditions, and per-container status.
type PodDetailModel struct {
	factory *kube.ClientFactory
	ctxName string
	nsName  string
	pod     *corev1.Pod
	events  []corev1.Event
	styles  *Styles
	width   int
	height  int
	loading bool
	err     string
}

func NewPodDetailModel(factory *kube.ClientFactory, ctxName, nsName string, pod *corev1.Pod, styles *Styles) PodDetailModel {
	m := PodDetailModel{
		factory: factory,
		ctxName: ctxName,
		nsName:  nsName,
		pod:     pod,
		styles:  styles,
		loading: true,
	}
	return m
}

func (m PodDetailModel) Init() tea.Cmd {
	return loadPodDetailCmd(m.factory, m.ctxName, m.nsName, m.pod.Name)
}

func (m PodDetailModel) SetSize(w, h int) PodDetailModel {
	m.width = w
	m.height = h
	return m
}

func (m PodDetailModel) Update(msg tea.Msg) (PodDetailModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case key.Matches(msg, DefaultKeyMap.Logs):
			if m.pod != nil {
				return m, func() tea.Msg { return PodActionMsg{Action: "logs", Pod: m.pod} }
			}
		case key.Matches(msg, DefaultKeyMap.Refresh):
			return m, loadPodDetailCmd(m.factory, m.ctxName, m.nsName, m.pod.Name)
		}
	case podDetailLoadedMsg:
		m.pod = msg.pod
		m.events = msg.events
		m.loading = false
		m.err = ""
		return m, nil
	case podDetailErrMsg:
		m.loading = false
		m.err = msg.err.Error()
		return m, nil
	}
	return m, nil
}

// podDetailLoadedMsg is the success response for pod+events fetch.
type podDetailLoadedMsg struct {
	pod    *corev1.Pod
	events []corev1.Event
}

// podDetailErrMsg is the failure response.
type podDetailErrMsg struct{ err error }

func loadPodDetailCmd(factory *kube.ClientFactory, ctxName, nsName, podName string) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return podDetailErrMsg{err: fmt.Errorf("getting client: %w", err)}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		pod, err := kube.GetPod(ctx, client, nsName, podName)
		if err != nil {
			return podDetailErrMsg{err: err}
		}
		// Events are best-effort; a missing event list shouldn't fail the whole view.
		events, _ := client.CoreV1().Events(nsName).List(ctx, metav1.ListOptions{
			FieldSelector: "involvedObject.name=" + podName + ",involvedObject.kind=Pod",
		})
		var evs []corev1.Event
		if events != nil {
			evs = events.Items
		}
		return podDetailLoadedMsg{pod: pod, events: evs}
	}
}

func (m PodDetailModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading pod details…")
	}
	if m.err != "" {
		return m.styles.ErrorSoft.Padding(1, 2).Render("Error: " + m.err)
	}
	if m.pod == nil {
		return ""
	}

	w := m.width
	if w < 20 {
		w = 80
	}
	innerW := w - 4

	header := m.styles.TextAccent.Bold(true).Padding(0, 1).Render("Pod: " + m.pod.Name)

	banner := badgeForPhase(m.styles, podPhaseString(*m.pod), false)
	headerLine := header + "  " + banner

	sec := func(title string, body string) string {
		t := m.styles.TextEmphasis.Bold(true).Render(title)
		b := m.styles.TextBright.Render(body)
		return t + "\n" + b
	}

	meta := []string{
		fmt.Sprintf("Namespace: %s", m.pod.Namespace),
		fmt.Sprintf("Node:       %s", m.pod.Spec.NodeName),
		fmt.Sprintf("Created:    %s", m.pod.CreationTimestamp.Format(time.RFC3339)),
		fmt.Sprintf("Host IP:    %s", m.pod.Status.HostIP),
		fmt.Sprintf("Pod IP:     %s", m.pod.Status.PodIP),
	}
	metaBlock := sec("Metadata", strings.Join(meta, "\n"))

	condLines := []string{}
	for _, c := range m.pod.Status.Conditions {
		condLines = append(condLines, fmt.Sprintf("  %s = %s (%s)", c.Type, c.Status, c.Message))
	}
	if len(condLines) == 0 {
		condLines = []string{"  (none)"}
	}
	condBlock := sec("Conditions", strings.Join(condLines, "\n"))

	csLines := []string{}
	for _, c := range m.pod.Status.ContainerStatuses {
		state := "—"
		if c.State.Running != nil {
			state = "Running since " + c.State.Running.StartedAt.Format(time.RFC3339)
		} else if c.State.Waiting != nil {
			state = "Waiting: " + c.State.Waiting.Reason
		} else if c.State.Terminated != nil {
			state = "Terminated: " + c.State.Terminated.Reason
		}
		csLines = append(csLines, fmt.Sprintf("  %s  image=%s  ready=%v  restarts=%d",
			c.Name, c.Image, c.Ready, c.RestartCount))
		csLines = append(csLines, fmt.Sprintf("    state: %s", state))
	}
	if len(csLines) == 0 {
		csLines = []string{"  (no containers)"}
	}
	csBlock := sec("Containers", strings.Join(csLines, "\n"))

	evLines := []string{}
	for _, e := range m.events {
		evLines = append(evLines, fmt.Sprintf("  [%s] %s: %s", e.Type, e.Reason, e.Message))
	}
	if len(evLines) == 0 {
		evLines = []string{"  (no events)"}
	}
	eventsBlock := sec("Recent Events", strings.Join(evLines, "\n"))

	hint := m.styles.TextFaint.Render("[l] logs  [r] refresh  [esc] back")
	body := strings.Join([]string{
		headerLine,
		"",
		metaBlock,
		"",
		condBlock,
		"",
		csBlock,
		"",
		eventsBlock,
		"",
		hint,
	}, "\n")

	wrapped := lipgloss.NewStyle().Width(innerW).Render(body)
	return lipgloss.NewStyle().Padding(1, 2).Render(wrapped)
}
