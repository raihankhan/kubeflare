package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	AppVersion = "v0.1.0"
	Subtitle   = "Kubernetes TUI for terminal ninjas"
)

// bannerLines is the KUBEFLARE ASCII art in ANSI Shadow font style.
var bannerLines = []string{
	` ██╗  ██╗██╗   ██╗██████╗ ███████╗███████╗██╗      █████╗ ██████╗ ███████╗`,
	` ██║ ██╔╝██║   ██║██╔══██╗██╔════╝██╔════╝██║     ██╔══██╗██╔══██╗██╔════╝`,
	` █████╔╝ ██║   ██║██████╔╝█████╗  █████╗  ██║     ███████║██████╔╝█████╗  `,
	` ██╔═██╗ ██║   ██║██╔══██╗██╔══╝  ██╔══╝  ██║     ██╔══██║██╔══██╗██╔══╝  `,
	` ██║  ██╗╚██████╔╝██████╔╝███████╗██║     ███████╗██║  ██║██║  ██║███████╗`,
	` ╚═╝  ╚═╝ ╚═════╝ ╚═════╝ ╚══════╝╚═╝     ╚══════╝╚═╝  ╚═╝╚═╝  ╚═╝╚══════╝`,
}

// RenderBanner returns the colored ASCII art without any container.
func RenderBanner() string {
	var rows []string
	for i, line := range bannerLines {
		color := BannerGradient[i%len(BannerGradient)]
		rows = append(rows, lipgloss.NewStyle().Foreground(color).Bold(true).Render(line))
	}
	return strings.Join(rows, "\n")
}

// RenderGreeting renders the full splash screen.
//
// spinnerView  – the current spinner frame string
// loaded       – true once contexts have been fetched
func RenderGreeting(width, height int, theme Theme, spinnerView string, loaded bool) string {
	banner := RenderBanner()
	bannerW := lipgloss.Width(bannerLines[0]) // visible width of one banner row

	sub := lipgloss.NewStyle().Foreground(theme.Secondary).Bold(true).Render(Subtitle)
	ver := lipgloss.NewStyle().Foreground(theme.Subtle).Render(AppVersion)

	divider := lipgloss.NewStyle().Foreground(theme.Subtle).Render(strings.Repeat("─", bannerW))

	var statusLine string
	if !loaded {
		spinStr := lipgloss.NewStyle().Foreground(theme.Primary).Render(spinnerView)
		labelStr := lipgloss.NewStyle().Foreground(theme.Subtle).Render(" loading from kubeconfig…")
		statusLine = spinStr + labelStr
	} else {
		statusLine = lipgloss.NewStyle().Foreground(theme.Subtle).Render("▸  press any key to continue")
	}

	centerOf := func(s string) string {
		return lipgloss.NewStyle().Width(bannerW).Align(lipgloss.Center).Render(s)
	}

	inner := banner +
		"\n\n" + divider +
		"\n\n" + centerOf(sub) +
		"\n" + centerOf(ver) +
		"\n\n" + centerOf(statusLine)

	// Only use the bordered box when the terminal is wide enough.
	// bannerW + 2 (padding each side) + 2 (border each side) = bannerW + 6
	if width >= bannerW+6 {
		box := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(theme.Primary).
			Padding(1, 2).
			Render(inner)

		return lipgloss.NewStyle().
			Width(width).
			Height(height).
			Align(lipgloss.Center, lipgloss.Center).
			Render(box)
	}

	// Narrow terminal fallback – no box.
	fallback := banner + "\n\n" + sub + "\n" + ver + "\n\n" + statusLine
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		Align(lipgloss.Center, lipgloss.Center).
		Render(fallback)
}
