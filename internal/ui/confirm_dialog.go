package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConfirmDialogModel is a small y/N modal. It produces a ConfirmMsg
// (yes/cancel) when the user makes a choice. The model is intentionally
// pure — the host decides what to do with the answer.
type ConfirmDialogModel struct {
	title   string
	body    string
	confirm string
	danger  bool
	theme   Theme
	width   int
	height  int
	pending tea.Cmd
}

// ConfirmMsg is sent when the user makes a choice in the dialog.
type ConfirmMsg struct {
	Confirmed bool
	Action    string
	Target    string
}

// NewConfirmDialog builds a dialog. pending is run when the user confirms.
func NewConfirmDialog(title, body, confirm string, danger bool, pending tea.Cmd) ConfirmDialogModel {
	return ConfirmDialogModel{
		title:   title,
		body:    body,
		confirm: confirm,
		danger:  danger,
		width:   60,
		height:  8,
		pending: pending,
		theme:   KubeflareTheme,
	}
}

// NewConfirmDialogThemed builds a dialog that picks up the active theme.
func NewConfirmDialogThemed(title, body, confirm string, danger bool, pending tea.Cmd, theme Theme) ConfirmDialogModel {
	d := NewConfirmDialog(title, body, confirm, danger, pending)
	d.theme = theme
	return d
}

func (m ConfirmDialogModel) SetSize(w, h int) ConfirmDialogModel {
	m.width = w
	m.height = h
	return m
}

func (m ConfirmDialogModel) Init() tea.Cmd { return nil }

// Update handles keys. Drop returns true so the host can swallow events.
func (m ConfirmDialogModel) Update(msg tea.Msg) (ConfirmDialogModel, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Confirm):
			return m, func() tea.Msg { return ConfirmMsg{Confirmed: true} }, true
		case key.Matches(msg, DefaultKeyMap.Cancel):
			return m, func() tea.Msg { return ConfirmMsg{Confirmed: false} }, true
		}
	}
	return m, nil, false
}

func (m ConfirmDialogModel) View() string {
	w := max(min(m.width, 70), 30)
	innerW := w - 4

	titleStyle := lipgloss.NewStyle().Foreground(m.theme.TextAccent).Bold(true)
	bodyStyle := lipgloss.NewStyle().Foreground(m.theme.TextBright)

	var confirmFg, confirmBg lipgloss.Color
	if m.danger {
		confirmFg = m.theme.ButtonDangerFg
		confirmBg = m.theme.ButtonDangerBg
	} else {
		confirmFg = m.theme.ButtonSafeFg
		confirmBg = m.theme.ButtonSafeBg
	}
	confirmButton := lipgloss.NewStyle().Foreground(confirmFg).
		Background(confirmBg).Bold(true).
		Padding(0, 1).Render("Y " + m.confirm)
	cancelButton := lipgloss.NewStyle().Foreground(m.theme.ButtonCancelFg).
		Padding(0, 1).Render("N cancel")

	buttons := lipgloss.JoinHorizontal(lipgloss.Top, confirmButton, "  ", cancelButton)

	body := strings.Join([]string{
		titleStyle.Render(m.title),
		"",
		bodyStyle.Width(innerW).Render(m.body),
		"",
		buttons,
	}, "\n")

	frame := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.theme.DialogBorder).
		Padding(1, 2).
		Width(w)

	return frame.Render(body)
}
