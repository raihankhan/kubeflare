package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// YAMLViewModel displays a YAML manifest in a scrollable viewport. It is
// pushed onto the nav stack by the Secret/ConfigMap/Pod list views when
// the user presses 'y'.
type YAMLViewModel struct {
	factory  *kube.ClientFactory
	ctxName  string
	nsName   string
	kind     string // e.g. "Secret", "Pod"
	name     string
	content  string
	loading  bool
	err      string
	viewport viewport.Model
	ready    bool
	styles   *Styles
}

type (
	yamlLoadedMsg struct{ content string }
	yamlErrMsg    struct{ err error }
)

func NewYAMLViewModel(factory *kube.ClientFactory, ctxName, nsName, kind, name string, styles *Styles) YAMLViewModel {
	return YAMLViewModel{
		factory: factory,
		ctxName: ctxName,
		nsName:  nsName,
		kind:    kind,
		name:    name,
		styles:  styles,
		loading: true,
	}
}

func (m YAMLViewModel) Init() tea.Cmd { return m.load() }

func (m YAMLViewModel) load() tea.Cmd {
	factory, ctxName, nsName, kind, name := m.factory, m.ctxName, m.nsName, m.kind, m.name
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return yamlErrMsg{err: err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		var obj any
		switch strings.ToLower(kind) {
		case "secret":
			o, err := client.CoreV1().Secrets(nsName).Get(ctx, name, metav1.GetOptions{})
			if err != nil {
				return yamlErrMsg{err: err}
			}
			obj = o
		case "configmap":
			o, err := client.CoreV1().ConfigMaps(nsName).Get(ctx, name, metav1.GetOptions{})
			if err != nil {
				return yamlErrMsg{err: err}
			}
			obj = o
		case "pod":
			o, err := client.CoreV1().Pods(nsName).Get(ctx, name, metav1.GetOptions{})
			if err != nil {
				return yamlErrMsg{err: err}
			}
			obj = o
		default:
			return yamlErrMsg{err: fmt.Errorf("unsupported kind %q", kind)}
		}
		out, err := yaml.Marshal(obj)
		if err != nil {
			return yamlErrMsg{err: err}
		}
		return yamlLoadedMsg{content: string(out)}
	}
}

func (m YAMLViewModel) SetSize(w, h int) YAMLViewModel {
	if !m.ready {
		m.viewport = viewport.New(w, h)
		m.viewport.SetContent(m.content)
		m.ready = true
		return m
	}
	m.viewport.Width = w
	m.viewport.Height = h
	return m
}

func (m YAMLViewModel) Update(msg tea.Msg) (YAMLViewModel, tea.Cmd) {
	switch msg := msg.(type) {
	case yamlLoadedMsg:
		m.loading = false
		m.content = msg.content
		if m.ready {
			m.viewport.SetContent(msg.content)
			m.viewport.GotoTop()
		}
		return m, nil
	case yamlErrMsg:
		m.loading = false
		m.err = msg.err.Error()
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case key.Matches(msg, DefaultKeyMap.Refresh):
			return m, m.load()
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m YAMLViewModel) View() string {
	if !m.ready {
		return ""
	}
	header := m.styles.TextAccent.Bold(true).Padding(0, 1).
		Render(fmt.Sprintf("YAML: %s/%s", m.kind, m.name))
	hint := m.styles.TextFaint.Render("[r] refresh  [esc] back")
	if m.err != "" {
		errStr := m.styles.ErrorSoft.Render("Error: " + m.err)
		return lipgloss.JoinVertical(lipgloss.Left, header, errStr, hint)
	}
	if m.loading {
		return lipgloss.JoinVertical(lipgloss.Left, header, "  Loading…", hint)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, m.viewport.View(), hint)
}
