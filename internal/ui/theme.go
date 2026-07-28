package ui

import "github.com/charmbracelet/lipgloss"

// Theme defines the full color palette for a kubeflare color scheme.
// New themes only need to populate the bare minimum; sensible fallbacks
// are filled in by CompleteFromBase for any zero-valued Color fields.
type Theme struct {
	Name string

	// Core (kept for backwards compatibility / high-level colors).
	BASE      lipgloss.Color
	BG        lipgloss.Color
	Surface   lipgloss.Color
	Primary   lipgloss.Color
	Secondary lipgloss.Color // alias for TextAccent-style highlight
	Text      lipgloss.Color
	Subtle    lipgloss.Color
	Active    lipgloss.Color
	Disabled  lipgloss.Color
	Error     lipgloss.Color
	Warning   lipgloss.Color

	// Extended text variants
	TextBright   lipgloss.Color // unselected item name (was #EDE0FF)
	TextAccent   lipgloss.Color // selected item title / headers (was #C0A0FF)
	TextMuted    lipgloss.Color // meta / loading / dim (was #9370DB)
	TextEmphasis lipgloss.Color // selected meta / "current" marker (was #B06EF5)
	TextFaint    lipgloss.Color // hints / version (was #be95c4)
	TextVersion  lipgloss.Color // sidebar version label (was #4A3560)

	// Backgrounds
	RowSelected      lipgloss.Color // selected row bg (was #1A0030)
	RowCursor        lipgloss.Color // cursor-only row bg (was #1F1030)
	RowCurrentCursor lipgloss.Color // cursor+current row bg (was #2A1540)
	Divider          lipgloss.Color // heatmap sep / sidebar dim (was #3A2550)
	Whitespace       lipgloss.Color // app void color (was #0A0014)

	// Borders
	BorderInactive lipgloss.Color // sidebar unfocused (was #3A2550)
	BorderActive   lipgloss.Color // sidebar focused (was #9370DB)
	DialogBorder   lipgloss.Color // confirm dialog (was #9370DB)

	// Pod-phase badges (each phase has fg unselected / fg selected / bg unselected / bg selected)
	BadgeRunningFg    lipgloss.Color
	BadgeRunningFgSel lipgloss.Color
	BadgeRunningBg    lipgloss.Color
	BadgeRunningBgSel lipgloss.Color
	BadgePendingFg    lipgloss.Color
	BadgePendingFgSel lipgloss.Color
	BadgePendingBg    lipgloss.Color
	BadgePendingBgSel lipgloss.Color
	BadgeDoneFg       lipgloss.Color
	BadgeDoneFgSel    lipgloss.Color
	BadgeDoneBg       lipgloss.Color
	BadgeDoneBgSel    lipgloss.Color
	BadgeFailedFg     lipgloss.Color
	BadgeFailedFgSel  lipgloss.Color
	BadgeFailedBg     lipgloss.Color
	BadgeFailedBgSel  lipgloss.Color
	BadgeUnknownFg    lipgloss.Color
	BadgeUnknownFgSel lipgloss.Color
	BadgeUnknownBg    lipgloss.Color
	BadgeUnknownBgSel lipgloss.Color

	// Dialog button colors (confirm dialog)
	ButtonSafeFg   lipgloss.Color
	ButtonSafeBg   lipgloss.Color
	ButtonDangerFg lipgloss.Color
	ButtonDangerBg lipgloss.Color
	ButtonCancelFg lipgloss.Color

	// List chrome
	ListStatusBar    lipgloss.Color
	ListFilterCursor lipgloss.Color
	ListEmptyText    lipgloss.Color

	// Form input
	InputPrompt    lipgloss.Color
	InputText      lipgloss.Color
	InputPromptDim lipgloss.Color
	InputTextDim   lipgloss.Color
	PureWhite      lipgloss.Color

	// Status / semantic
	Success     lipgloss.Color
	ErrorSoft   lipgloss.Color
	WarningSoft lipgloss.Color

	// Banner gradient (6 stops for ASCII banner)
	BannerGradient []lipgloss.Color
}

