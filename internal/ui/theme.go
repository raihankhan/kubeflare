package ui

import "github.com/charmbracelet/lipgloss"

// Theme defines the color palette for a kubeflare color scheme.
type Theme struct {
	Name      string
	BG        lipgloss.Color
	Surface   lipgloss.Color
	Primary   lipgloss.Color
	Secondary lipgloss.Color
	Text      lipgloss.Color
	Subtle    lipgloss.Color
	Active    lipgloss.Color
	Error     lipgloss.Color
	Warning   lipgloss.Color
}

// KubeflareTheme is the default deep-purple-to-light-purple palette.
var KubeflareTheme = Theme{
	Name:      "Kubeflare",
	BG:        lipgloss.Color("#0D0015"),
	Surface:   lipgloss.Color("#1A0030"),
	Primary:   lipgloss.Color("#9370DB"),
	Secondary: lipgloss.Color("#C0A0FF"),
	Text:      lipgloss.Color("#EDE0FF"),
	Subtle:    lipgloss.Color("#6A4A8A"),
	Active:    lipgloss.Color("#B06EF5"),
	Error:     lipgloss.Color("#FF6B6B"),
	Warning:   lipgloss.Color("#FFA500"),
}

// BannerGradient provides per-row colors for the ASCII banner.
var BannerGradient = []lipgloss.Color{
	lipgloss.Color("#4B0082"),
	lipgloss.Color("#5E1099"),
	lipgloss.Color("#7120B0"),
	lipgloss.Color("#8540C8"),
	lipgloss.Color("#9370DB"),
	lipgloss.Color("#A78BFA"),
}
