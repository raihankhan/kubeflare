package ui

import "github.com/charmbracelet/lipgloss"

// Styles holds all pre-built lipgloss styles for a given theme.
// Every field is derived from the Theme so a single theme switch
// recolors the entire UI.
type Styles struct {
	// theme is the source for any tokens not yet wrapped as a Style.
	theme Theme

	// Pane borders
	PaneBorderActive   lipgloss.Style
	PaneBorderInactive lipgloss.Style

	// Text
	Title     lipgloss.Style
	Text      lipgloss.Style
	DimText   lipgloss.Style
	ErrorText lipgloss.Style
	WarnText  lipgloss.Style

	// Extended text tokens (raw foreground colors via empty base styles —
	// convenient for inline use without re-typing Theme lookups).
	TextBright   lipgloss.Style
	TextAccent   lipgloss.Style
	TextMuted    lipgloss.Style
	TextEmphasis lipgloss.Style
	TextFaint    lipgloss.Style
	TextVersion  lipgloss.Style
	Success      lipgloss.Style
	ErrorSoft    lipgloss.Style
	WarningSoft  lipgloss.Style

	// List items
	ActiveItem   lipgloss.Style
	NormalItem   lipgloss.Style
	SelectedItem lipgloss.Style

	// Bars
	TopBar    lipgloss.Style
	StatusBar lipgloss.Style

	// Misc
	SearchBox lipgloss.Style
	Divider   lipgloss.Style
	Badge     lipgloss.Style
	Spinner   lipgloss.Style

	// Row backgrounds (used by delegates)
	RowSelected lipgloss.Style
	RowCursor   lipgloss.Style

	// Pod-phase badges (each phase has unselected + selected)
	BadgeRunning lipgloss.Style
	BadgePending lipgloss.Style
	BadgeDone    lipgloss.Style
	BadgeFailed  lipgloss.Style
	BadgeUnknown lipgloss.Style

	// List chrome
	ListStatusBar    lipgloss.Style
	ListFilterCursor lipgloss.Style
	ListEmptyText    lipgloss.Style

	// Form input
	InputPrompt    lipgloss.Style
	InputText      lipgloss.Style
	InputPromptDim lipgloss.Style
	InputTextDim   lipgloss.Style
	PureWhite      lipgloss.Style

	// Dialog buttons
	ButtonSafe   lipgloss.Style
	ButtonDanger lipgloss.Style
	ButtonCancel lipgloss.Style
	DialogBorder lipgloss.Style

	// Sidebar
	BorderActive   lipgloss.Style
	BorderInactive lipgloss.Style
}

// NewStyles constructs a Styles set from the given theme.
func NewStyles(t Theme) *Styles {
	return &Styles{
		theme: t,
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

		TextBright:   lipgloss.NewStyle().Foreground(t.TextBright),
		TextAccent:   lipgloss.NewStyle().Foreground(t.TextAccent),
		TextMuted:    lipgloss.NewStyle().Foreground(t.TextMuted),
		TextEmphasis: lipgloss.NewStyle().Foreground(t.TextEmphasis),
		TextFaint:    lipgloss.NewStyle().Foreground(t.TextFaint),
		TextVersion:  lipgloss.NewStyle().Foreground(t.TextVersion),
		Success:      lipgloss.NewStyle().Foreground(t.Success),
		ErrorSoft:    lipgloss.NewStyle().Foreground(t.ErrorSoft),
		WarningSoft:  lipgloss.NewStyle().Foreground(t.WarningSoft),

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

		RowSelected: lipgloss.NewStyle().
			Background(t.RowSelected),

		RowCursor: lipgloss.NewStyle().
			Background(t.RowCursor),

		BadgeRunning: lipgloss.NewStyle().
			Foreground(t.BadgeRunningFg).
			Background(t.BadgeRunningBg),

		BadgePending: lipgloss.NewStyle().
			Foreground(t.BadgePendingFg).
			Background(t.BadgePendingBg),

		BadgeDone: lipgloss.NewStyle().
			Foreground(t.BadgeDoneFg).
			Background(t.BadgeDoneBg),

		BadgeFailed: lipgloss.NewStyle().
			Foreground(t.BadgeFailedFg).
			Background(t.BadgeFailedBg),

		BadgeUnknown: lipgloss.NewStyle().
			Foreground(t.BadgeUnknownFg).
			Background(t.BadgeUnknownBg),

		ListStatusBar: lipgloss.NewStyle().
			Foreground(t.ListStatusBar),

		ListFilterCursor: lipgloss.NewStyle().
			Foreground(t.ListFilterCursor),

		ListEmptyText: lipgloss.NewStyle().
			Foreground(t.ListEmptyText),

		InputPrompt: lipgloss.NewStyle().
			Foreground(t.InputPrompt),

		InputText: lipgloss.NewStyle().
			Foreground(t.InputText),

		InputPromptDim: lipgloss.NewStyle().
			Foreground(t.InputPromptDim),

		InputTextDim: lipgloss.NewStyle().
			Foreground(t.InputTextDim),

		PureWhite: lipgloss.NewStyle().
			Foreground(t.PureWhite),

		ButtonSafe: lipgloss.NewStyle().
			Foreground(t.ButtonSafeFg).
			Background(t.ButtonSafeBg).
			Bold(true).
			Padding(0, 2),

		ButtonDanger: lipgloss.NewStyle().
			Foreground(t.ButtonDangerFg).
			Background(t.ButtonDangerBg).
			Bold(true).
			Padding(0, 2),

		ButtonCancel: lipgloss.NewStyle().
			Foreground(t.ButtonCancelFg).
			Padding(0, 2),

		DialogBorder: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.DialogBorder).
			Padding(1, 2),

		BorderActive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.BorderActive),

		BorderInactive: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.BorderInactive),
	}
}