// CompleteFromBase copies any zero-valued color fields from `base` into t.
// Used so new themes can override only the fields they care about while
// staying visually consistent with the default theme.
func (t Theme) CompleteFromBase(base Theme) Theme {
	zero := lipgloss.Color("")
	if t.Name == "" {
		t.Name = base.Name
	}
	complete := func(dst *lipgloss.Color, src lipgloss.Color) {
		if *dst == zero {
			*dst = src
		}
	}
	complete(&t.BASE, base.BASE)
	complete(&t.BG, base.BG)
	complete(&t.Surface, base.Surface)
	complete(&t.Primary, base.Primary)
	complete(&t.Secondary, base.Secondary)
	complete(&t.Text, base.Text)
	complete(&t.Subtle, base.Subtle)
	complete(&t.Active, base.Active)
	complete(&t.Disabled, base.Disabled)
	complete(&t.Error, base.Error)
	complete(&t.Warning, base.Warning)
	complete(&t.TextBright, base.TextBright)
	complete(&t.TextAccent, base.TextAccent)
	complete(&t.TextMuted, base.TextMuted)
	complete(&t.TextEmphasis, base.TextEmphasis)
	complete(&t.TextFaint, base.TextFaint)
	complete(&t.TextVersion, base.TextVersion)
	complete(&t.RowSelected, base.RowSelected)
	complete(&t.RowCursor, base.RowCursor)
	complete(&t.RowCurrentCursor, base.RowCurrentCursor)
	complete(&t.Divider, base.Divider)
	complete(&t.Whitespace, base.Whitespace)
	complete(&t.BorderInactive, base.BorderInactive)
	complete(&t.BorderActive, base.BorderActive)
	complete(&t.DialogBorder, base.DialogBorder)
	complete(&t.BadgeRunningFg, base.BadgeRunningFg)
	complete(&t.BadgeRunningFgSel, base.BadgeRunningFgSel)
	complete(&t.BadgeRunningBg, base.BadgeRunningBg)
	complete(&t.BadgeRunningBgSel, base.BadgeRunningBgSel)
	complete(&t.BadgePendingFg, base.BadgePendingFg)
	complete(&t.BadgePendingFgSel, base.BadgePendingFgSel)
	complete(&t.BadgePendingBg, base.BadgePendingBg)
	complete(&t.BadgePendingBgSel, base.BadgePendingBgSel)
	complete(&t.BadgeDoneFg, base.BadgeDoneFg)
	complete(&t.BadgeDoneFgSel, base.BadgeDoneFgSel)
	complete(&t.BadgeDoneBg, base.BadgeDoneBg)
	complete(&t.BadgeDoneBgSel, base.BadgeDoneBgSel)
	complete(&t.BadgeFailedFg, base.BadgeFailedFg)
	complete(&t.BadgeFailedFgSel, base.BadgeFailedFgSel)
	complete(&t.BadgeFailedBg, base.BadgeFailedBg)
	complete(&t.BadgeFailedBgSel, base.BadgeFailedBgSel)
	complete(&t.BadgeUnknownFg, base.BadgeUnknownFg)
	complete(&t.BadgeUnknownFgSel, base.BadgeUnknownFgSel)
	complete(&t.BadgeUnknownBg, base.BadgeUnknownBg)
	complete(&t.BadgeUnknownBgSel, base.BadgeUnknownBgSel)
	complete(&t.ButtonSafeFg, base.ButtonSafeFg)
	complete(&t.ButtonSafeBg, base.ButtonSafeBg)
	complete(&t.ButtonDangerFg, base.ButtonDangerFg)
	complete(&t.ButtonDangerBg, base.ButtonDangerBg)
	complete(&t.ButtonCancelFg, base.ButtonCancelFg)
	complete(&t.ListStatusBar, base.ListStatusBar)
	complete(&t.ListFilterCursor, base.ListFilterCursor)
	complete(&t.ListEmptyText, base.ListEmptyText)
	complete(&t.InputPrompt, base.InputPrompt)
	complete(&t.InputText, base.InputText)
	complete(&t.InputPromptDim, base.InputPromptDim)
	complete(&t.InputTextDim, base.InputTextDim)
	complete(&t.PureWhite, base.PureWhite)
	complete(&t.Success, base.Success)
	complete(&t.ErrorSoft, base.ErrorSoft)
	complete(&t.WarningSoft, base.WarningSoft)
	if t.BannerGradient == nil {
		t.BannerGradient = base.BannerGradient
	}
	return t
}

