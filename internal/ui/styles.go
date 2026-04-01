package ui

import "github.com/charmbracelet/lipgloss"

// Styles holds all pre-built lipgloss styles for a given theme.
type Styles struct {
	// Pane borders
	PaneBorderActive   lipgloss.Style
	PaneBorderInactive lipgloss.Style

	// Text
	Title     lipgloss.Style
	Text      lipgloss.Style
	DimText   lipgloss.Style
	ErrorText lipgloss.Style
	WarnText  lipgloss.Style

	// List items
	ActiveItem  lipgloss.Style
	NormalItem  lipgloss.Style
	SelectedItem lipgloss.Style

	// Bars
	TopBar    lipgloss.Style
	StatusBar lipgloss.Style

	// Misc
	SearchBox lipgloss.Style
	Divider   lipgloss.Style
	Badge     lipgloss.Style
	Spinner   lipgloss.Style
}

// NewStyles constructs a Styles set from the given theme.
func NewStyles(t Theme) *Styles {
	return &Styles{
		PaneBorderActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Primary),

		PaneBorderInactive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Subtle),

		Title: lipgloss.NewStyle().
			Foreground(t.Secondary).
			Bold(true).
			Padding(0, 1),

		Text: lipgloss.NewStyle().
			Foreground(t.Text),

		DimText: lipgloss.NewStyle().
			Foreground(t.Subtle),

		ErrorText: lipgloss.NewStyle().
			Foreground(t.Error).
			Bold(true),

		WarnText: lipgloss.NewStyle().
			Foreground(t.Warning),

		ActiveItem: lipgloss.NewStyle().
			Foreground(t.Active).
			Bold(true),

		NormalItem: lipgloss.NewStyle().
			Foreground(t.Text),

		SelectedItem: lipgloss.NewStyle().
			Foreground(t.Active).
			Background(t.Surface).
			Bold(true),

		TopBar: lipgloss.NewStyle().
			Background(t.Surface).
			Foreground(t.Text).
			Padding(0, 1),

		StatusBar: lipgloss.NewStyle().
			Background(t.Surface).
			Foreground(t.Subtle).
			Padding(0, 1),

		SearchBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Primary).
			Padding(0, 1),

		Divider: lipgloss.NewStyle().
			Foreground(t.Subtle),

		Badge: lipgloss.NewStyle().
			Background(t.Primary).
			Foreground(t.Text).
			Padding(0, 1),

		Spinner: lipgloss.NewStyle().
			Foreground(t.Primary),
	}
}
