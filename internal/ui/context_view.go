package ui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/raihankhan/kubeflare/internal/kube"
)

// ContextSelectedMsg is sent when the user chooses a context to switch to.
type ContextSelectedMsg struct{ ContextName string }

// contextItem wraps kube.KubeContext for the bubbles/list.
type contextItem struct {
	ctx kube.KubeContext
}

func (c contextItem) FilterValue() string { return c.ctx.Name }

// contextDelegate renders context list rows.
type contextDelegate struct {
	itemWidth int
}

func (d contextDelegate) Height() int                             { return 2 }
func (d contextDelegate) Spacing() int                            { return 1 }
func (d contextDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d contextDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(contextItem)
	if !ok {
		return
	}
	c := item.ctx
	isSel := index == m.Index()

	// ── line 1: name ────────────────────────────────────────────────────────
	dot := "  "
	if c.IsActive {
		dot = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5")).Render("● ")
	}

	var nameStyle lipgloss.Style
	switch {
	case isSel && c.IsActive:
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EDE0FF")).Bold(true)
	case isSel:
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#C0A0FF")).Bold(true)
	case c.IsActive:
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5")).Bold(true)
	default:
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EDE0FF"))
	}

	name := dot + nameStyle.Render(c.Name)
	if c.IsActive {
		name += lipgloss.NewStyle().Foreground(lipgloss.Color("#4A3560")).Render("  ─ active")
	}

	// ── line 2: metadata ─────────────────────────────────────────────────────
	nsLabel := lipgloss.NewStyle().Foreground(lipgloss.Color("#9370DB")).Render("ns: " + c.Namespace)
	serverLabel := ""
	if c.Server != "" {
		serverLabel = lipgloss.NewStyle().Foreground(lipgloss.Color("#4A3560")).
			Render("  " + truncate(c.Server, 50))
	}
	meta := "    " + nsLabel + serverLabel

	// ── selection highlight (full row background) ────────────────────────────
	if isSel {
		bg := lipgloss.NewStyle().Background(lipgloss.Color("#1A0030")).Width(d.itemWidth)
		name = bg.Render(name)
		meta = bg.Render(meta)
	}

	fmt.Fprintf(w, "%s\n%s", name, meta) //nolint:errcheck
}

// ContextListModel is the main context-picker view.
type ContextListModel struct {
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

func NewContextListModel(styles *Styles) ContextListModel {
	d := contextDelegate{itemWidth: 80}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.StatusBar = lipgloss.NewStyle().Foreground(lipgloss.Color("#6A4A8A")).Padding(0, 1)
	l.Styles.FilterCursor = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5"))
	l.FilterInput.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9370DB"))
	l.FilterInput.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EDE0FF"))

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
	m.list.SetDelegate(contextDelegate{itemWidth: w})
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
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9370DB")).
			Padding(1, 2).
			Render("Loading contexts…")
	}
	return m.list.View()
}

// truncate shortens a string to n visible runes with a trailing ellipsis.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