// kubeflareThemeRaw is the default theme with full token coverage. Other
// built-in themes are derived from this via CompleteFromBase.
var kubeflareThemeRaw = Theme{
	Name:      "Kubeflare",
	BASE:      lipgloss.Color("#231942"),
	BG:        lipgloss.Color("#231942"),
	Surface:   lipgloss.Color("#5e548e"),
	Primary:   lipgloss.Color("#9f86c0"),
	Secondary: lipgloss.Color("#be95c4"),
	Text:      lipgloss.Color("#e0b1cb"),
	Subtle:    lipgloss.Color("#5e548e"),
	Active:    lipgloss.Color("#be95c4"),
	Disabled:  lipgloss.Color("#3A2550"),
	Error:     lipgloss.Color("#FF6B6B"),
	Warning:   lipgloss.Color("#FFA500"),

	TextBright:   lipgloss.Color("#EDE0FF"),
	TextAccent:   lipgloss.Color("#C0A0FF"),
	TextMuted:    lipgloss.Color("#9370DB"),
	TextEmphasis: lipgloss.Color("#B06EF5"),
	TextFaint:    lipgloss.Color("#be95c4"),
	TextVersion:  lipgloss.Color("#4A3560"),

	RowSelected:      lipgloss.Color("#1A0030"),
	RowCursor:        lipgloss.Color("#1F1030"),
	RowCurrentCursor: lipgloss.Color("#2A1540"),
	Divider:          lipgloss.Color("#3A2550"),
	Whitespace:       lipgloss.Color("#0A0014"),

	BorderInactive: lipgloss.Color("#3A2550"),
	BorderActive:   lipgloss.Color("#9370DB"),
	DialogBorder:   lipgloss.Color("#9370DB"),

	BadgeRunningFg:    lipgloss.Color("#2B8A4F"),
	BadgeRunningFgSel: lipgloss.Color("#1A0030"),
	BadgeRunningBg:    lipgloss.Color("#1F3A2A"),
	BadgeRunningBgSel: lipgloss.Color("#6BFFA1"),
	BadgePendingFg:    lipgloss.Color("#B58A1F"),
	BadgePendingFgSel: lipgloss.Color("#1A0030"),
	BadgePendingBg:    lipgloss.Color("#3A2E10"),
	BadgePendingBgSel: lipgloss.Color("#FFE066"),
	BadgeDoneFg:       lipgloss.Color("#6878C8"),
	BadgeDoneFgSel:    lipgloss.Color("#1A0030"),
	BadgeDoneBg:       lipgloss.Color("#1F2540"),
	BadgeDoneBgSel:    lipgloss.Color("#A0B0FF"),
	BadgeFailedFg:     lipgloss.Color("#FF8A8A"),
	BadgeFailedFgSel:  lipgloss.Color("#FFFFFF"),
	BadgeFailedBg:     lipgloss.Color("#3A1A1A"),
	BadgeFailedBgSel:  lipgloss.Color("#FF6B6B"),
	BadgeUnknownFg:    lipgloss.Color("#9370DB"),
	BadgeUnknownFgSel: lipgloss.Color("#1A0030"),
	BadgeUnknownBg:    lipgloss.Color("#1F1030"),
	BadgeUnknownBgSel: lipgloss.Color("#EDE0FF"),

	ButtonSafeFg:   lipgloss.Color("#6BFFA1"),
	ButtonSafeBg:   lipgloss.Color("#1F3A2A"),
	ButtonDangerFg: lipgloss.Color("#FF8A8A"),
	ButtonDangerBg: lipgloss.Color("#3A1A1A"),
	ButtonCancelFg: lipgloss.Color("#9370DB"),

	ListStatusBar:    lipgloss.Color("#6A4A8A"),
	ListFilterCursor: lipgloss.Color("#B06EF5"),
	ListEmptyText:    lipgloss.Color("#6A4A8A"),

	InputPrompt:    lipgloss.Color("#C0A0FF"),
	InputText:      lipgloss.Color("#EDE0FF"),
	InputPromptDim: lipgloss.Color("#9370DB"),
	InputTextDim:   lipgloss.Color("#9370DB"),
	PureWhite:      lipgloss.Color("#FFFFFF"),

	Success:     lipgloss.Color("#6BFFA1"),
	ErrorSoft:   lipgloss.Color("#FF8A8A"),
	WarningSoft: lipgloss.Color("#FFE066"),

	BannerGradient: []lipgloss.Color{
		lipgloss.Color("#7d48d7ff"),
		lipgloss.Color("#9182ddff"),
		lipgloss.Color("#9f86c0"),
		lipgloss.Color("#be95c4"),
		lipgloss.Color("#e0b1cb"),
		lipgloss.Color("#e0b1cb"),
	},
}

