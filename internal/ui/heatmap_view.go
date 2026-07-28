package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// HeatmapModel renders a compact per-pod status grid: rows are pods, the
// status badge is colored by phase, restart count is shown alongside. This
// gives the user a one-glance view of cluster health without scrolling.
type HeatmapModel struct {
	factory   *kube.ClientFactory
	ctxName   string
	nsName    string
	pods      []corev1.Pod
	loading   bool
	err       string
	requestID uint64
	width     int
	styles    *Styles
}

type heatmapLoadedMsg struct {
	pods      []corev1.Pod
	requestID uint64
}

type heatmapErrMsg struct {
	err       error
	requestID uint64
}

func NewHeatmapModel(styles *Styles) HeatmapModel {
	return HeatmapModel{styles: styles, loading: true}
}

func (m HeatmapModel) SetFactory(f *kube.ClientFactory, ctx, ns string) HeatmapModel {
	m.factory = f
	m.ctxName = ctx
	m.nsName = ns
	return m
}

func (m HeatmapModel) SetSize(w, h int) HeatmapModel {
	m.width = w
	return m
}

func (m HeatmapModel) Load(requestID uint64) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.ctxName, m.nsName
	return func() tea.Msg {
		if factory == nil {
			return heatmapErrMsg{err: fmt.Errorf("no client factory"), requestID: requestID}
		}
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return heatmapErrMsg{err: err, requestID: requestID}
		}
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		pods, err := client.CoreV1().Pods(nsName).List(bgCtx, metav1.ListOptions{})
		if err != nil {
			return heatmapErrMsg{err: err, requestID: requestID}
		}
		var pList []corev1.Pod
		if pods != nil {
			pList = pods.Items
		}
		// Sort for stable rendering.
		sort.Slice(pList, func(i, j int) bool { return pList[i].Name < pList[j].Name })
		return heatmapLoadedMsg{pods: pList, requestID: requestID}
	}
}

func (m HeatmapModel) Update(msg tea.Msg) (HeatmapModel, tea.Cmd) {
	switch msg := msg.(type) {
	case heatmapLoadedMsg:
		m.pods = msg.pods
		m.loading = false
		return m, nil
	case heatmapErrMsg:
		m.err = msg.err.Error()
		m.loading = false
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case key.Matches(msg, DefaultKeyMap.Refresh):
			return m, m.Load(m.requestID + 1)
		}
	}
	return m, nil
}

func (m HeatmapModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading heatmap…")
	}
	if m.err != "" {
		return m.styles.ErrorSoft.Padding(1, 2).Render("Error: " + m.err)
	}
	if len(m.pods) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No pods.")
	}

	w := m.width
	if w < 20 {
		w = 80
	}
	nameW := max(w-32, 12)

	header := fmt.Sprintf("  %-*s  %-10s  %-7s  %-8s",
		nameW, "Pod", "Phase", "Restarts", "Age")
	hStyle := m.styles.TextAccent.Bold(true)
	sep := m.styles.Divider.Render(strings.Repeat("─", max(w-2, 4)))

	lines := []string{hStyle.Render(header), sep}

	for _, p := range m.pods {
		phase := podPhaseString(p)
		restarts := podRestartCount(p)
		age := "—"
		if !p.CreationTimestamp.IsZero() {
			age = time.Since(p.CreationTimestamp.Time).Round(time.Minute).String()
		}
		short := phase
		if len(short) > 10 {
			short = short[:10]
		}
		badge := badgeForPhase(m.styles, phase, false)
		name := Truncate(p.Name, nameW)
		line := fmt.Sprintf("  %-*s  %s %-*s  %-7d  %-8s",
			nameW, name,
			badge, 10-lipgloss.Width(badge), short,
			restarts, age)
		lines = append(lines, line)
	}

	hint := m.styles.TextFaint.Render("[r] refresh  [esc] back")
	lines = append(lines, "", hint)

	body := strings.Join(lines, "\n")
	return lipgloss.NewStyle().Padding(1, 1).Width(w).Render(body)
}
