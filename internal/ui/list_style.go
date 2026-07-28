package ui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

// applyListTheme styles the bubbletea list component using the current
// theme. Shared by all list views so they pick up theme changes uniformly.
func applyListTheme(l *list.Model, styles *Styles) {
	l.Styles.StatusBar = styles.ListStatusBar.Padding(0, 1)
	l.Styles.FilterCursor = styles.ListFilterCursor
	l.Styles.Title = styles.Title
	l.Styles.HelpStyle = styles.DimText
	l.FilterInput.PromptStyle = styles.InputPromptDim
	l.FilterInput.TextStyle = styles.InputText
}

// rowNameStyle returns the style for a list row's name (the prominent
// first line). Selected rows use the accent + bold; unselected rows use
// the bright text color.
func rowNameStyle(styles *Styles, isSel bool) lipgloss.Style {
	if isSel {
		return styles.ActiveItem
	}
	return styles.NormalItem
}

// rowMetaStyle returns the style for the second metadata line of a row.
func rowMetaStyle(styles *Styles, isSel bool) lipgloss.Style {
	if isSel {
		return styles.TextEmphasis
	}
	return styles.TextMuted
}

// rowBackground is the highlight background applied to selected rows.
func rowBackground(styles *Styles, width int) lipgloss.Style {
	return styles.RowSelected.Width(width)
}
