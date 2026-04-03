package ui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// ── internal messages ──────────────────────────────────────────────────────

type contextListLoadedMsg struct{ contexts []kube.KubeContext }
type contextListErrMsg struct{ err error }
type namespacesLoadedMsg struct{ namespaces []string }
type namespacesErrMsg struct{ err error }
type secretsLoadedMsg struct{ secrets []corev1.Secret }
type secretsErrMsg struct{ err error }
type statusClearMsg struct{}

// ── app state ──────────────────────────────────────────────────────────────

type appState int

const (
	stateGreeting appState = iota
	stateMain
)

// AppModel is the root Bubble Tea model.
type AppModel struct {
	state  appState
	width  int
	height int

	kubeconfigPath string
	currentCtx     string
	currentNS      string
	factory        *kube.ClientFactory

	navStack       NavStack
	sidebarFocused bool // when true, keys go to sidebar; otherwise to main content
	styles         *Styles
	theme          Theme

	// sub-models
	sidebar        SidebarModel
	contextView    ContextListModel
	addContextView AddContextModel
	namespaceView  NamespaceListModel
	secretView     SecretListModel
	secretForm     SecretFormModel
	spinner        spinner.Model

	// status bar
	statusText  string
	statusIsErr bool
}

// NewAppModel builds the initial app model.
func NewAppModel(kubeconfigPath, contextOverride, nsOverride string) AppModel {
	if kubeconfigPath == "" {
		home, _ := os.UserHomeDir()
		kubeconfigPath = filepath.Join(home, ".kube", "config")
	}

	theme := KubeflareTheme
	styles := NewStyles(theme)

	currentCtx := contextOverride
	if currentCtx == "" {
		if ctx, err := kube.CurrentContext(kubeconfigPath); err == nil {
			currentCtx = ctx
		}
	}

	currentNS := nsOverride
	if currentNS == "" {
		currentNS = "default"
	}

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = lipgloss.NewStyle().Foreground(theme.Primary)

	return AppModel{
		state:          stateGreeting,
		kubeconfigPath: kubeconfigPath,
		currentCtx:     currentCtx,
		currentNS:      currentNS,
		factory:        kube.NewClientFactory(kubeconfigPath),
		navStack:       NewNavStack(),
		styles:         styles,
		theme:          theme,
		sidebar:        NewSidebarModel(styles),
		contextView:    NewContextListModel(styles),
		addContextView: NewAddContextModel(kubeconfigPath, styles),
		namespaceView:  NewNamespaceListModel(styles),
		secretView:     NewSecretListModel(styles),
		secretForm:     NewSecretFormModel(kube.NewClientFactory(kubeconfigPath), currentCtx, currentNS, styles, nil),
		spinner:        sp,
	}
}