// KubeflareTheme is the default deep-purple-to-light-purple palette.
var KubeflareTheme = kubeflareThemeRaw

// DraculaTheme — popular dark theme.
var DraculaTheme = kubeflareThemeRaw.CompleteFromBase(Theme{
	Name:      "Dracula",
	BG:        lipgloss.Color("#282a36"),
	Surface:   lipgloss.Color("#44475a"),
	Primary:   lipgloss.Color("#bd93f9"),
	Secondary: lipgloss.Color("#ff79c6"),
	Text:      lipgloss.Color("#f8f8f2"),
	Subtle:    lipgloss.Color("#6272a4"),
	Active:    lipgloss.Color("#ff79c6"),
	Disabled:  lipgloss.Color("#44475a"),
	Error:     lipgloss.Color("#ff5555"),
	Warning:   lipgloss.Color("#ffb86c"),

	TextBright:   lipgloss.Color("#f8f8f2"),
	TextAccent:   lipgloss.Color("#ff79c6"),
	TextMuted:    lipgloss.Color("#6272a4"),
	TextEmphasis: lipgloss.Color("#8be9fd"),
	TextFaint:    lipgloss.Color("#bd93f9"),
	TextVersion:  lipgloss.Color("#6272a4"),

	RowSelected:      lipgloss.Color("#44475a"),
	RowCursor:        lipgloss.Color("#343746"),
	RowCurrentCursor: lipgloss.Color("#44475a"),
	Divider:          lipgloss.Color("#44475a"),
	Whitespace:       lipgloss.Color("#282a36"),

	BorderInactive: lipgloss.Color("#44475a"),
	BorderActive:   lipgloss.Color("#bd93f9"),
	DialogBorder:   lipgloss.Color("#bd93f9"),

	BadgeRunningFg:    lipgloss.Color("#50fa7b"),
	BadgeRunningFgSel: lipgloss.Color("#282a36"),
	BadgeRunningBg:    lipgloss.Color("#1a3a26"),
	BadgeRunningBgSel: lipgloss.Color("#50fa7b"),
	BadgePendingFg:    lipgloss.Color("#f1fa8c"),
	BadgePendingFgSel: lipgloss.Color("#282a36"),
	BadgePendingBg:    lipgloss.Color("#3a3a1a"),
	BadgePendingBgSel: lipgloss.Color("#f1fa8c"),
	BadgeDoneFg:       lipgloss.Color("#8be9fd"),
	BadgeDoneFgSel:    lipgloss.Color("#282a36"),
	BadgeDoneBg:       lipgloss.Color("#1a2a3a"),
	BadgeDoneBgSel:    lipgloss.Color("#8be9fd"),
	BadgeFailedFg:     lipgloss.Color("#ff5555"),
	BadgeFailedFgSel:  lipgloss.Color("#f8f8f2"),
	BadgeFailedBg:     lipgloss.Color("#3a1a1a"),
	BadgeFailedBgSel:  lipgloss.Color("#ff5555"),
	BadgeUnknownFg:    lipgloss.Color("#6272a4"),
	BadgeUnknownFgSel: lipgloss.Color("#282a36"),
	BadgeUnknownBg:    lipgloss.Color("#343746"),
	BadgeUnknownBgSel: lipgloss.Color("#6272a4"),

	ButtonSafeFg:   lipgloss.Color("#50fa7b"),
	ButtonSafeBg:   lipgloss.Color("#1a3a26"),
	ButtonDangerFg: lipgloss.Color("#ff5555"),
	ButtonDangerBg: lipgloss.Color("#3a1a1a"),
	ButtonCancelFg: lipgloss.Color("#6272a4"),

	ListStatusBar:    lipgloss.Color("#44475a"),
	ListFilterCursor: lipgloss.Color("#ff79c6"),
	ListEmptyText:    lipgloss.Color("#6272a4"),

	InputPrompt:    lipgloss.Color("#ff79c6"),
	InputText:      lipgloss.Color("#f8f8f2"),
	InputPromptDim: lipgloss.Color("#6272a4"),
	InputTextDim:   lipgloss.Color("#6272a4"),
	PureWhite:      lipgloss.Color("#ffffff"),

	Success:     lipgloss.Color("#50fa7b"),
	ErrorSoft:   lipgloss.Color("#ff5555"),
	WarningSoft: lipgloss.Color("#f1fa8c"),

	BannerGradient: []lipgloss.Color{
		lipgloss.Color("#6272a4"),
		lipgloss.Color("#8be9fd"),
		lipgloss.Color("#bd93f9"),
		lipgloss.Color("#ff79c6"),
		lipgloss.Color("#f8f8f2"),
		lipgloss.Color("#f8f8f2"),
	},
})

