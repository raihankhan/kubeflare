package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/raihankhan/kubeflare/internal/kube"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SecretSavedMsg is sent when a secret is created or updated successfully.
type SecretSavedMsg struct {
	Name string
}

type SecretErrMsg struct {
	Err error
}

var secretTypes = []string{
	string(corev1.SecretTypeOpaque),
	string(corev1.SecretTypeTLS),
	string(corev1.SecretTypeDockerConfigJson),
	string(corev1.SecretTypeBasicAuth),
	string(corev1.SecretTypeSSHAuth),
	string(corev1.SecretTypeServiceAccountToken),
}

type SecretFormModel struct {
	kubeFactory *kube.ClientFactory
	ctxName     string
	nsName      string

	isEdit  bool
	nameInp textinput.Model
	typeIdx int
	dataTxt textarea.Model

	focused int
	styles  *Styles
	width   int
}

func NewSecretFormModel(factory *kube.ClientFactory, ctxName, nsName string, styles *Styles, existing *corev1.Secret) SecretFormModel {
	nameInp := textinput.New()
	nameInp.Placeholder = "Secret Name"
	nameInp.CharLimit = 253
	nameInp.PromptStyle = styles.InputPrompt
	nameInp.TextStyle = styles.InputText
	nameInp.Focus()

	typeIdx := 0

	dataTxt := textarea.New()
	dataTxt.Placeholder = "KEY1=value1\nKEY2=value2\n..."
	dataTxt.SetHeight(10)
	dataTxt.ShowLineNumbers = true

	isEdit := false
	if existing != nil {
		isEdit = true
		nameInp.SetValue(existing.Name)
		for i, t := range secretTypes {
			if string(existing.Type) == t {
				typeIdx = i
				break
			}
		}
		var b strings.Builder
		for k, v := range existing.Data {
			fmt.Fprintf(&b, "%s=%s\n", k, string(v))
		}
		dataTxt.SetValue(b.String())
	}

	m := SecretFormModel{
		kubeFactory: factory,
		ctxName:     ctxName,
		nsName:      nsName,
		isEdit:      isEdit,
		nameInp:     nameInp,
		typeIdx:     typeIdx,
		dataTxt:     dataTxt,
		focused:     0,
		styles:      styles,
	}
	m.updatePlaceholder()
	return m
}

func (m *SecretFormModel) updatePlaceholder() {
	switch secretTypes[m.typeIdx] {
	case string(corev1.SecretTypeOpaque):
		m.dataTxt.Placeholder = "KEY1=value1\nKEY2=value2\n..."
	case string(corev1.SecretTypeTLS):
		m.dataTxt.Placeholder = "tls.crt=cert_data\ntls.key=key_data"
	case string(corev1.SecretTypeDockerConfigJson):
		m.dataTxt.Placeholder = ".dockerconfigjson={\"auths\":...}"
	case string(corev1.SecretTypeBasicAuth):
		m.dataTxt.Placeholder = "username=admin\npassword=secret"
	case string(corev1.SecretTypeSSHAuth):
		m.dataTxt.Placeholder = "ssh-privatekey=-----BEGIN OPENSSH PRIVATE KEY-----\n..."
	case string(corev1.SecretTypeServiceAccountToken):
		m.dataTxt.Placeholder = "ca.crt=...\nnamespace=...\ntoken=..."
	}
}

func (m SecretFormModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m SecretFormModel) Update(msg tea.Msg) (SecretFormModel, tea.Cmd) {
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
			if m.focused > 2 {
				m.focused = 0
			}
			cmds = append(cmds, m.updateFocus())
			return m, tea.Batch(cmds...)
		case tea.KeyShiftTab:
			m.focused--
			if m.focused < 0 {
				m.focused = 2
			}
			cmds = append(cmds, m.updateFocus())
			return m, tea.Batch(cmds...)
		case tea.KeyEnter:
			if m.focused < 2 {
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
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			switch keyMsg.Type {
			case tea.KeyLeft:
				m.typeIdx--
				if m.typeIdx < 0 {
					m.typeIdx = len(secretTypes) - 1
				}
				m.updatePlaceholder()
			case tea.KeyRight:
				m.typeIdx++
				if m.typeIdx >= len(secretTypes) {
					m.typeIdx = 0
				}
				m.updatePlaceholder()
			}
		}
	} else if m.focused == 2 {
		m.dataTxt, cmd = m.dataTxt.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Because of blink
	if _, ok := msg.(tea.KeyMsg); !ok {
		m.nameInp, cmd = m.nameInp.Update(msg)
		cmds = append(cmds, cmd)
		m.dataTxt, cmd = m.dataTxt.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m *SecretFormModel) updateFocus() tea.Cmd {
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
		// inline selector doesn't use Focus()
	case 2:
		cmds = append(cmds, m.dataTxt.Focus())
	}
	return tea.Batch(cmds...)
}

