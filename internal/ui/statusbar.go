package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// KeyHint is a single key → description entry shown in the status bar.
type KeyHint struct {
	Key  string
	Desc string
}

// RenderStatusBar renders the bottom status bar.
// When msg is non-empty it takes the full width; otherwise key hints are shown.
func RenderStatusBar(width int, msg string, isErr bool, hints []KeyHint, theme Theme) string {
	var content string

	if msg != "" {
		style := lipgloss.NewStyle().Foreground(theme.Text)
		if isErr {
			style = lipgloss.NewStyle().Foreground(theme.Error).Bold(true)
		}
		content = " " + style.Render(msg)
	} else {
		var parts []string
		for _, h := range hints {
			key := lipgloss.NewStyle().Foreground(theme.Primary).Bold(true).Render("[" + h.Key + "]")
			desc := lipgloss.NewStyle().Foreground(theme.Subtle).Render(" " + h.Desc)
			parts = append(parts, key+desc)
		}
		content = " " + strings.Join(parts, "  ")
	}

	return lipgloss.NewStyle().
		Background(theme.Surface).
		Width(width).
		Render(content)
}

// DefaultHints returns the standard key hints for list views.
func DefaultHints() []KeyHint {
	return []KeyHint{
		{Key: "↑↓/jk", Desc: "navigate"},
		{Key: "/", Desc: "search"},
		{Key: "↵", Desc: "select"},
		{Key: "space", Desc: "select"},
		{Key: "X", Desc: "del N"},
		{Key: "^k", Desc: "palette"},
		{Key: "u", Desc: "undo"},
		{Key: "esc", Desc: "back"},
		{Key: "⌥←", Desc: "back"},
		{Key: "q", Desc: "quit"},
	}
}