// ── tea.Model ─────────────────────────────────────────────────────────────

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		loadContextsCmd(m.kubeconfigPath),
	)
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// ── window resize ──
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		contentH := m.contentHeight()
		m.sidebar = m.sidebar.SetSize(sidebarWidth, m.bodyHeight())
		m.contextView = m.contextView.SetSize(m.mainWidth(), contentH)
		m.addContextView = m.addContextView.SetSize(m.mainWidth(), contentH)
		m.namespaceView = m.namespaceView.SetSize(m.mainWidth(), contentH)
		m.secretView = m.secretView.SetSize(m.mainWidth(), contentH)
		m.secretForm = m.secretForm.SetSize(m.mainWidth(), contentH)
		return m, nil

	// ── greeting: any key enters main UI ──
	case tea.KeyMsg:
		if m.state == stateGreeting {
			m.state = stateMain
			return m, nil
		}
		if key.Matches(msg, DefaultKeyMap.Quit) {
			return m, tea.Quit
		}

	// ── spinner ──
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	// ── context data ──
	case contextListLoadedMsg:
		m.contextView = m.contextView.SetContexts(msg.contexts, m.currentCtx)
		return m, nil

	case contextListErrMsg:
		m.statusText = "Failed to load contexts: " + msg.err.Error()
		m.statusIsErr = true
		return m, clearStatusAfter(5 * time.Second)

	// ── context selected → switch + load namespaces ──
	case ContextSelectedMsg:
		if err := kube.SetCurrentContext(m.kubeconfigPath, msg.ContextName); err != nil {
			m.statusText = "Context switch failed: " + err.Error()
			m.statusIsErr = true
			return m, clearStatusAfter(5 * time.Second)
		}
		m.currentCtx = msg.ContextName
		m.statusText = "✓ Switched to context: " + msg.ContextName
		m.statusIsErr = false
		m.navStack.Push(ViewNamespaceList)
		m.sidebar = m.sidebar.SetCurrent(ViewNamespaceList)
		return m, tea.Batch(
			loadNamespacesCmd(m.factory, msg.ContextName),
			clearStatusAfter(4*time.Second),
		)

	// ── context added ──
	case ContextAddedMsg:
		m.statusText = "✓ Added context: " + msg.ContextName
		m.statusIsErr = false
		m.navStack.Back()
		m.sidebar = m.sidebar.SetCurrent(ViewContextList)
		// Reset the form in add context view
		m.addContextView = NewAddContextModel(m.kubeconfigPath, m.styles)
		m.addContextView = m.addContextView.SetSize(m.mainWidth(), m.contentHeight())
		return m, tea.Batch(
			loadContextsCmd(m.kubeconfigPath),
			clearStatusAfter(4*time.Second),
		)

	// ── namespace data ──
	case namespacesLoadedMsg:
		m.namespaceView = m.namespaceView.SetNamespaces(msg.namespaces, m.currentNS)
		return m, nil

	case namespacesErrMsg:
		m.statusText = "Failed to load namespaces: " + msg.err.Error()
		m.statusIsErr = true
		return m, clearStatusAfter(5 * time.Second)

	// ── secrets data ──
	case secretsLoadedMsg:
		m.secretView = m.secretView.SetSecrets(msg.secrets)
		return m, nil

	case secretsErrMsg:
		m.statusText = "Failed to load secrets: " + msg.err.Error()
		m.statusIsErr = true
		return m, clearStatusAfter(5 * time.Second)

	// ── secret actions ──
	case SecretActionMsg:
		if msg.Action == "add" {
			m.secretForm = NewSecretFormModel(m.factory, m.currentCtx, m.currentNS, m.styles, nil)
			m.secretForm = m.secretForm.SetSize(m.mainWidth(), m.contentHeight())
			m.navStack.Push(ViewSecretForm)
			return m, nil
		} else if msg.Action == "edit" {
			m.secretForm = NewSecretFormModel(m.factory, m.currentCtx, m.currentNS, m.styles, msg.Secret)
			m.secretForm = m.secretForm.SetSize(m.mainWidth(), m.contentHeight())
			m.navStack.Push(ViewSecretForm)
			return m, nil
		} else if msg.Action == "delete" {
			client, err := m.factory.ForContext(m.currentCtx)
			if err == nil {
				kube.DeleteSecret(context.Background(), client, m.currentNS, msg.Secret.Name)
			}
			return m, tea.Batch(
				loadSecretsCmd(m.factory, m.currentCtx, m.currentNS),
				func() tea.Msg { return SecretSavedMsg{Name: msg.Secret.Name + " (deleted)"} },
			)
		}

	case SecretSavedMsg:
		m.statusText = "✓ Saved secret: " + msg.Name
		m.statusIsErr = false
		if m.navStack.Current() == ViewSecretForm {
			m.navStack.Back()
		}
		return m, tea.Batch(
			loadSecretsCmd(m.factory, m.currentCtx, m.currentNS),
			clearStatusAfter(4*time.Second),
		)

	case SecretErrMsg:
		m.statusText = "Error: " + msg.Err.Error()
		m.statusIsErr = true
		return m, clearStatusAfter(5 * time.Second)

	// ── namespace selected → persist ──
	case NamespaceSelectedMsg:
		if err := kube.SetContextNamespace(m.kubeconfigPath, m.currentCtx, msg.Namespace); err != nil {
			m.statusText = "Namespace switch failed: " + err.Error()
			m.statusIsErr = true
			return m, clearStatusAfter(5 * time.Second)
		}
		m.currentNS = msg.Namespace
		m.statusText = "✓ Namespace set to: " + msg.Namespace
		m.statusIsErr = false
		m.navStack.Back()
		m.sidebar = m.sidebar.SetCurrent(ViewContextList)
		m.namespaceView = m.namespaceView.SetNamespaces(nil, msg.Namespace)
		return m, tea.Batch(
			loadContextsCmd(m.kubeconfigPath),
			clearStatusAfter(4*time.Second),
		)

	// ── back navigation ──
	case NavigateBackMsg:
		prev := m.navStack.Back()
		m.sidebar = m.sidebar.SetCurrent(prev)
		return m, nil

	// ── sidebar item clicked ──
	case SidebarSelectedMsg:
		m.navStack.Push(msg.View)
		m.sidebar = m.sidebar.SetCurrent(msg.View)
		m.sidebarFocused = false
		m.sidebar = m.sidebar.SetFocused(false)

		var cmd tea.Cmd
		if msg.View == ViewSecretList {
			cmd = loadSecretsCmd(m.factory, m.currentCtx, m.currentNS)
		}

		return m, cmd

	// ── status clear ──
	case statusClearMsg:
		m.statusText = ""
		m.statusIsErr = false
		return m, nil
	}

	// ── delegate to active sub-model ──
	if m.state == stateMain {
		return m.updateActiveView(msg)
	}

	return m, nil
}

