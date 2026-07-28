package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// RenderTopBar renders a two-line top bar:
//
//	line 1 – context ● + namespace + right-hand hints
//	line 2 – full-width separator
//
// On terminals narrower than hintMinWidth the hints block is dropped so
// the right-hand text doesn't get truncated/wrapped into noise.
const hintMinWidth = 60

func RenderTopBar(width int, ctx, ns string, theme Theme) string {
	dot := lipgloss.NewStyle().Foreground(theme.Active).Render("●")
	ctxStr := lipgloss.NewStyle().Foreground(theme.Text).Bold(true).Render(ctx)
	sep := lipgloss.NewStyle().Foreground(theme.Subtle).Render("  │  ")
	nsStr := lipgloss.NewStyle().Foreground(theme.Secondary).Render(ns)

	left := " " + dot + " " + ctxStr + sep + nsStr

	var right string
	if width >= hintMinWidth {
		right = lipgloss.NewStyle().Foreground(theme.Subtle).
			Render("[tab] nav  [?] help  [q] quit  ")
	}

	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	pad := max(width-leftW-rightW, 1)

	row1 := lipgloss.NewStyle().
		Background(theme.Surface).
		Width(width).
		Render(left + strings.Repeat(" ", pad) + right)

	row2 := lipgloss.NewStyle().
		Foreground(theme.Subtle).
		Render(strings.Repeat("─", width))

	return row1 + "\n" + row2
}