// NordTheme — arctic, north-bluish palette.
var NordTheme = kubeflareThemeRaw.CompleteFromBase(Theme{
	Name:      "Nord",
	BG:        lipgloss.Color("#2e3440"),
	Surface:   lipgloss.Color("#3b4252"),
	Primary:   lipgloss.Color("#88c0d0"),
	Secondary: lipgloss.Color("#81a1c1"),
	Text:      lipgloss.Color("#eceff4"),
	Subtle:    lipgloss.Color("#4c566a"),
	Active:    lipgloss.Color("#81a1c1"),
	Disabled:  lipgloss.Color("#3b4252"),
	Error:     lipgloss.Color("#bf616a"),
	Warning:   lipgloss.Color("#ebcb8b"),

	TextBright:   lipgloss.Color("#eceff4"),
	TextAccent:   lipgloss.Color("#88c0d0"),
	TextMuted:    lipgloss.Color("#4c566a"),
	TextEmphasis: lipgloss.Color("#8fbcbb"),
	TextFaint:    lipgloss.Color("#81a1c1"),
	TextVersion:  lipgloss.Color("#4c566a"),

	RowSelected:      lipgloss.Color("#3b4252"),
	RowCursor:        lipgloss.Color("#434c5e"),
	RowCurrentCursor: lipgloss.Color("#434c5e"),
	Divider:          lipgloss.Color("#434c5e"),
	Whitespace:       lipgloss.Color("#2e3440"),

	BorderInactive: lipgloss.Color("#3b4252"),
	BorderActive:   lipgloss.Color("#88c0d0"),
	DialogBorder:   lipgloss.Color("#88c0d0"),

	BadgeRunningFg:    lipgloss.Color("#a3be8c"),
	BadgeRunningFgSel: lipgloss.Color("#2e3440"),
	BadgeRunningBg:    lipgloss.Color("#3b4252"),
	BadgeRunningBgSel: lipgloss.Color("#a3be8c"),
	BadgePendingFg:    lipgloss.Color("#ebcb8b"),
	BadgePendingFgSel: lipgloss.Color("#2e3440"),
	BadgePendingBg:    lipgloss.Color("#3b4252"),
	BadgePendingBgSel: lipgloss.Color("#ebcb8b"),
	BadgeDoneFg:       lipgloss.Color("#b48ead"),
	BadgeDoneFgSel:    lipgloss.Color("#2e3440"),
	BadgeDoneBg:       lipgloss.Color("#3b4252"),
	BadgeDoneBgSel:    lipgloss.Color("#b48ead"),
	BadgeFailedFg:     lipgloss.Color("#bf616a"),
	BadgeFailedFgSel:  lipgloss.Color("#eceff4"),
	BadgeFailedBg:     lipgloss.Color("#3b4252"),
	BadgeFailedBgSel:  lipgloss.Color("#bf616a"),
	BadgeUnknownFg:    lipgloss.Color("#4c566a"),
	BadgeUnknownFgSel: lipgloss.Color("#2e3440"),
	BadgeUnknownBg:    lipgloss.Color("#3b4252"),
	BadgeUnknownBgSel: lipgloss.Color("#4c566a"),

	ButtonSafeFg:   lipgloss.Color("#a3be8c"),
	ButtonSafeBg:   lipgloss.Color("#3b4252"),
	ButtonDangerFg: lipgloss.Color("#bf616a"),
	ButtonDangerBg: lipgloss.Color("#3b4252"),
	ButtonCancelFg: lipgloss.Color("#4c566a"),

	ListStatusBar:    lipgloss.Color("#3b4252"),
	ListFilterCursor: lipgloss.Color("#88c0d0"),
	ListEmptyText:    lipgloss.Color("#4c566a"),

	InputPrompt:    lipgloss.Color("#88c0d0"),
	InputText:      lipgloss.Color("#eceff4"),
	InputPromptDim: lipgloss.Color("#4c566a"),
	InputTextDim:   lipgloss.Color("#4c566a"),
	PureWhite:      lipgloss.Color("#ffffff"),

	Success:     lipgloss.Color("#a3be8c"),
	ErrorSoft:   lipgloss.Color("#bf616a"),
	WarningSoft: lipgloss.Color("#ebcb8b"),

	BannerGradient: []lipgloss.Color{
		lipgloss.Color("#4c566a"),
		lipgloss.Color("#81a1c1"),
		lipgloss.Color("#88c0d0"),
		lipgloss.Color("#8fbcbb"),
		lipgloss.Color("#eceff4"),
		lipgloss.Color("#eceff4"),
	},
})

