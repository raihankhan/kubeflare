package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// DebugPodModel is a "Tools" entry point: lists pods in the current namespace
// and offers common introspection actions (logs, exec manifest, last event).
// Full interactive exec is not in scope for v1; this view is a launcher.
type DebugPodModel struct {
	factory *kube.ClientFactory
	ctxName string
	nsName  string
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

func NewDebugPodModel(styles *Styles) DebugPodModel {
	d := podDelegate{itemWidth: 80, styles: styles}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)
	return DebugPodModel{list: l, styles: styles, loading: true, width: 80}
}

func (m DebugPodModel) SetFactory(f *kube.ClientFactory, ctx, ns string) DebugPodModel {
	m.factory = f
	m.ctxName = ctx
	m.nsName = ns
	return m
}

func (m DebugPodModel) SetSize(w, h int) DebugPodModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(podDelegate{itemWidth: w, styles: m.styles})
	return m
}

func (m DebugPodModel) Init() tea.Cmd { return nil }

type debugPodLoadedMsg struct {
	pods      []corev1.Pod
	events    map[string][]corev1.Event
	requestID uint64
}
type debugPodErrMsg struct {
	err       error
	requestID uint64
}

func (m DebugPodModel) Load(requestID uint64) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.ctxName, m.nsName
	return func() tea.Msg {
		if factory == nil {
			return debugPodErrMsg{err: fmt.Errorf("no client factory"), requestID: requestID}
		}
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return debugPodErrMsg{err: err, requestID: requestID}
		}
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		pods, err := client.CoreV1().Pods(nsName).List(bgCtx, metav1.ListOptions{})
		if err != nil {
			return debugPodErrMsg{err: err, requestID: requestID}
		}
		events, err := client.CoreV1().Events(nsName).List(bgCtx, metav1.ListOptions{})
		if err != nil || events == nil {
			return debugPodLoadedMsg{
				pods:      pods.Items,
				events:    map[string][]corev1.Event{},
				requestID: requestID,
			}
		}
		byPod := map[string][]corev1.Event{}
		for _, e := range events.Items {
			if e.InvolvedObject.Kind == "Pod" {
				byPod[e.InvolvedObject.Name] = append(byPod[e.InvolvedObject.Name], e)
			}
		}
		return debugPodLoadedMsg{pods: pods.Items, events: byPod, requestID: requestID}
	}
}

func (m DebugPodModel) Update(msg tea.Msg) (DebugPodModel, tea.Cmd) {
	switch msg := msg.(type) {
	case debugPodLoadedMsg:
		m.loading = false
		items := make([]list.Item, len(msg.pods))
		for i, p := range msg.pods {
			items[i] = podItem{pod: p}
		}
		m.list.SetItems(items)
		_ = msg.events
		return m, nil
	case debugPodErrMsg:
		m.loading = false
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case key.Matches(msg, DefaultKeyMap.Enter):
			if item, ok := m.list.SelectedItem().(podItem); ok {
				return m, func() tea.Msg { return PodActionMsg{Action: "view", Pod: &item.pod} }
			}
		case key.Matches(msg, DefaultKeyMap.Logs):
			if item, ok := m.list.SelectedItem().(podItem); ok {
				return m, func() tea.Msg { return PodActionMsg{Action: "logs", Pod: &item.pod} }
			}
		case key.Matches(msg, DefaultKeyMap.Refresh):
			return m, m.Load(0)
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m DebugPodModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading tools…")
	}
	if len(m.list.Items()) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No pods in this namespace.")
	}
	hint := m.styles.TextFaint.Render("[↵] view  [l] logs  [r] refresh  [esc] back")
	return m.list.View() + "\n" + hint
}

// unused import guards
var _ = struct{}{}
