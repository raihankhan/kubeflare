package ui

import (
	"fmt"
	"io"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

// PodActionMsg mirrors SecretActionMsg for the pod list.
type PodActionMsg struct {
	Action string // "view", "logs", "delete", "batch_delete"
	Pod    *corev1.Pod
	Names  []string // for batch_delete
}

type podItem struct {
	pod corev1.Pod
}

func (p podItem) FilterValue() string { return p.pod.Name }

type podDelegate struct {
	itemWidth int
	styles    *Styles
	selected  map[string]bool
}

func (d podDelegate) Height() int                             { return 2 }
func (d podDelegate) Spacing() int                            { return 1 }
func (d podDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d podDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(podItem)
	if !ok {
		return
	}
	p := item.pod
	isSel := index == m.Index()

	phase := podPhaseString(p)
	ready := podReadyCount(p)
	restarts := podRestartCount(p)

	marker := "  "
	if d.selected[p.Name] {
		marker = d.styles.TextAccent.Bold(true).Render("✪ ")
	}
	name := marker + rowNameStyle(d.styles, isSel).Render(Truncate(p.Name, max(d.itemWidth-2, 1)))
	badge := badgeForPhase(d.styles, phase, isSel)
	name = name + " " + badge

	age := "—"
	if !p.CreationTimestamp.IsZero() {
		age = time.Since(p.CreationTimestamp.Time).Round(time.Minute).String()
	}
	meta := Truncate(fmt.Sprintf("    Phase: %s  |  Ready: %d  |  Restarts: %d  |  Age: %s",
		phase, ready, restarts, age), max(d.itemWidth, 1))
	metaStr := rowMetaStyle(d.styles, isSel).Render(meta)

	if isSel {
		bg := rowBackground(d.styles, d.itemWidth)
		name = bg.Render(name)
		metaStr = bg.Render(metaStr)
	}

	fmt.Fprintf(w, "%s\n%s", name, metaStr) //nolint:errcheck
}

// badgeForPhase renders a small colored status blob for a pod phase.
// All colors come from the active theme; nothing is hardcoded.
func badgeForPhase(styles *Styles, phase string, isSel bool) string {
	pad := lipgloss.NewStyle().Padding(0, 1).Bold(true)
	th := styles.theme
	var fg, bg lipgloss.Color
	switch phase {
	case "Running":
		if isSel {
			fg, bg = th.BadgeRunningFgSel, th.BadgeRunningBgSel
		} else {
			fg, bg = th.BadgeRunningFg, th.BadgeRunningBg
		}
	case "Pending":
		if isSel {
			fg, bg = th.BadgePendingFgSel, th.BadgePendingBgSel
		} else {
			fg, bg = th.BadgePendingFg, th.BadgePendingBg
		}
	case "Succeeded":
		if isSel {
			fg, bg = th.BadgeDoneFgSel, th.BadgeDoneBgSel
		} else {
			fg, bg = th.BadgeDoneFg, th.BadgeDoneBg
		}
	case "Failed":
		if isSel {
			fg, bg = th.BadgeFailedFgSel, th.BadgeFailedBgSel
		} else {
			fg, bg = th.BadgeFailedFg, th.BadgeFailedBg
		}
	default:
		if isSel {
			fg, bg = th.BadgeUnknownFgSel, th.BadgeUnknownBgSel
		} else {
			fg, bg = th.BadgeUnknownFg, th.BadgeUnknownBg
		}
	}
	return pad.Foreground(fg).Background(bg).Render(phaseOrDone(phase))
}

// phaseOrDone maps the "Succeeded" phase to a shorter "Done" label.
func phaseOrDone(phase string) string {
	if phase == "Succeeded" {
		return "Done"
	}
	return phase
}

// podPhaseString returns a human-friendly phase string for a pod.
func podPhaseString(p corev1.Pod) string {
	if p.Status.Phase != "" {
		return string(p.Status.Phase)
	}
	if p.Status.Reason != "" {
		return p.Status.Reason
	}
	return "Unknown"
}

func podReadyCount(p corev1.Pod) int {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			if c.Status == corev1.ConditionTrue {
				return len(p.Spec.Containers)
			}
			return 0
		}
	}
	return 0
}

func podRestartCount(p corev1.Pod) int {
	total := 0
	for _, c := range p.Status.ContainerStatuses {
		total += int(c.RestartCount)
	}
	return total
}