// SolarizedTheme — classic Solarized Dark.
var SolarizedTheme = kubeflareThemeRaw.CompleteFromBase(Theme{
	Name:      "Solarized",
	BG:        lipgloss.Color("#002b36"),
	Surface:   lipgloss.Color("#073642"),
	Primary:   lipgloss.Color("#268bd2"),
	Secondary: lipgloss.Color("#b58900"),
	Text:      lipgloss.Color("#93a1a1"),
	Subtle:    lipgloss.Color("#586e75"),
	Active:    lipgloss.Color("#b58900"),
	Disabled:  lipgloss.Color("#073642"),
	Error:     lipgloss.Color("#dc322f"),
	Warning:   lipgloss.Color("#cb4b16"),

	TextBright:   lipgloss.Color("#eee8d5"),
	TextAccent:   lipgloss.Color("#b58900"),
	TextMuted:    lipgloss.Color("#586e75"),
	TextEmphasis: lipgloss.Color("#2aa198"),
	TextFaint:    lipgloss.Color("#cb4b16"),
	TextVersion:  lipgloss.Color("#586e75"),

	RowSelected:      lipgloss.Color("#073642"),
	RowCursor:        lipgloss.Color("#06303a"),
	RowCurrentCursor: lipgloss.Color("#0a4250"),
	Divider:          lipgloss.Color("#073642"),
	Whitespace:       lipgloss.Color("#002b36"),

	BorderInactive: lipgloss.Color("#073642"),
	BorderActive:   lipgloss.Color("#268bd2"),
	DialogBorder:   lipgloss.Color("#268bd2"),

	BadgeRunningFg:    lipgloss.Color("#859900"),
	BadgeRunningFgSel: lipgloss.Color("#002b36"),
	BadgeRunningBg:    lipgloss.Color("#073642"),
	BadgeRunningBgSel: lipgloss.Color("#859900"),
	BadgePendingFg:    lipgloss.Color("#b58900"),
	BadgePendingFgSel: lipgloss.Color("#002b36"),
	BadgePendingBg:    lipgloss.Color("#073642"),
	BadgePendingBgSel: lipgloss.Color("#b58900"),
	BadgeDoneFg:       lipgloss.Color("#268bd2"),
	BadgeDoneFgSel:    lipgloss.Color("#002b36"),
	BadgeDoneBg:       lipgloss.Color("#073642"),
	BadgeDoneBgSel:    lipgloss.Color("#268bd2"),
	BadgeFailedFg:     lipgloss.Color("#dc322f"),
	BadgeFailedFgSel:  lipgloss.Color("#eee8d5"),
	BadgeFailedBg:     lipgloss.Color("#073642"),
	BadgeFailedBgSel:  lipgloss.Color("#dc322f"),
	BadgeUnknownFg:    lipgloss.Color("#586e75"),
	BadgeUnknownFgSel: lipgloss.Color("#002b36"),
	BadgeUnknownBg:    lipgloss.Color("#073642"),
	BadgeUnknownBgSel: lipgloss.Color("#586e75"),

	ButtonSafeFg:   lipgloss.Color("#859900"),
	ButtonSafeBg:   lipgloss.Color("#073642"),
	ButtonDangerFg: lipgloss.Color("#dc322f"),
	ButtonDangerBg: lipgloss.Color("#073642"),
	ButtonCancelFg: lipgloss.Color("#586e75"),

	ListStatusBar:    lipgloss.Color("#073642"),
	ListFilterCursor: lipgloss.Color("#b58900"),
	ListEmptyText:    lipgloss.Color("#586e75"),

	InputPrompt:    lipgloss.Color("#b58900"),
	InputText:      lipgloss.Color("#eee8d5"),
	InputPromptDim: lipgloss.Color("#586e75"),
	InputTextDim:   lipgloss.Color("#586e75"),
	PureWhite:      lipgloss.Color("#ffffff"),

	Success:     lipgloss.Color("#859900"),
	ErrorSoft:   lipgloss.Color("#dc322f"),
	WarningSoft: lipgloss.Color("#cb4b16"),

	BannerGradient: []lipgloss.Color{
		lipgloss.Color("#586e75"),
		lipgloss.Color("#268bd2"),
		lipgloss.Color("#2aa198"),
		lipgloss.Color("#b58900"),
		lipgloss.Color("#eee8d5"),
		lipgloss.Color("#eee8d5"),
	},
})