// updateActiveView routes key events to either the sidebar or the current
// content view — never both simultaneously.
func (m AppModel) updateActiveView(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Tab toggles sidebar focus.
	if kmsg, ok := msg.(tea.KeyMsg); ok && key.Matches(kmsg, DefaultKeyMap.Tab) {
		m.sidebarFocused = !m.sidebarFocused
		m.sidebar = m.sidebar.SetFocused(m.sidebarFocused)
		return m, nil
	}

	if m.sidebarFocused {
		var cmd tea.Cmd
		m.sidebar, cmd = m.sidebar.Update(msg)
		return m, cmd
	}

	// Main content area receives the event.
	var cmd tea.Cmd
	switch m.navStack.Current() {
	case ViewContextList:
		m.contextView, cmd = m.contextView.Update(msg)
	case ViewAddContext:
		m.addContextView, cmd = m.addContextView.Update(msg)
	case ViewNamespaceList:
		m.namespaceView, cmd = m.namespaceView.Update(msg)
	case ViewSecretList:
		m.secretView, cmd = m.secretView.Update(msg)
	case ViewSecretForm:
		m.secretForm, cmd = m.secretForm.Update(msg)
	}
	return m, cmd
}

// ── view ──────────────────────────────────────────────────────────────────

func (m AppModel) View() string {
	if m.width == 0 {
		return ""
	}

	if m.state == stateGreeting {
		return RenderGreeting(m.width, m.height, m.theme, m.spinner.View(), !m.contextView.loading)
	}

	topBar := RenderTopBar(m.width, m.currentCtx, m.currentNS, m.theme)

	sidebar := m.sidebar.View()

	header := m.renderViewHeader()
	activeView := m.renderActiveView()

	mainArea := lipgloss.NewStyle().
		Width(m.mainWidth()).
		Height(m.bodyHeight()).
		Render(header + "\n" + activeView)

	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainArea)

	statusBar := RenderStatusBar(m.width, m.statusText, m.statusIsErr, m.statusHints(), m.theme)

	return lipgloss.JoinVertical(lipgloss.Left, topBar, body, statusBar)
}