// PodListModel is the pod list view.
type PodListModel struct {
	list     list.Model
	styles   *Styles
	loading  bool
	width    int
	selected map[string]bool
}

func NewPodListModel(styles *Styles) PodListModel {
	d := podDelegate{itemWidth: 80, styles: styles, selected: map[string]bool{}}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)

	return PodListModel{list: l, styles: styles, loading: true, width: 80, selected: map[string]bool{}}
}

func (m PodListModel) ToggleSelection() PodListModel {
	if item, ok := m.list.SelectedItem().(podItem); ok {
		if m.selected[item.pod.Name] {
			delete(m.selected, item.pod.Name)
		} else {
			m.selected[item.pod.Name] = true
		}
	}
	return m
}

func (m PodListModel) ClearSelection() PodListModel {
	m.selected = map[string]bool{}
	return m
}

func (m PodListModel) SelectionCount() int { return len(m.selected) }

func (m PodListModel) SelectionNames() []string {
	names := make([]string, 0, len(m.selected))
	for n := range m.selected {
		names = append(names, n)
	}
	return names
}

func (m PodListModel) SetPods(pods []corev1.Pod) PodListModel {
	items := make([]list.Item, len(pods))
	for i, p := range pods {
		items[i] = podItem{pod: p}
	}
	m.list.SetItems(items)
	m.loading = false
	pruneSelection(m.selected, pods, func(p corev1.Pod) string { return p.Name })
	return m
}

func (m PodListModel) SetSize(w, h int) PodListModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(podDelegate{itemWidth: w, styles: m.styles, selected: m.selected})
	return m
}

// Items returns the raw pod slice currently in the list. Used by the
// palette to build search entries without firing extra API calls.
func (m PodListModel) Items() []corev1.Pod {
	items := m.list.Items()
	out := make([]corev1.Pod, 0, len(items))
	for _, it := range items {
		if pi, ok := it.(podItem); ok {
			out = append(out, pi.pod)
		}
	}
	return out
}

// SelectByName moves the cursor to the first item whose name matches.
// Returns false if no such item exists.
func (m PodListModel) SelectByName(name string) bool {
	items := m.list.Items()
	for i, it := range items {
		if pi, ok := it.(podItem); ok && pi.pod.Name == name {
			m.list.Select(i)
			return true
		}
	}
	return false
}

func (m PodListModel) Init() tea.Cmd { return nil }

func (m PodListModel) Update(msg tea.Msg) (PodListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		switch {
		case key.Matches(msg, DefaultKeyMap.Enter):
			if item, ok := m.list.SelectedItem().(podItem); ok {
				return m, func() tea.Msg { return PodActionMsg{Action: "view", Pod: &item.pod} }
			}
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case key.Matches(msg, DefaultKeyMap.Logs):
			if item, ok := m.list.SelectedItem().(podItem); ok {
				return m, func() tea.Msg { return PodActionMsg{Action: "logs", Pod: &item.pod} }
			}
		case key.Matches(msg, DefaultKeyMap.MultiSelect):
			m = m.ToggleSelection()
			return m, nil
		case key.Matches(msg, DefaultKeyMap.BatchDelete):
			names := m.SelectionNames()
			if len(names) > 0 {
				return m, func() tea.Msg { return PodActionMsg{Action: "batch_delete", Names: names} }
			}
		case key.Matches(msg, DefaultKeyMap.Delete):
			if item, ok := m.list.SelectedItem().(podItem); ok {
				return m, func() tea.Msg { return PodActionMsg{Action: "delete", Pod: &item.pod} }
			}
		case key.Matches(msg, DefaultKeyMap.YAML):
			if item, ok := m.list.SelectedItem().(podItem); ok {
				return m, func() tea.Msg { return ShowYAMLMsg{Kind: "Pod", Name: item.pod.Name} }
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m PodListModel) SelectedPod() *corev1.Pod {
	if item, ok := m.list.SelectedItem().(podItem); ok {
		p := item.pod
		return &p
	}
	return nil
}

func (m PodListModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading pods…")
	}
	if len(m.list.Items()) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No pods in this namespace.")
	}
	if n := m.SelectionCount(); n > 0 {
		sel := m.styles.TextAccent.Bold(true).Render(fmt.Sprintf("  ✪ %d selected", n))
		return m.list.View() + sel
	}
	return m.list.View()
}
