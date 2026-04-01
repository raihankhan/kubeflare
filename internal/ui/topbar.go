package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderTopBar renders a two-line top bar:
//   line 1 – context ● + namespace + right-hand hints
//   line 2 – full-width separator
func RenderTopBar(width int, ctx, ns string, theme Theme) string {
	dot := lipgloss.NewStyle().Foreground(theme.Active).Render("●")
	ctxStr := lipgloss.NewStyle().Foreground(theme.Text).Bold(true).Render(ctx)
	sep := lipgloss.NewStyle().Foreground(theme.Subtle).Render("  │  ")
	nsStr := lipgloss.NewStyle().Foreground(theme.Secondary).Render(ns)

	left := " " + dot + " " + ctxStr + sep + nsStr

	hints := lipgloss.NewStyle().Foreground(theme.Subtle).
		Render("[tab] nav  [?] help  [q] quit  ")

	leftW := lipgloss.Width(left)
	hintsW := lipgloss.Width(hints)
	pad := width - leftW - hintsW
	if pad < 1 {
		pad = 1
	}

	row1 := lipgloss.NewStyle().
		Background(theme.Surface).
		Width(width).
		Render(left + strings.Repeat(" ", pad) + hints)

	row2 := lipgloss.NewStyle().
		Foreground(theme.Subtle).
		Render(strings.Repeat("─", width))

	return row1 + "\n" + row2
}
