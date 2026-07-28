package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// ContextAddedMsg is sent when a context is successfully added
type ContextAddedMsg struct{ ContextName string }

// contextAddErrMsg surfaces a user-input validation failure (e.g. missing
// fields, malformed URL). Distinct from contextListErrMsg so the UI can
// render it without implying the kubeconfig file is broken.
type contextAddErrMsg struct{ err error }

type AddContextModel struct {
	inputs         []textinput.Model
	focused        int
	kubeconfigPath string
	styles         *Styles
	width          int
}

func NewAddContextModel(kubeconfigPath string, styles *Styles) AddContextModel {
	inputs := make([]textinput.Model, 5)

	var t textinput.Model
	for i := range inputs {
		t = textinput.New()
		t.Cursor.Style = styles.TextEmphasis
		t.CharLimit = 64
		switch i {
		case 0:
			t.Placeholder = "Context Name"
			t.Focus()
			t.PromptStyle = styles.InputPrompt
			t.TextStyle = styles.InputText
		case 1:
			t.Placeholder = "Cluster Name"
		case 2:
			t.Placeholder = "Server URL (e.g. https://...)"
			t.CharLimit = 128
		case 3:
			t.Placeholder = "User Name"
		case 4:
			t.Placeholder = "Auth Token (optional)"
			t.CharLimit = 256
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '•'
		}
		inputs[i] = t
	}

	return AddContextModel{
		inputs:         inputs,
		focused:        0,
		kubeconfigPath: kubeconfigPath,
		styles:         styles,
	}
}

func (m AddContextModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m AddContextModel) Update(msg tea.Msg) (AddContextModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Up):
			m.focused--
			if m.focused < 0 {
				m.focused = len(m.inputs) - 1
			}
			cmds = append(cmds, m.updateFocus())
		case key.Matches(msg, DefaultKeyMap.Down), key.Matches(msg, DefaultKeyMap.Tab):
			m.focused++
			if m.focused >= len(m.inputs) {
				m.focused = 0
			}
			cmds = append(cmds, m.updateFocus())
		case key.Matches(msg, DefaultKeyMap.Enter):
			if m.focused == len(m.inputs)-1 {
				// Submit
				return m, m.submit()
			}
			m.focused++
			cmds = append(cmds, m.updateFocus())
		}
	}

	for i := range m.inputs {
		var cmd tea.Cmd
		m.inputs[i], cmd = m.inputs[i].Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m AddContextModel) updateFocus() tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.inputs {
		if i == m.focused {
			cmds = append(cmds, m.inputs[i].Focus())
			m.inputs[i].PromptStyle = m.styles.InputPrompt
			m.inputs[i].TextStyle = m.styles.InputText
		} else {
			m.inputs[i].Blur()
			m.inputs[i].PromptStyle = m.styles.InputPromptDim
			m.inputs[i].TextStyle = m.styles.InputTextDim
		}
	}
	return tea.Batch(cmds...)
}

func (m AddContextModel) submit() tea.Cmd {
	ctxName := m.inputs[0].Value()
	clusterName := m.inputs[1].Value()
	serverURL := m.inputs[2].Value()
	userName := m.inputs[3].Value()
	token := m.inputs[4].Value()

	return func() tea.Msg {
		if ctxName == "" || clusterName == "" || serverURL == "" || userName == "" {
			return contextAddErrMsg{err: fmt.Errorf("all fields (except token) are required")}
		}
		if !strings.HasPrefix(serverURL, "https://") && !strings.HasPrefix(serverURL, "http://") {
			return contextAddErrMsg{err: fmt.Errorf("server URL must start with https:// or http://")}
		}
		err := kube.AddNewContext(m.kubeconfigPath, ctxName, clusterName, serverURL, userName, token)
		if err != nil {
			return contextAddErrMsg{err: err}
		}
		return ContextAddedMsg{ContextName: ctxName}
	}
}

func (m AddContextModel) View() string {
	var b strings.Builder

	title := m.styles.TextAccent.Bold(true).Render("Add New Context to Kubeconfig\n")
	b.WriteString(title)
	b.WriteString("\n")

	for i := range m.inputs {
		b.WriteString(m.inputs[i].View())
		if i < len(m.inputs)-1 {
			b.WriteRune('\n')
			b.WriteRune('\n')
		}
	}

	submitHint := m.styles.TextMuted.Render("\n\nPress Enter on the last field to submit.")
	b.WriteString(submitHint)

	return lipgloss.NewStyle().Padding(1, 2).Render(b.String())
}

func (m AddContextModel) SetSize(w, h int) AddContextModel {
	m.width = w
	// The view wraps everything in Padding(1, 2), so the actual text input
	// width is the container width minus 2*2 (padding) for a left/right
	// margin of 1.
	inputW := max(w-4, 8)
	for i := range m.inputs {
		m.inputs[i].Width = inputW
	}
	return m
}
