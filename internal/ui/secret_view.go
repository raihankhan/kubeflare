package ui

import (
	"fmt"
	"io"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

// SecretActionMsg is sent to handle actions (Add, Edit, Delete)
type SecretActionMsg struct {
	Action string // "add", "edit", "delete"
	Secret *corev1.Secret
}

type secretItem struct {
	secret corev1.Secret
}

func (s secretItem) FilterValue() string { return s.secret.Name }

type secretDelegate struct {
	itemWidth int
}

func (d secretDelegate) Height() int                             { return 2 }
func (d secretDelegate) Spacing() int                            { return 1 }
func (d secretDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d secretDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(secretItem)
	if !ok {
		return
	}
	s := item.secret
	isSel := index == m.Index()

	var nameStyle lipgloss.Style
	if isSel {
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#C0A0FF")).Bold(true)
	} else {
		nameStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EDE0FF"))
	}

	name := "  " + nameStyle.Render(s.Name)

	age := time.Since(s.CreationTimestamp.Time).Round(time.Minute).String()
	meta := fmt.Sprintf("    Type: %s  |  Data keys: %d  |  Age: %s",
		s.Type, len(s.Data), age)
	metaStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#9370DB"))
	if isSel {
		metaStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5"))
	}
	metaStr := metaStyle.Render(meta)

	if isSel {
		bg := lipgloss.NewStyle().Background(lipgloss.Color("#1A0030")).Width(d.itemWidth)
		name = bg.Render(name)
		metaStr = bg.Render(metaStr)
	}

	fmt.Fprintf(w, "%s\n%s", name, metaStr) //nolint:errcheck
}

type SecretListModel struct {
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

func NewSecretListModel(styles *Styles) SecretListModel {
	d := secretDelegate{itemWidth: 80}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.StatusBar = lipgloss.NewStyle().Foreground(lipgloss.Color("#6A4A8A")).Padding(0, 1)
	l.Styles.FilterCursor = lipgloss.NewStyle().Foreground(lipgloss.Color("#B06EF5"))
	l.FilterInput.PromptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#9370DB"))
	l.FilterInput.TextStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EDE0FF"))

	return SecretListModel{list: l, styles: styles, loading: true, width: 80}
}

func (m SecretListModel) SetSecrets(secrets []corev1.Secret) SecretListModel {
	items := make([]list.Item, len(secrets))
	for i, s := range secrets {
		items[i] = secretItem{secret: s}
	}
	m.list.SetItems(items)
	m.loading = false
	return m
}

func (m SecretListModel) SetSize(w, h int) SecretListModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(secretDelegate{itemWidth: w})
	return m
}

func (m SecretListModel) Init() tea.Cmd { return nil }

func (m SecretListModel) Update(msg tea.Msg) (SecretListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		if key.Matches(msg, DefaultKeyMap.Back) {
			return m, func() tea.Msg { return NavigateBackMsg{} }
		}
		switch msg.String() {
		case "a":
			return m, func() tea.Msg { return SecretActionMsg{Action: "add"} }
		case "e":
			if item, ok := m.list.SelectedItem().(secretItem); ok {
				return m, func() tea.Msg { return SecretActionMsg{Action: "edit", Secret: &item.secret} }
			}
		case "x":
			if item, ok := m.list.SelectedItem().(secretItem); ok {
				return m, func() tea.Msg { return SecretActionMsg{Action: "delete", Secret: &item.secret} }
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m SecretListModel) View() string {
	if m.loading {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#9370DB")).Padding(1, 2).Render("Loading secrets…")
	}
	if len(m.list.Items()) == 0 {
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#6A4A8A")).Padding(1, 2).Render("No secrets found in this namespace. Press 'a' to add one.")
	}
	return m.list.View()
}
