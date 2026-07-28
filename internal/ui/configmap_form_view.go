package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

type ConfigMapSavedMsg struct {
	Name string
}

type ConfigMapErrMsg struct {
	Err error
}

type ConfigMapFormModel struct {
	kubeFactory *kube.ClientFactory
	ctxName     string
	nsName      string

	isEdit  bool
	nameInp textinput.Model
	dataTxt textarea.Model

	focused int
	styles  *Styles
	width   int
}

func NewConfigMapFormModel(factory *kube.ClientFactory, ctxName, nsName string, styles *Styles, existing *corev1.ConfigMap) ConfigMapFormModel {
	nameInp := textinput.New()
	nameInp.Placeholder = "ConfigMap Name"
	nameInp.CharLimit = 253
	nameInp.PromptStyle = styles.InputPrompt
	nameInp.TextStyle = styles.InputText
	nameInp.Focus()

	dataTxt := textarea.New()
	dataTxt.Placeholder = "KEY1=value1\nKEY2=value2\n..."
	dataTxt.SetHeight(15)
	dataTxt.ShowLineNumbers = true

	isEdit := false
	if existing != nil {
		isEdit = true
		nameInp.SetValue(existing.Name)
		var b strings.Builder
		for k, v := range existing.Data {
			fmt.Fprintf(&b, "%s=%s\n", k, v)
		}
		dataTxt.SetValue(b.String())
	}

	return ConfigMapFormModel{
		kubeFactory: factory,
		ctxName:     ctxName,
		nsName:      nsName,
		isEdit:      isEdit,
		nameInp:     nameInp,
		dataTxt:     dataTxt,
		focused:     0,
		styles:      styles,
	}
}

func (m ConfigMapFormModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m ConfigMapFormModel) Update(msg tea.Msg) (ConfigMapFormModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case tea.KeyCtrlS:
			return m, m.submit()
		case tea.KeyTab:
			m.focused++
			if m.focused > 1 {
				m.focused = 0
			}
			cmds = append(cmds, m.updateFocus())
			return m, tea.Batch(cmds...)
		case tea.KeyShiftTab:
			m.focused--
			if m.focused < 0 {
				m.focused = 1
			}
			cmds = append(cmds, m.updateFocus())
			return m, tea.Batch(cmds...)
		case tea.KeyEnter:
			if m.focused < 1 {
				m.focused++
				cmds = append(cmds, m.updateFocus())
				return m, tea.Batch(cmds...)
			}
		}
	}

	var cmd tea.Cmd
	if m.focused == 0 {
		m.nameInp, cmd = m.nameInp.Update(msg)
		cmds = append(cmds, cmd)
	} else if m.focused == 1 {
		m.dataTxt, cmd = m.dataTxt.Update(msg)
		cmds = append(cmds, cmd)
	}

	if _, ok := msg.(tea.KeyMsg); !ok {
		m.nameInp, cmd = m.nameInp.Update(msg)
		cmds = append(cmds, cmd)
		m.dataTxt, cmd = m.dataTxt.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *ConfigMapFormModel) updateFocus() tea.Cmd {
	var cmds []tea.Cmd
	m.nameInp.Blur()
	m.dataTxt.Blur()

	m.nameInp.PromptStyle = m.styles.InputPromptDim
	m.nameInp.TextStyle = m.styles.InputTextDim

	switch m.focused {
	case 0:
		cmds = append(cmds, m.nameInp.Focus())
		m.nameInp.PromptStyle = m.styles.InputPrompt
		m.nameInp.TextStyle = m.styles.InputText
	case 1:
		cmds = append(cmds, m.dataTxt.Focus())
	}
	return tea.Batch(cmds...)
}

func (m ConfigMapFormModel) submit() tea.Cmd {
	return func() tea.Msg {
		name := strings.TrimSpace(m.nameInp.Value())
		if name == "" {
			return ConfigMapErrMsg{Err: fmt.Errorf("configmap name cannot be empty")}
		}

		dataLines := strings.Split(m.dataTxt.Value(), "\n")
		dataMap := make(map[string]string)
		for _, line := range dataLines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				k := strings.TrimSpace(parts[0])
				v := strings.TrimSpace(parts[1])
				if k != "" {
					dataMap[k] = v
				}
			}
		}

		configMap := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: m.nsName,
			},
			Data: dataMap,
		}

		client, err := m.kubeFactory.ForContext(m.ctxName)
		if err != nil {
			return ConfigMapErrMsg{Err: fmt.Errorf("failed to get client: %w", err)}
		}

		importCtx := context.Background()
		if m.isEdit {
			err = kube.UpdateConfigMap(importCtx, client, m.nsName, configMap)
		} else {
			err = kube.CreateConfigMap(importCtx, client, m.nsName, configMap)
		}

		if err != nil {
			return ConfigMapErrMsg{Err: err}
		}

		return ConfigMapSavedMsg{Name: name}
	}
}

func (m ConfigMapFormModel) View() string {
	var b strings.Builder

	action := "Create"
	if m.isEdit {
		action = "Update"
	}
	title := m.styles.TextAccent.Bold(true).Render(action + " ConfigMap\n")
	b.WriteString(title)
	b.WriteString("\n")

	b.WriteString(m.nameInp.View())
	b.WriteString("\n\n")

	dataLabel := m.styles.TextMuted.Render("ConfigMap Data (KEY=VALUE pairs):")
	b.WriteString(dataLabel)
	b.WriteString("\n")
	b.WriteString(m.dataTxt.View())
	b.WriteString("\n")

	saveHint := m.styles.TextFaint.Render("\nPress Ctrl+S to save, ESC to cancel.")
	b.WriteString(saveHint)

	return lipgloss.NewStyle().Padding(1, 2).Render(b.String())
}

func (m ConfigMapFormModel) SetSize(w, h int) ConfigMapFormModel {
	m.width = w
	// Padding(1, 2) wrapping costs 4 cols; reserve at least 8 for sanity.
	innerW := max(w-4, 8)
	m.nameInp.Width = innerW
	m.dataTxt.SetWidth(innerW)
	// Title (2) + label (1) + save hint (1) + padding (4) ≈ 8 rows overhead.
	txtH := max(h-8, 3)
	m.dataTxt.SetHeight(txtH)
	return m
}
