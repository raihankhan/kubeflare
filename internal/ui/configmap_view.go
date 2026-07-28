package ui

import (
	"fmt"
	"io"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	corev1 "k8s.io/api/core/v1"
)

type ConfigMapActionMsg struct {
	Action    string // "add", "edit", "delete", "batch_delete"
	ConfigMap *corev1.ConfigMap
	Names     []string // for batch_delete
}

type configMapItem struct {
	cm corev1.ConfigMap
}

func (s configMapItem) FilterValue() string { return s.cm.Name }

type configMapDelegate struct {
	itemWidth int
	styles    *Styles
	selected  map[string]bool
}

func (d configMapDelegate) Height() int                             { return 2 }
func (d configMapDelegate) Spacing() int                            { return 1 }
func (d configMapDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d configMapDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(configMapItem)
	if !ok {
		return
	}
	cm := item.cm
	isSel := index == m.Index()

	marker := "  "
	if d.selected[cm.Name] {
		marker = d.styles.TextAccent.Bold(true).Render("✪ ")
	}
	name := marker + rowNameStyle(d.styles, isSel).Render(Truncate(cm.Name, max(d.itemWidth-2, 1)))

	age := time.Since(cm.CreationTimestamp.Time).Round(time.Minute).String()
	meta := Truncate(fmt.Sprintf("    Data keys: %d  |  Age: %s", len(cm.Data), age), max(d.itemWidth, 1))
	metaStr := rowMetaStyle(d.styles, isSel).Render(meta)

	if isSel {
		bg := rowBackground(d.styles, d.itemWidth)
		name = bg.Render(name)
		metaStr = bg.Render(metaStr)
	}

	fmt.Fprintf(w, "%s\n%s", name, metaStr) //nolint:errcheck
}

type ConfigMapListModel struct {
	list     list.Model
	styles   *Styles
	loading  bool
	width    int
	selected map[string]bool
}

func NewConfigMapListModel(styles *Styles) ConfigMapListModel {
	d := configMapDelegate{itemWidth: 80, styles: styles, selected: map[string]bool{}}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)

	return ConfigMapListModel{list: l, styles: styles, loading: true, width: 80, selected: map[string]bool{}}
}

func (m ConfigMapListModel) ToggleSelection() ConfigMapListModel {
	if item, ok := m.list.SelectedItem().(configMapItem); ok {
		if m.selected[item.cm.Name] {
			delete(m.selected, item.cm.Name)
		} else {
			m.selected[item.cm.Name] = true
		}
	}
	return m
}

func (m ConfigMapListModel) ClearSelection() ConfigMapListModel {
	m.selected = map[string]bool{}
	return m
}

func (m ConfigMapListModel) SelectionCount() int { return len(m.selected) }

func (m ConfigMapListModel) SelectionNames() []string {
	names := make([]string, 0, len(m.selected))
	for n := range m.selected {
		names = append(names, n)
	}
	return names
}

func (m ConfigMapListModel) SetConfigMaps(configMaps []corev1.ConfigMap) ConfigMapListModel {
	items := make([]list.Item, len(configMaps))
	for i, cm := range configMaps {
		items[i] = configMapItem{cm: cm}
	}
	m.list.SetItems(items)
	m.loading = false
	pruneSelection(m.selected, configMaps, func(cm corev1.ConfigMap) string { return cm.Name })
	return m
}

func (m ConfigMapListModel) SetSize(w, h int) ConfigMapListModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(configMapDelegate{itemWidth: w, styles: m.styles, selected: m.selected})
	return m
}

// Items returns the raw configmap slice currently in the list. Used by
// the palette to build search entries without firing extra API calls.
func (m ConfigMapListModel) Items() []corev1.ConfigMap {
	items := m.list.Items()
	out := make([]corev1.ConfigMap, 0, len(items))
	for _, it := range items {
		if ci, ok := it.(configMapItem); ok {
			out = append(out, ci.cm)
		}
	}
	return out
}

// SelectByName moves the cursor to the first item whose name matches.
// Returns false if no such item exists.
func (m ConfigMapListModel) SelectByName(name string) bool {
	items := m.list.Items()
	for i, it := range items {
		if ci, ok := it.(configMapItem); ok && ci.cm.Name == name {
			m.list.Select(i)
			return true
		}
	}
	return false
}

func (m ConfigMapListModel) Init() tea.Cmd { return nil }

func (m ConfigMapListModel) Update(msg tea.Msg) (ConfigMapListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		if key.Matches(msg, DefaultKeyMap.Back) {
			return m, func() tea.Msg { return NavigateBackMsg{} }
		}
		switch {
		case key.Matches(msg, DefaultKeyMap.Add):
			return m, func() tea.Msg { return ConfigMapActionMsg{Action: "add"} }
		case key.Matches(msg, DefaultKeyMap.MultiSelect):
			m = m.ToggleSelection()
			return m, nil
		case key.Matches(msg, DefaultKeyMap.BatchDelete):
			names := m.SelectionNames()
			if len(names) > 0 {
				return m, func() tea.Msg { return ConfigMapActionMsg{Action: "batch_delete", Names: names} }
			}
		case key.Matches(msg, DefaultKeyMap.Edit):
			if item, ok := m.list.SelectedItem().(configMapItem); ok {
				return m, func() tea.Msg { return ConfigMapActionMsg{Action: "edit", ConfigMap: &item.cm} }
			}
		case key.Matches(msg, DefaultKeyMap.Delete):
			if item, ok := m.list.SelectedItem().(configMapItem); ok {
				return m, func() tea.Msg { return ConfigMapActionMsg{Action: "delete", ConfigMap: &item.cm} }
			}
		case key.Matches(msg, DefaultKeyMap.YAML):
			if item, ok := m.list.SelectedItem().(configMapItem); ok {
				return m, func() tea.Msg { return ShowYAMLMsg{Kind: "ConfigMap", Name: item.cm.Name} }
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m ConfigMapListModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading configmaps…")
	}
	if len(m.list.Items()) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No configmaps found. Press 'a' to add one.")
	}
	if n := m.SelectionCount(); n > 0 {
		sel := m.styles.TextAccent.Bold(true).Render(fmt.Sprintf("  ✪ %d selected", n))
		return m.list.View() + sel
	}
	return m.list.View()
}