// LightTheme — a basic light theme for daytime use.
var LightTheme = kubeflareThemeRaw.CompleteFromBase(Theme{
	Name:      "Light",
	BG:        lipgloss.Color("#fdf6e3"),
	Surface:   lipgloss.Color("#eee8d5"),
	Primary:   lipgloss.Color("#268bd2"),
	Secondary: lipgloss.Color("#cb4b16"),
	Text:      lipgloss.Color("#586e75"),
	Subtle:    lipgloss.Color("#93a1a1"),
	Active:    lipgloss.Color("#cb4b16"),
	Disabled:  lipgloss.Color("#eee8d5"),
	Error:     lipgloss.Color("#dc322f"),
	Warning:   lipgloss.Color("#cb4b16"),

	TextBright:   lipgloss.Color("#073642"),
	TextAccent:   lipgloss.Color("#268bd2"),
	TextMuted:    lipgloss.Color("#93a1a1"),
	TextEmphasis: lipgloss.Color("#cb4b16"),
	TextFaint:    lipgloss.Color("#586e75"),
	TextVersion:  lipgloss.Color("#93a1a1"),

	RowSelected:      lipgloss.Color("#eee8d5"),
	RowCursor:        lipgloss.Color("#e0dcc7"),
	RowCurrentCursor: lipgloss.Color("#e6e0ca"),
	Divider:          lipgloss.Color("#ddd6c1"),
	Whitespace:       lipgloss.Color("#fdf6e3"),

	BorderInactive: lipgloss.Color("#93a1a1"),
	BorderActive:   lipgloss.Color("#268bd2"),
	DialogBorder:   lipgloss.Color("#268bd2"),

	BadgeRunningFg:    lipgloss.Color("#859900"),
	BadgeRunningFgSel: lipgloss.Color("#fdf6e3"),
	BadgeRunningBg:    lipgloss.Color("#eee8d5"),
	BadgeRunningBgSel: lipgloss.Color("#859900"),
	BadgePendingFg:    lipgloss.Color("#b58900"),
	BadgePendingFgSel: lipgloss.Color("#fdf6e3"),
	BadgePendingBg:    lipgloss.Color("#eee8d5"),
	BadgePendingBgSel: lipgloss.Color("#b58900"),
	BadgeDoneFg:       lipgloss.Color("#268bd2"),
	BadgeDoneFgSel:    lipgloss.Color("#fdf6e3"),
	BadgeDoneBg:       lipgloss.Color("#eee8d5"),
	BadgeDoneBgSel:    lipgloss.Color("#268bd2"),
	BadgeFailedFg:     lipgloss.Color("#dc322f"),
	BadgeFailedFgSel:  lipgloss.Color("#fdf6e3"),
	BadgeFailedBg:     lipgloss.Color("#eee8d5"),
	BadgeFailedBgSel:  lipgloss.Color("#dc322f"),
	BadgeUnknownFg:    lipgloss.Color("#93a1a1"),
	BadgeUnknownFgSel: lipgloss.Color("#fdf6e3"),
	BadgeUnknownBg:    lipgloss.Color("#eee8d5"),
	BadgeUnknownBgSel: lipgloss.Color("#93a1a1"),

	ButtonSafeFg:   lipgloss.Color("#859900"),
	ButtonSafeBg:   lipgloss.Color("#eee8d5"),
	ButtonDangerFg: lipgloss.Color("#dc322f"),
	ButtonDangerBg: lipgloss.Color("#eee8d5"),
	ButtonCancelFg: lipgloss.Color("#93a1a1"),

	ListStatusBar:    lipgloss.Color("#eee8d5"),
	ListFilterCursor: lipgloss.Color("#268bd2"),
	ListEmptyText:    lipgloss.Color("#93a1a1"),

	InputPrompt:    lipgloss.Color("#268bd2"),
	InputText:      lipgloss.Color("#073642"),
	InputPromptDim: lipgloss.Color("#93a1a1"),
	InputTextDim:   lipgloss.Color("#93a1a1"),
	PureWhite:      lipgloss.Color("#ffffff"),

	Success:     lipgloss.Color("#859900"),
	ErrorSoft:   lipgloss.Color("#dc322f"),
	WarningSoft: lipgloss.Color("#cb4b16"),

	BannerGradient: []lipgloss.Color{
		lipgloss.Color("#93a1a1"),
		lipgloss.Color("#268bd2"),
		lipgloss.Color("#2aa198"),
		lipgloss.Color("#cb4b16"),
		lipgloss.Color("#586e75"),
		lipgloss.Color("#073642"),
	},
})

// AvailableThemes maps theme names to their Theme values.
var AvailableThemes = map[string]Theme{
	"kubeflare": KubeflareTheme,
	"dracula":   DraculaTheme,
	"nord":      NordTheme,
	"solarized": SolarizedTheme,
	"light":     LightTheme,
}

// ThemeByName returns the named theme, defaulting to KubeflareTheme if the
// name is unknown. Used by `--theme=` flag and config-driven selection.
func ThemeByName(name string) Theme {
	if t, ok := AvailableThemes[name]; ok {
		return t
	}
	return KubeflareTheme
}