func (m SecretFormModel) submit() tea.Cmd {
	return func() tea.Msg {
		name := strings.TrimSpace(m.nameInp.Value())
		if name == "" {
			return SecretErrMsg{Err: fmt.Errorf("secret name cannot be empty")}
		}

		secType := corev1.SecretType(secretTypes[m.typeIdx])

		dataLines := strings.Split(m.dataTxt.Value(), "\n")
		dataMap := make(map[string][]byte)
		for _, line := range dataLines {
			// Skip blank lines and comments. Trim only the leading/trailing
			// whitespace of the *key* so multi-line values (PEM, JSON,
			// dockerconfigjson) are preserved verbatim.
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				k := strings.TrimSpace(parts[0])
				// Keep the raw value — don't TrimSpace, since that would
				// drop PEM newlines / leading indentation.
				v := parts[1]
				if k != "" {
					dataMap[k] = []byte(v)
				}
			}
		}

		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      name,
				Namespace: m.nsName,
			},
			Type: secType,
			Data: dataMap,
		}

		client, err := m.kubeFactory.ForContext(m.ctxName)
		if err != nil {
			return SecretErrMsg{Err: fmt.Errorf("failed to get client: %w", err)}
		}

		// Import context
		importCtx := context.Background()

		// Pre-flight: TLS secrets must have valid PEM bytes before we
		// hand them to the API server. Saves a round-trip and surfaces a
		// cleaner error message.
		if secType == corev1.SecretTypeTLS {
			if err := kube.ValidateTLSData(dataMap); err != nil {
				return SecretErrMsg{Err: fmt.Errorf("invalid TLS secret: %w", err)}
			}
		}

		if m.isEdit {
			err = kube.UpdateSecret(importCtx, client, m.nsName, secret)
		} else {
			err = kube.CreateSecret(importCtx, client, m.nsName, secret)
		}

		if err != nil {
			return SecretErrMsg{Err: err}
		}

		return SecretSavedMsg{Name: name}
	}
}

func (m SecretFormModel) View() string {
	var b strings.Builder

	action := "Create"
	if m.isEdit {
		action = "Update"
	}
	title := m.styles.TextAccent.Bold(true).Render(action + " Secret\n")
	b.WriteString(title)
	b.WriteString("\n")

	b.WriteString(m.nameInp.View())
	b.WriteString("\n\n")

	var typeStr string
	if m.focused == 1 {
		typeStr = m.styles.TextAccent.Render("Secret Type:")
		typeStr += m.styles.PureWhite.Bold(true).Render("  ← " + secretTypes[m.typeIdx] + " →")
	} else {
		typeStr = m.styles.TextMuted.Render("Secret Type:  " + secretTypes[m.typeIdx])
	}
	b.WriteString(typeStr)
	b.WriteString("\n\n")

	dataLabel := m.styles.TextMuted.Render("Secret Data (KEY=VALUE pairs):")
	b.WriteString(dataLabel)
	b.WriteString("\n")
	b.WriteString(m.dataTxt.View())
	b.WriteString("\n")

	saveHint := m.styles.TextFaint.Render("\nPress Ctrl+S to save, ESC to cancel.")
	b.WriteString(saveHint)

	return lipgloss.NewStyle().Padding(1, 2).Render(b.String())
}

func (m SecretFormModel) SetSize(w, h int) SecretFormModel {
	m.width = w
	// The view wraps content in Padding(1, 2), so the inputs lose 4 cols.
	innerW := max(w-4, 8)
	m.nameInp.Width = innerW
	m.dataTxt.SetWidth(innerW)
	// Height budget for the textarea: container height minus title (2),
	// type-selector row (2), labels (3) and the save hint (1). Reserve
	// some slack for borders/padding.
	txtH := max(h-9, 3)
	m.dataTxt.SetHeight(txtH)
	return m
}
