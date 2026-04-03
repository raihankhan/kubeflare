package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── nav table ──────────────────────────────────────────────────────────────

type navEntry struct {
	label     string
	view      ViewState
	available bool
	divider   bool
}

var navEntries = []navEntry{
	{label: "Contexts", view: ViewContextList, available: true},
	{label: "Add Context", view: ViewAddContext, available: true},
	{label: "Namespaces", view: ViewNamespaceList, available: true},
	{divider: true},
	{label: "Pods", view: ViewPodList},
	{label: "Secrets", view: ViewSecretList, available: true},
	{label: "ConfigMaps", view: ViewConfigMapList},
	{label: "Port Forwards", view: ViewPortForward},
	{label: "Tools", view: ViewDebugPod},
	{label: "RBAC", view: ViewRBAC},
	{label: "Heatmap", view: ViewHeatmap},
	{label: "Multi-Watch", view: ViewMultiWatch},
}

// ── model ──────────────────────────────────────────────────────────────────

// SidebarSelectedMsg is sent when the user selects a sidebar nav item.
type SidebarSelectedMsg struct{ View ViewState }

// SidebarModel is the manually-rendered left navigation panel.
type SidebarModel struct {
	cursor  int
	current ViewState
	focused bool
	width   int
	height  int
	styles  *Styles
}

func NewSidebarModel(styles *Styles) SidebarModel {
	return SidebarModel{cursor: 0, styles: styles}
}

func (s SidebarModel) SetCurrent(v ViewState) SidebarModel {
	s.current = v
	for i, e := range navEntries {
		if e.view == v {
			s.cursor = i
			break
		}
	}
	return s
}

func (s SidebarModel) SetFocused(f bool) SidebarModel {
	s.focused = f
	return s
}

func (s SidebarModel) SetSize(w, h int) SidebarModel {
	s.width = w
	s.height = h
	return s
}

func (s SidebarModel) Init() tea.Cmd { return nil }

func (s SidebarModel) Update(msg tea.Msg) (SidebarModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Up):
			s.cursor = moveCursor(s.cursor, -1)
		case key.Matches(msg, DefaultKeyMap.Down):
			s.cursor = moveCursor(s.cursor, 1)
		case key.Matches(msg, DefaultKeyMap.Enter):
			if e := navEntries[s.cursor]; !e.divider && e.available {
				return s, func() tea.Msg { return SidebarSelectedMsg{View: e.view} }
			}
		}
	}
	return s, nil
}

// moveCursor finds the next non-divider item in the given direction.
func moveCursor(cur, delta int) int {
	next := cur + delta
	for next >= 0 && next < len(navEntries) {
		if !navEntries[next].divider {
			return next
		}
		next += delta
	}
	return cur
}

// ── view ──────────────────────────────────────────────────────────────────

func (s SidebarModel) View() string {
	if s.width == 0 {
		return ""
	}
	innerW := s.width // right border added by outer style (+1)

	col := func(hex string) lipgloss.Color { return lipgloss.Color(hex) }
	txt := func(hex, content string) string {
		return lipgloss.NewStyle().Foreground(col(hex)).Render(content)
	}
	bold := func(hex, content string) string {
		return lipgloss.NewStyle().Foreground(col(hex)).Bold(true).Render(content)
	}
	fill := func(hex, content string) string {
		return lipgloss.NewStyle().Foreground(col(hex)).Width(innerW).Render(content)
	}

	// ── header ──
	title := lipgloss.NewStyle().
		Foreground(col("#C0A0FF")).Bold(true).
		Width(innerW).Padding(0, 1).
		Render("⚡ KUBEFLARE")

	version := lipgloss.NewStyle().
		Foreground(col("#4A3560")).
		Width(innerW).Padding(0, 1).
		Render(AppVersion)

	borderColor := "#3A2550"
	if s.focused {
		borderColor = "#9370DB"
	}
	sepLabel := ""
	if s.focused {
		sepLabel = " NAV "
	}
	sepLine := buildSepLine(innerW, sepLabel, borderColor)

	lines := []string{title, version, sepLine, ""}

	// ── nav entries ──
	for i, e := range navEntries {
		if e.divider {
			d := lipgloss.NewStyle().
				Foreground(col("#2A1540")).
				Width(innerW).
				Render(" " + strings.Repeat("·", innerW-2))
			lines = append(lines, d)
			continue
		}

		isCursor := s.focused && i == s.cursor
		isCurrent := e.view == s.current

		marker := "  "
		if isCurrent {
			marker = txt("#B06EF5", "◆ ")
		}
		if isCursor {
			marker = bold("#C0A0FF", "▸ ")
		}

		label := " " + marker + e.label

		var line string
		switch {
		case !e.available:
			line = fill("#3A2550", label)
		case isCursor && isCurrent:
			line = lipgloss.NewStyle().
				Foreground(col("#EDE0FF")).
				Background(col("#2A1540")).
				Bold(true).Width(innerW).
				Render(label)
		case isCursor:
			line = lipgloss.NewStyle().
				Foreground(col("#C0A0FF")).
				Background(col("#1F1030")).
				Width(innerW).
				Render(label)
		case isCurrent:
			line = lipgloss.NewStyle().
				Foreground(col("#B06EF5")).Bold(true).
				Width(innerW).Render(label)
		default:
			line = fill("#9370DB", label)
		}
		lines = append(lines, line)
	}

	content := strings.Join(lines, "\n")

	return lipgloss.NewStyle().
		Width(innerW).
		Height(s.height).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(col(borderColor)).
		Render(content)
}

// buildSepLine renders a horizontal separator with an optional centered label.
func buildSepLine(width int, label, color string) string {
	if label == "" {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).
			Render(strings.Repeat("─", width))
	}
	side := (width - len(label)) / 2
	if side < 0 {
		side = 0
	}
	right := width - side - len(label)
	if right < 0 {
		right = 0
	}
	line := strings.Repeat("─", side) + label + strings.Repeat("─", right)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(line)
}
