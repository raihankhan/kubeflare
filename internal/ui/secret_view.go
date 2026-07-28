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

// SecretActionMsg is sent to handle actions (Add, Edit, Delete)
type SecretActionMsg struct {
	Action string // "add", "edit", "delete", "batch_delete"
	Secret *corev1.Secret
	Names  []string // for batch_delete
}

type secretItem struct {
	secret corev1.Secret
}

func (s secretItem) FilterValue() string { return s.secret.Name }

type secretDelegate struct {
	itemWidth int
	styles    *Styles
	selected  map[string]bool
}

func (d secretDelegate) Height() int                             { return 2 }
func (d secretDelegate) Spacing() int                            { return 1 }
func (d secretDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d secretDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(secretItem)
	if !ok {
		return
	}
	s := item.secret
	isSel := index == m.Index()

	marker := "  "
	if d.selected[s.Name] {
		marker = d.styles.TextAccent.Bold(true).Render("✪ ")
	} else {
		marker = "  "
	}
	name := marker + rowNameStyle(d.styles, isSel).Render(Truncate(s.Name, max(d.itemWidth-2, 1)))

	age := time.Since(s.CreationTimestamp.Time).Round(time.Minute).String()
	meta := Truncate(fmt.Sprintf("    Type: %s  |  Data keys: %d  |  Age: %s",
		s.Type, len(s.Data), age), max(d.itemWidth, 1))
	metaStr := rowMetaStyle(d.styles, isSel).Render(meta)

	if isSel {
		bg := rowBackground(d.styles, d.itemWidth)
		name = bg.Render(name)
		metaStr = bg.Render(metaStr)
	}

	fmt.Fprintf(w, "%s\n%s", name, metaStr) //nolint:errcheck
}

type SecretListModel struct {
	list     list.Model
	styles   *Styles
	loading  bool
	width    int
	selected map[string]bool // multi-select set keyed by name
}

func NewSecretListModel(styles *Styles) SecretListModel {
	d := secretDelegate{itemWidth: 80, styles: styles, selected: map[string]bool{}}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)

	return SecretListModel{list: l, styles: styles, loading: true, width: 80, selected: map[string]bool{}}
}

// ToggleSelection flips whether the currently-highlighted secret is in
// the multi-select set.
func (m SecretListModel) ToggleSelection() SecretListModel {
	if item, ok := m.list.SelectedItem().(secretItem); ok {
		if m.selected[item.secret.Name] {
			delete(m.selected, item.secret.Name)
		} else {
			m.selected[item.secret.Name] = true
		}
	}
	return m
}

// ClearSelection empties the multi-select set.
func (m SecretListModel) ClearSelection() SecretListModel {
	m.selected = map[string]bool{}
	return m
}

// SelectionCount returns the number of selected secrets.
func (m SecretListModel) SelectionCount() int { return len(m.selected) }

// SelectionNames returns the names selected (in unspecified order).
func (m SecretListModel) SelectionNames() []string {
	names := make([]string, 0, len(m.selected))
	for n := range m.selected {
		names = append(names, n)
	}
	return names
}

func (m SecretListModel) SetSecrets(secrets []corev1.Secret) SecretListModel {
	items := make([]list.Item, len(secrets))
	for i, s := range secrets {
		items[i] = secretItem{secret: s}
	}
	m.list.SetItems(items)
	m.loading = false
	// Drop selection entries that no longer exist.
	pruneSelection(m.selected, secrets, func(s corev1.Secret) string { return s.Name })
	return m
}

// pruneSelection keeps only selection entries whose keys still exist.
func pruneSelection[T any](selected map[string]bool, items []T, key func(T) string) {
	live := map[string]bool{}
	for _, it := range items {
		live[key(it)] = true
	}
	for k := range selected {
		if !live[k] {
			delete(selected, k)
		}
	}
}

func (m SecretListModel) SetSize(w, h int) SecretListModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(secretDelegate{itemWidth: w, styles: m.styles, selected: m.selected})
	return m
}

// Items returns the raw secret slice currently in the list. Used by the
// palette to build search entries without firing extra API calls.
func (m SecretListModel) Items() []corev1.Secret {
	items := m.list.Items()
	out := make([]corev1.Secret, 0, len(items))
	for _, it := range items {
		if si, ok := it.(secretItem); ok {
			out = append(out, si.secret)
		}
	}
	return out
}

// SelectByName moves the cursor to the first item whose name matches.
// Returns false if no such item exists.
func (m SecretListModel) SelectByName(name string) bool {
	items := m.list.Items()
	for i, it := range items {
		if si, ok := it.(secretItem); ok && si.secret.Name == name {
			m.list.Select(i)
			return true
		}
	}
	return false
}

func (m SecretListModel) Init() tea.Cmd { return nil }

func (m SecretListModel) Update(msg tea.Msg) (SecretListModel, tea.Cmd) {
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
			return m, func() tea.Msg { return SecretActionMsg{Action: "add"} }
		case key.Matches(msg, DefaultKeyMap.MultiSelect):
			m = m.ToggleSelection()
			return m, nil
		case key.Matches(msg, DefaultKeyMap.BatchDelete):
			names := m.SelectionNames()
			if len(names) > 0 {
				return m, func() tea.Msg { return SecretActionMsg{Action: "batch_delete", Names: names} }
			}
		case key.Matches(msg, DefaultKeyMap.Edit):
			if item, ok := m.list.SelectedItem().(secretItem); ok {
				return m, func() tea.Msg { return SecretActionMsg{Action: "edit", Secret: &item.secret} }
			}
		case key.Matches(msg, DefaultKeyMap.Delete):
			if item, ok := m.list.SelectedItem().(secretItem); ok {
				return m, func() tea.Msg { return SecretActionMsg{Action: "delete", Secret: &item.secret} }
			}
		case key.Matches(msg, DefaultKeyMap.YAML):
			if item, ok := m.list.SelectedItem().(secretItem); ok {
				return m, func() tea.Msg { return ShowYAMLMsg{Kind: "Secret", Name: item.secret.Name} }
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m SecretListModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading secrets…")
	}
	if len(m.list.Items()) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No secrets found in this namespace. Press 'a' to add one.")
	}
	if n := m.SelectionCount(); n > 0 {
		// Overlay the selection count on top of the list's own status bar.
		// The list bubbles.StatusBarItem already shows filter/total; this
		// gives the user feedback that there are N secrets "armed" for
		// batch delete.
		sel := m.styles.TextAccent.Bold(true).Render(fmt.Sprintf("  ✪ %d selected", n))
		return m.list.View() + sel
	}
	return m.list.View()
}
