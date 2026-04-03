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
	BG:        lipgloss.Color("#231942"),
	Surface:   lipgloss.Color("#5e548e"),
	Primary:   lipgloss.Color("#9f86c0"),
	Secondary: lipgloss.Color("#be95c4"),
	Text:      lipgloss.Color("#e0b1cb"),
	Subtle:    lipgloss.Color("#5e548e"),
	Active:    lipgloss.Color("#be95c4"),
	Error:     lipgloss.Color("#FF6B6B"),
	Warning:   lipgloss.Color("#FFA500"),
}

// BannerGradient provides per-row colors for the ASCII banner.
var BannerGradient = []lipgloss.Color{
	lipgloss.Color("#7d48d7ff"),
	lipgloss.Color("#9182ddff"),
	lipgloss.Color("#9f86c0"),
	lipgloss.Color("#be95c4"),
	lipgloss.Color("#e0b1cb"),
	lipgloss.Color("#e0b1cb"),
}
