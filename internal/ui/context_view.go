package ui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/raihankhan/kubeflare/internal/kube"
)

// ContextSelectedMsg is sent when the user chooses a context to switch to.
type ContextSelectedMsg struct{ ContextName string }

// contextItem is a single row in the context picker.
type contextItem struct {
	ctx kube.KubeContext
}

func (c contextItem) FilterValue() string { return c.ctx.Name + " " + c.ctx.Cluster }

// contextDelegate renders one context row as a single line with a left
// accent bar, optional cursor marker, the context name, and a right-aligned
// ACTIVE badge for the active context.
type contextDelegate struct {
	itemWidth int
	styles    *Styles
}

func (d contextDelegate) Height() int  { return 1 }
func (d contextDelegate) Spacing() int { return 0 }
func (d contextDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd {
	return nil
}

func (d contextDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(contextItem)
	if !ok {
		return
	}
	c := item.ctx
	isSel := index == m.Index()
	th := d.styles.theme

	// Row content: "  ▸ <name>               [ACTIVE]"
	// We build the visible segments first, then pad/trim to itemWidth.
	// Left-edge layout:
	//   unselected: "  "   (2 spaces, same as cursor width so columns align)
	//   selected:   "▌▸ "  (1 accent bar + 1 cursor glyph + 1 space)
	prefix := "  "
	if isSel {
		bar := lipgloss.NewStyle().Foreground(th.TextAccent).Bold(true).Render("▌")
		cursor := lipgloss.NewStyle().Foreground(th.TextAccent).Bold(true).Render("▸")
		prefix = bar + cursor + " "
	}

	// Name color/style by state.
	var nameStyle lipgloss.Style
	switch {
	case isSel && c.IsActive:
		nameStyle = d.styles.TextBright.Bold(true)
	case isSel:
		nameStyle = d.styles.ActiveItem
	case c.IsActive:
		nameStyle = d.styles.TextEmphasis.Bold(true)
	default:
		nameStyle = d.styles.NormalItem
	}

	// Compute budget for the name. The ACTIVE badge on the right is up to
	// ~9 visible chars (" ACTIVE "); leave room for it when present.
	prefixW := lipgloss.Width(prefix)
	badgeW := 0
	if c.IsActive {
		badgeW = 9 // " ACTIVE "
	}
	nameBudget := d.itemWidth - prefixW - badgeW - 1 // 1 = trailing space
	if nameBudget < 4 {
		nameBudget = 4
	}
	name := nameStyle.Render(Truncate(c.Name, nameBudget))

	// Right-aligned ACTIVE badge.
	badge := ""
	if c.IsActive {
		badge = lipgloss.NewStyle().
			Foreground(th.Primary).
			Bold(true).
			Padding(0, 1).
			Render("ACTIVE")
	}

	// Compose the row, then pad to itemWidth so the right edge aligns.
	row := prefix + name
	if badge != "" {
		// padToWidth accounts for ANSI escapes.
		visibleSoFar := prefixW + lipgloss.Width(name)
		gap := d.itemWidth - visibleSoFar - lipgloss.Width(badge)
		if gap < 1 {
			gap = 1
		}
		row = row + strings.Repeat(" ", gap) + badge
	}
	row = padToWidth(row, d.itemWidth)

	// Apply selection background last so it covers the full width.
	if isSel {
		bg := d.styles.RowSelected.Width(d.itemWidth)
		row = bg.Render(row)
	}

	fmt.Fprint(w, row) //nolint:errcheck
}

// ContextListModel is the context picker view.
type ContextListModel struct {
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

func NewContextListModel(styles *Styles) ContextListModel {
	d := contextDelegate{itemWidth: 80, styles: styles}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)

	return ContextListModel{list: l, styles: styles, loading: true, width: 80}
}

func (m ContextListModel) SetContexts(contexts []kube.KubeContext, _ string) ContextListModel {
	items := make([]list.Item, len(contexts))
	for i, c := range contexts {
		items[i] = contextItem{ctx: c}
	}
	m.list.SetItems(items)
	m.loading = false
	return m
}

func (m ContextListModel) SetSize(w, h int) ContextListModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(contextDelegate{itemWidth: w, styles: m.styles})
	return m
}

func (m ContextListModel) Init() tea.Cmd { return nil }

func (m ContextListModel) Update(msg tea.Msg) (ContextListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		if key.Matches(msg, DefaultKeyMap.Enter) {
			if item, ok := m.list.SelectedItem().(contextItem); ok {
				return m, func() tea.Msg { return ContextSelectedMsg{ContextName: item.ctx.Name} }
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m ContextListModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading contexts…")
	}
	if len(m.list.Items()) == 0 {
		empty := m.styles.TextMuted.Padding(2, 4).Render("No contexts found in kubeconfig.")
		hint := m.styles.TextFaint.Padding(0, 4).Render("Use \"Add Context\" from the sidebar to add one.")
		return empty + "\n" + hint
	}
	return m.list.View()
}
