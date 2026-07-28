package ui

import (
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// NamespaceSelectedMsg is sent when the user picks a namespace.
type NamespaceSelectedMsg struct{ Namespace string }

// nsItem is a single row in the namespace picker.
type nsItem struct {
	name      string
	isCurrent bool
}

func (n nsItem) FilterValue() string { return n.name }

// nsDelegate renders one namespace row as a single line with a left accent
// bar, optional cursor marker, the namespace name, and a right-aligned
// CURRENT badge for the active namespace.
type nsDelegate struct {
	itemWidth int
	styles    *Styles
}

func (d nsDelegate) Height() int  { return 1 }
func (d nsDelegate) Spacing() int { return 0 }
func (d nsDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd {
	return nil
}

func (d nsDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(nsItem)
	if !ok {
		return
	}
	isSel := index == m.Index()
	th := d.styles.theme

	// Left edge: "  " (unselected) or "▌▸ " (selected).
	prefix := "  "
	if isSel {
		bar := lipgloss.NewStyle().Foreground(th.TextAccent).Bold(true).Render("▌")
		cursor := lipgloss.NewStyle().Foreground(th.TextAccent).Bold(true).Render("▸")
		prefix = bar + cursor + " "
	}

	var nameStyle lipgloss.Style
	switch {
	case isSel && item.isCurrent:
		nameStyle = d.styles.TextBright.Bold(true)
	case isSel:
		nameStyle = d.styles.ActiveItem
	case item.isCurrent:
		nameStyle = d.styles.TextEmphasis.Bold(true)
	default:
		nameStyle = d.styles.NormalItem
	}

	prefixW := lipgloss.Width(prefix)
	badgeW := 0
	if item.isCurrent {
		badgeW = 9 // " CURRENT "
	}
	nameBudget := d.itemWidth - prefixW - badgeW - 1
	if nameBudget < 4 {
		nameBudget = 4
	}
	name := nameStyle.Render(Truncate(item.name, nameBudget))

	badge := ""
	if item.isCurrent {
		badge = lipgloss.NewStyle().
			Foreground(th.Primary).
			Bold(true).
			Padding(0, 1).
			Render("CURRENT")
	}

	row := prefix + name
	if badge != "" {
		visibleSoFar := prefixW + lipgloss.Width(name)
		gap := d.itemWidth - visibleSoFar - lipgloss.Width(badge)
		if gap < 1 {
			gap = 1
		}
		row = row + strings.Repeat(" ", gap) + badge
	}
	row = padToWidth(row, d.itemWidth)

	if isSel {
		bg := d.styles.RowSelected.Width(d.itemWidth)
		row = bg.Render(row)
	}

	io.WriteString(w, row) //nolint:errcheck
}

// NamespaceListModel is the namespace-picker view.
type NamespaceListModel struct {
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

func NewNamespaceListModel(styles *Styles) NamespaceListModel {
	d := nsDelegate{itemWidth: 80, styles: styles}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)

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
	m.list.SetDelegate(nsDelegate{itemWidth: w, styles: m.styles})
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
		return m.styles.TextMuted.Padding(1, 2).Render("Loading namespaces…")
	}
	if len(m.list.Items()) == 0 {
		return m.styles.TextMuted.Padding(2, 4).Render("No namespaces found in this context.")
	}
	return m.list.View()
}

// NavigateBackMsg signals the app to pop the nav stack.
type NavigateBackMsg struct{}