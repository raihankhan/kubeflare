package ui

import (
	"io"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// NamespaceSelectedMsg is sent when the user picks a namespace.
type NamespaceSelectedMsg struct{ Namespace string }

// nsItem wraps a namespace name for bubbles/list.
type nsItem struct {
	name      string
	isCurrent bool
}

func (n nsItem) FilterValue() string { return n.name }

// nsDelegate renders namespace list rows.
type nsDelegate struct {
	itemWidth int
}

func (d nsDelegate) Height() int                             { return 1 }
func (d nsDelegate) Spacing() int                            { return 0 }
func (d nsDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d nsDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(nsItem)
	if !ok {
		return
	}

	isSel := index == m.Index()

	dot := "  "
	if item.isCurrent {
		dot = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5")).Render("● ")
	}

	label := dot + item.name
	if item.isCurrent {
		label += lipgloss.NewStyle().Foreground(lipgloss.Color("#4A3560")).Render("  ─ current")
	}

	var rendered string
	switch {
	case isSel && item.isCurrent:
		rendered = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EDE0FF")).Bold(true).
			Background(lipgloss.Color("#1A0030")).Width(d.itemWidth).
			Render(label)
	case isSel:
		rendered = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C0A0FF")).Bold(true).
			Background(lipgloss.Color("#1A0030")).Width(d.itemWidth).
			Render(label)
	case item.isCurrent:
		rendered = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#B06EF5")).Bold(true).
			Render(label)
	default:
		rendered = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#EDE0FF")).
			Render(label)
	}

	io.WriteString(w, rendered) //nolint:errcheck
}

// NamespaceListModel is the namespace-picker view.
type NamespaceListModel struct {
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

func NewNamespaceListModel(styles *Styles) NamespaceListModel {
	d := nsDelegate{itemWidth: 80}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.StatusBar = lipgloss.NewStyle().Foreground(lipgloss.Color("#6A4A8A")).Padding(0, 1)
	l.Styles.FilterCursor = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5"))
	l.FilterInput.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9370DB"))
	l.FilterInput.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EDE0FF"))

	return NamespaceListModel{list: l, styles: styles, loading: true, width: 80}
}

func (m NamespaceListModel) SetNamespaces(namespaces []string, currentNS string) NamespaceListModel {
	if len(namespaces) == 0 {
		m.loading = true
		return m
	}
	items := make([]list.Item, len(namespaces))
	for i, ns := range namespaces {
		items[i] = nsItem{name: ns, isCurrent: ns == currentNS}
	}
	m.list.SetItems(items)
	m.loading = false
	return m
}

func (m NamespaceListModel) SetSize(w, h int) NamespaceListModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(nsDelegate{itemWidth: w})
	return m
}

func (m NamespaceListModel) Init() tea.Cmd { return nil }

func (m NamespaceListModel) Update(msg tea.Msg) (NamespaceListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		if key.Matches(msg, DefaultKeyMap.Enter) {
			if item, ok := m.list.SelectedItem().(nsItem); ok {
				return m, func() tea.Msg { return NamespaceSelectedMsg{Namespace: item.name} }
			}
		}
		if key.Matches(msg, DefaultKeyMap.Back) {
			return m, func() tea.Msg { return NavigateBackMsg{} }
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m NamespaceListModel) View() string {
	if m.loading {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9370DB")).
			Padding(1, 2).
			Render("Loading namespaces…")
	}
	return m.list.View()
}

// NavigateBackMsg signals the app to pop the nav stack.
type NavigateBackMsg struct{}