// renderViewHeader builds the 2-line header (title + separator) above content.
func (m AppModel) renderViewHeader() string {
	names := map[ViewState]string{
		ViewContextList:   "Contexts",
		ViewAddContext:    "Add Context",
		ViewNamespaceList: "Namespaces",
		ViewPodList:       "Pods",
		ViewSecretList:    "Secrets",
		ViewSecretForm:    "Secret Form",
		ViewConfigMapList: "ConfigMaps",
		ViewPortForward:   "Port Forwards",
		ViewDebugPod:      "Tools",
		ViewRBAC:          "RBAC",
		ViewHeatmap:       "Heatmap",
		ViewMultiWatch:    "Multi-Watch",
	}
	viewName := names[m.navStack.Current()]
	if viewName == "" {
		viewName = "View"
	}

	w := m.mainWidth()

	title := lipgloss.NewStyle().
		Foreground(m.theme.Secondary).Bold(true).
		Render("  " + viewName)

	var hint string
	if m.sidebarFocused {
		hint = lipgloss.NewStyle().Foreground(m.theme.Warning).
			Render("[tab] back to content  [↑↓/jk] navigate  [↵] select  ")
	} else {
		hint = lipgloss.NewStyle().Foreground(m.theme.Subtle).
			Render("[tab] focus nav  [/] search  [↵] select  ")
	}

	titleW := lipgloss.Width(title)
	hintW := lipgloss.Width(hint)
	pad := w - titleW - hintW
	if pad < 1 {
		pad = 1
	}

	line1 := lipgloss.NewStyle().
		Background(m.theme.Surface).
		Width(w).
		Render(title + strings.Repeat(" ", pad) + hint)

	sep := lipgloss.NewStyle().
		Foreground(m.theme.Subtle).
		Render(strings.Repeat("─", w))

	return line1 + "\n" + sep
}

func (m AppModel) renderActiveView() string {
	switch m.navStack.Current() {
	case ViewContextList:
		return m.contextView.View()
	case ViewAddContext:
		return m.addContextView.View()
	case ViewNamespaceList:
		return m.namespaceView.View()
	case ViewSecretList:
		return m.secretView.View()
	case ViewSecretForm:
		return m.secretForm.View()
	default:
		return lipgloss.NewStyle().
			Foreground(m.theme.Subtle).
			Padding(2, 2).
			Render("Coming soon in a future phase…")
	}
}

// statusHints returns key hints appropriate for the current mode.
func (m AppModel) statusHints() []KeyHint {
	if m.sidebarFocused {
		return []KeyHint{
			{Key: "↑↓/jk", Desc: "nav"},
			{Key: "↵", Desc: "select"},
			{Key: "tab", Desc: "back to content"},
			{Key: "q", Desc: "quit"},
		}
	}
	return DefaultHints()
}

// ── helpers ───────────────────────────────────────────────────────────────

const sidebarWidth = 24

func (m AppModel) bodyHeight() int {
	if m.height < 5 {
		return 3
	}
	return m.height - 3 // topbar (2 lines) + statusbar (1 line)
}

// contentHeight is the height available for list content after the view header.
func (m AppModel) contentHeight() int {
	h := m.bodyHeight() - 2 // subtract view header (title + separator)
	if h < 5 {
		return 5
	}
	return h
}

func (m AppModel) mainWidth() int {
	w := m.width - sidebarWidth - 1 // sidebar right border eats 1 col
	if w < 10 {
		return 10
	}
	return w
}

// ── tea.Cmd factories ─────────────────────────────────────────────────────

func loadContextsCmd(kubeconfigPath string) tea.Cmd {
	return func() tea.Msg {
		contexts, err := kube.ListContexts(kubeconfigPath)
		if err != nil {
			return contextListErrMsg{err}
		}
		return contextListLoadedMsg{contexts}
	}
}

func loadNamespacesCmd(factory *kube.ClientFactory, contextName string) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return namespacesErrMsg{err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		nsList, err := kube.ListNamespaces(ctx, client)
		if err != nil {
			return namespacesErrMsg{err}
		}
		return namespacesLoadedMsg{nsList}
	}
}

func loadSecretsCmd(factory *kube.ClientFactory, contextName, namespace string) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return secretsErrMsg{err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		secrets, err := kube.ListSecrets(ctx, client, namespace)
		if err != nil {
			return secretsErrMsg{err}
		}
		return secretsLoadedMsg{secrets}
	}
}

func clearStatusAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return statusClearMsg{}
	})
}
