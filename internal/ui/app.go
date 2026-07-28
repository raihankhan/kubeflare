package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"github.com/raihankhan/kubeflare/internal/config"
	"github.com/raihankhan/kubeflare/internal/kube"
)

// ── internal messages ──────────────────────────────────────────────────────

type contextListLoadedMsg struct {
	contexts  []kube.KubeContext
	requestID uint64
}
type contextListErrMsg struct {
	err       error
	requestID uint64
}
type namespacesLoadedMsg struct {
	namespaces []string
	requestID  uint64
}
type namespacesErrMsg struct {
	err       error
	requestID uint64
}
type secretsLoadedMsg struct {
	secrets   []corev1.Secret
	requestID uint64
}
type secretsErrMsg struct {
	err       error
	requestID uint64
}
type configMapsLoadedMsg struct {
	configMaps []corev1.ConfigMap
	requestID  uint64
}
type configMapsErrMsg struct {
	err       error
	requestID uint64
}
type podsLoadedMsg struct {
	pods      []corev1.Pod
	requestID uint64
}
type podsErrMsg struct {
	err       error
	requestID uint64
}
type statusClearMsg struct {
	// generation captures the AppModel's statusGen at the time the clear
	// was scheduled. Only clear if the model's statusGen hasn't moved on,
	// so older ticks don't wipe newer status messages.
	generation uint64
}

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

	cfg      config.Config
	cfgStore *config.Store

	navStack       NavStack
	sidebarFocused bool // when true, keys go to sidebar; otherwise to main content
	styles         *Styles
	theme          Theme

	// sub-models
	sidebar            SidebarModel
	contextView        ContextListModel
	addContextView     AddContextModel
	namespaceView      NamespaceListModel
	podView            PodListModel
	podDetailView      PodDetailModel
	logStreamView      LogStreamModel
	secretView         SecretListModel
	secretForm         SecretFormModel
	secretFormReady    bool
	configMapView      ConfigMapListModel
	configMapForm      ConfigMapFormModel
	configMapFormReady bool
	rbacView           RBACModel
	heatmapView        HeatmapModel
	debugPodView       DebugPodModel
	portForwardView    PortForwardModel
	multiWatchView     MultiWatchModel
	yamlView           YAMLViewModel
	yamlReady          bool
	confirmDialog      *ConfirmDialogModel
	spinner            spinner.Model
	palette            *PaletteModel

	// pendingSelect{Secret,ConfigMap,Pod} carry a row name to highlight
	// once the next list-load response arrives. Used by the palette to
	// land the cursor on the chosen resource after a view switch.
	pendingSelectSecret    string
	pendingSelectConfigMap string
	pendingSelectPod       string

	// lastDeleted holds the resource most-recently deleted (or removed
	// via batch). The `u` key recreates it. Each entry has a kind tag
	// because the secret vs. configmap shapes are different. The TTL
	// is enforced implicitly by the user pressing `u` within a 30s
	// window — after that the captured pointer becomes stale relative
	// to the cluster but Kubernetes still tolerates the create because
	// we send the exact original payload.
	lastDeletedSecret    *corev1.Secret
	lastDeletedConfigMap *corev1.ConfigMap
	lastDeletedAt        time.Time

	// status bar
	statusText  string
	statusIsErr bool

	// request IDs are incremented each time we fire a load.  Responses
	// carry the ID they were dispatched with; if the AppModel's counter
	// has moved on, the response is stale and is dropped. This prevents
	// a slow context-A load from clobbering the user's selection of
	// context-B after they've already switched.
	ctxReqID        uint64
	nsReqID         uint64
	secretsReqID    uint64
	configMapsReqID uint64
	podsReqID       uint64
	rbacReqID       uint64
	heatmapReqID    uint64
	multiWatchReqID uint64

	// statusGen is bumped every time a new status message is set. The
	// matching clear command carries the gen at scheduling time and is
	// ignored if a newer status has overwritten the slot meanwhile.
	statusGen uint64
}

// NewAppModel builds the initial app model.
func NewAppModel(kubeconfigPath, contextOverride, nsOverride string, cfg config.Config, cfgStore *config.Store) AppModel {
	if kubeconfigPath == "" {
		home, _ := os.UserHomeDir()
		kubeconfigPath = filepath.Join(home, ".kube", "config")
	}

	theme := ThemeByName(cfg.Theme)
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

	factory := kube.NewClientFactory(kubeconfigPath)

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = lipgloss.NewStyle().Foreground(theme.Primary)

	return AppModel{
		state:          stateGreeting,
		kubeconfigPath: kubeconfigPath,
		currentCtx:     currentCtx,
		currentNS:      currentNS,
		factory:        factory,
		navStack:       NewNavStack(),
		styles:         styles,
		theme:          theme,
		cfg:            cfg,
		cfgStore:       cfgStore,
		sidebar:        NewSidebarModel(styles).SetCurrentCtx(currentCtx).SetCurrentNS(currentNS),
		contextView:    NewContextListModel(styles),
		addContextView: NewAddContextModel(kubeconfigPath, styles),
		namespaceView:  NewNamespaceListModel(styles),
		podView:        NewPodListModel(styles),
		secretView:     NewSecretListModel(styles),
		// secretForm and configMapForm are built lazily when the view is entered
		// so they always reflect the latest currentCtx/currentNS.
		configMapView:   NewConfigMapListModel(styles),
		rbacView:        NewRBACModel(styles),
		heatmapView:     NewHeatmapModel(styles),
		debugPodView:    NewDebugPodModel(styles),
		multiWatchView:  NewMultiWatchModel(styles),
		portForwardView: NewPortForwardModel(styles),
		spinner:         sp,
		ctxReqID:        1,
	}
}

// ── tea.Model ─────────────────────────────────────────────────────────────

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		loadContextsCmd(m.kubeconfigPath, 1),
		healthCheckCmd(m.factory, m.currentCtx),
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
		m.podView = m.podView.SetSize(m.mainWidth(), contentH)
		m.podDetailView = m.podDetailView.SetSize(m.mainWidth(), contentH)
		m.logStreamView = m.logStreamView.SetSize(m.mainWidth(), contentH)
		m.secretView = m.secretView.SetSize(m.mainWidth(), contentH)
		if m.secretFormReady {
			m.secretForm = m.secretForm.SetSize(m.mainWidth(), contentH)
		}
		m.configMapView = m.configMapView.SetSize(m.mainWidth(), contentH)
		if m.configMapFormReady {
			m.configMapForm = m.configMapForm.SetSize(m.mainWidth(), contentH)
		}
		m.rbacView = m.rbacView.SetSize(m.mainWidth(), contentH)
		m.heatmapView = m.heatmapView.SetSize(m.mainWidth(), contentH)
		m.debugPodView = m.debugPodView.SetSize(m.mainWidth(), contentH)
		m.portForwardView = m.portForwardView.SetSize(m.mainWidth(), contentH)
		m.multiWatchView = m.multiWatchView.SetSize(m.mainWidth(), contentH)
		if m.yamlReady {
			m.yamlView = m.yamlView.SetSize(m.mainWidth(), contentH)
		}
		if m.confirmDialog != nil {
			*m.confirmDialog = m.confirmDialog.SetSize(m.mainWidth(), 8)
		}
		if m.palette != nil {
			*m.palette = m.palette.SetSize(m.mainWidth(), m.bodyHeight())
		}
		return m, nil

	// ── greeting: any key enters main UI; ctrl+c / q still quits ──
	case tea.KeyMsg:
		if m.state == stateGreeting {
			// Honour quit bindings even on the splash screen so the user
			// isn't trapped — otherwise ctrl+c would be silently swallowed.
			if key.Matches(msg, DefaultKeyMap.Quit) {
				return m, tea.Quit
			}
			m.state = stateMain
			return m, nil
		}
		if key.Matches(msg, DefaultKeyMap.Quit) {
			return m, tea.Quit
		}

	// ── spinner ──
	case spinner.TickMsg:
		// Only animate the spinner while we're on the greeting screen.
		if m.state != stateGreeting {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	// ── context data ──
	case contextListLoadedMsg:
		if msg.requestID != m.ctxReqID {
			return m, nil // stale response from previous context/load
		}
		m.contextView = m.contextView.SetContexts(msg.contexts, m.currentCtx)
		return m, nil

	case contextListErrMsg:
		if msg.requestID != m.ctxReqID {
			return m, nil
		}
		gen := m.setStatus("Failed to load contexts: "+msg.err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── context selected → switch + load namespaces ──
	case ContextSelectedMsg:
		if err := kube.SetCurrentContext(m.kubeconfigPath, msg.ContextName); err != nil {
			gen := m.setStatus("Context switch failed: "+err.Error(), true)
			return m, clearStatusAfter(5*time.Second, gen)
		}
		m.currentCtx = msg.ContextName
		gen := m.setStatus("✓ Switched to context: "+msg.ContextName, false)
		m.navStack.Push(ViewNamespaceList)
		m.sidebar = m.sidebar.SetCurrent(ViewNamespaceList)
		m.sidebar = m.sidebar.SetCurrentCtx(msg.ContextName)
		m.nsReqID++
		return m, tea.Batch(
			loadNamespacesCmd(m.factory, msg.ContextName, m.nsReqID),
			clearStatusAfter(4*time.Second, gen),
			m.persistConfig(),
			healthCheckCmd(m.factory, msg.ContextName),
		)

	// ── context added ──
	case ContextAddedMsg:
		gen := m.setStatus("✓ Added context: "+msg.ContextName, false)
		m.navStack.Back()
		m.sidebar = m.sidebar.SetCurrent(ViewContextList)
		// Reset the form in add context view
		m.addContextView = NewAddContextModel(m.kubeconfigPath, m.styles)
		m.addContextView = m.addContextView.SetSize(m.mainWidth(), m.contentHeight())
		m.ctxReqID++
		return m, tea.Batch(
			loadContextsCmd(m.kubeconfigPath, m.ctxReqID),
			clearStatusAfter(4*time.Second, gen),
		)

	case contextAddErrMsg:
		gen := m.setStatus("Invalid context: "+msg.err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── show YAML ──
	case ShowYAMLMsg:
		m.yamlView = NewYAMLViewModel(m.factory, m.currentCtx, m.currentNS, msg.Kind, msg.Name, m.styles)
		m.yamlView = m.yamlView.SetSize(m.mainWidth(), m.contentHeight())
		m.yamlReady = true
		m.navStack.Push(ViewYAML)
		return m, m.yamlView.Init()

	case healthCheckDoneMsg:
		// Surface the cluster health as a status badge. We don't fail —
		// the user can still use the TUI with partially healthy clusters.
		if !msg.report.Reachable {
			gen := m.setStatus("⚠ Cluster unreachable: "+strings.Join(msg.report.Warnings, "; "), true)
			return m, clearStatusAfter(5*time.Second, gen)
		}
		if len(msg.report.Warnings) > 0 {
			gen := m.setStatus("⚠ "+strings.Join(msg.report.Warnings, "; "), true)
			return m, clearStatusAfter(8*time.Second, gen)
		}
		gen := m.setStatus("✓ Cluster healthy: "+msg.report.ServerVersion, false)
		return m, clearStatusAfter(4*time.Second, gen)

		// ── confirm dialog ──
	case ConfirmMsg:
		if m.confirmDialog == nil {
			return m, nil
		}
		pending := m.confirmDialog.pending
		m.confirmDialog = nil
		if !msg.Confirmed || pending == nil {
			return m, nil
		}
		return m, pending
	case namespacesLoadedMsg:
		if msg.requestID != m.nsReqID {
			return m, nil
		}
		m.namespaceView = m.namespaceView.SetNamespaces(msg.namespaces, m.currentNS)
		return m, nil

	case namespacesErrMsg:
		if msg.requestID != m.nsReqID {
			return m, nil
		}
		gen := m.setStatus("Failed to load namespaces: "+msg.err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── secrets data ──
	case secretsLoadedMsg:
		if msg.requestID != m.secretsReqID {
			return m, nil
		}
		m.secretView = m.secretView.SetSecrets(msg.secrets)
		if name := m.pendingSelectSecret; name != "" {
			if m.secretView.SelectByName(name) {
				m.pendingSelectSecret = ""
			}
		}
		return m, nil

	case secretsErrMsg:
		if msg.requestID != m.secretsReqID {
			return m, nil
		}
		gen := m.setStatus("Failed to load secrets: "+msg.err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── secret actions ──
	case SecretActionMsg:
		switch msg.Action {
		case "add":
			m.secretForm = NewSecretFormModel(m.factory, m.currentCtx, m.currentNS, m.styles, nil)
			m.secretForm = m.secretForm.SetSize(m.mainWidth(), m.contentHeight())
			m.secretFormReady = true
			m.navStack.Push(ViewSecretForm)
			return m, nil
		case "edit":
			m.secretForm = NewSecretFormModel(m.factory, m.currentCtx, m.currentNS, m.styles, msg.Secret)
			m.secretForm = m.secretForm.SetSize(m.mainWidth(), m.contentHeight())
			m.secretFormReady = true
			m.navStack.Push(ViewSecretForm)
			return m, nil
		case "delete":
			snapshot := msg.Secret.DeepCopy()
			m.lastDeletedSecret = snapshot
			m.lastDeletedAt = time.Now()
			if m.cfg.ConfirmDeletes {
				secName := msg.Secret.Name
				pending := m.deleteSecretCmd(secName)
				d := NewConfirmDialog(
					"Delete secret?",
					"Secret '"+secName+"' in namespace '"+m.currentNS+"' will be permanently removed.",
					"delete", true, pending,
				)
				d = d.SetSize(m.mainWidth(), 8)
				m.confirmDialog = &d
				return m, nil
			}
			client, err := m.factory.ForContext(m.currentCtx)
			if err != nil {
				gen := m.setStatus("Delete failed: "+err.Error(), true)
				return m, clearStatusAfter(5*time.Second, gen)
			}
			if err := kube.DeleteSecret(context.Background(), client, m.currentNS, msg.Secret.Name); err != nil {
				gen := m.setStatus("Delete failed: "+err.Error(), true)
				return m, clearStatusAfter(5*time.Second, gen)
			}
			m.secretsReqID++
			return m, tea.Batch(
				loadSecretsCmd(m.factory, m.currentCtx, m.currentNS, m.secretsReqID),
				func() tea.Msg { return SecretSavedMsg{Name: msg.Secret.Name + " (deleted)"} },
			)
		case "batch_delete":
			// Batch delete doesn't try to snapshot (potentially many
			// secrets). The user can still `u` the most-recent single
			// delete.
			pending := m.batchDeleteSecretsCmd(msg.Names)
			if m.cfg.ConfirmDeletes {
				body := fmt.Sprintf("%d secret(s) in namespace '%s' will be permanently removed.", len(msg.Names), m.currentNS)
				d := NewConfirmDialog(
					"Delete multiple secrets?",
					body,
					"delete", true, pending,
				)
				d = d.SetSize(m.mainWidth(), 8)
				m.confirmDialog = &d
				return m, nil
			}
			return m, pending
		}

	case SecretSavedMsg:
		gen := m.setStatus("✓ Saved secret: "+msg.Name, false)
		if m.navStack.Current() == ViewSecretForm {
			m.navStack.Back()
		}
		m.secretView = m.secretView.ClearSelection()
		m.secretsReqID++
		return m, tea.Batch(
			loadSecretsCmd(m.factory, m.currentCtx, m.currentNS, m.secretsReqID),
			clearStatusAfter(4*time.Second, gen),
		)

	case SecretErrMsg:
		gen := m.setStatus("Error: "+msg.Err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── configmap data ──
	case configMapsLoadedMsg:
		if msg.requestID != m.configMapsReqID {
			return m, nil
		}
		m.configMapView = m.configMapView.SetConfigMaps(msg.configMaps)
		if name := m.pendingSelectConfigMap; name != "" {
			if m.configMapView.SelectByName(name) {
				m.pendingSelectConfigMap = ""
			}
		}
		return m, nil

	case configMapsErrMsg:
		if msg.requestID != m.configMapsReqID {
			return m, nil
		}
		gen := m.setStatus("Failed to load configmaps: "+msg.err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── configmap actions ──
	case ConfigMapActionMsg:
		switch msg.Action {
		case "add":
			m.configMapForm = NewConfigMapFormModel(m.factory, m.currentCtx, m.currentNS, m.styles, nil)
			m.configMapForm = m.configMapForm.SetSize(m.mainWidth(), m.contentHeight())
			m.configMapFormReady = true
			m.navStack.Push(ViewConfigMapForm)
			return m, nil
		case "edit":
			m.configMapForm = NewConfigMapFormModel(m.factory, m.currentCtx, m.currentNS, m.styles, msg.ConfigMap)
			m.configMapForm = m.configMapForm.SetSize(m.mainWidth(), m.contentHeight())
			m.configMapFormReady = true
			m.navStack.Push(ViewConfigMapForm)
			return m, nil
		case "delete":
			snapshot := msg.ConfigMap.DeepCopy()
			m.lastDeletedConfigMap = snapshot
			m.lastDeletedAt = time.Now()
			if m.cfg.ConfirmDeletes {
				cmName := msg.ConfigMap.Name
				pending := m.deleteConfigMapCmd(cmName)
				d := NewConfirmDialog(
					"Delete configmap?",
					"Configmap '"+cmName+"' in namespace '"+m.currentNS+"' will be permanently removed.",
					"delete", true, pending,
				)
				d = d.SetSize(m.mainWidth(), 8)
				m.confirmDialog = &d
				return m, nil
			}
			client, err := m.factory.ForContext(m.currentCtx)
			if err != nil {
				gen := m.setStatus("Delete failed: "+err.Error(), true)
				return m, clearStatusAfter(5*time.Second, gen)
			}
			if err := kube.DeleteConfigMap(context.Background(), client, m.currentNS, msg.ConfigMap.Name); err != nil {
				gen := m.setStatus("Delete failed: "+err.Error(), true)
				return m, clearStatusAfter(5*time.Second, gen)
			}
			m.configMapsReqID++
			return m, tea.Batch(
				loadConfigMapsCmd(m.factory, m.currentCtx, m.currentNS, m.configMapsReqID),
				func() tea.Msg { return ConfigMapSavedMsg{Name: msg.ConfigMap.Name + " (deleted)"} },
			)
		case "batch_delete":
			pending := m.batchDeleteConfigMapsCmd(msg.Names)
			if m.cfg.ConfirmDeletes {
				body := fmt.Sprintf("%d configmap(s) in namespace '%s' will be permanently removed.", len(msg.Names), m.currentNS)
				d := NewConfirmDialog(
					"Delete multiple configmaps?",
					body,
					"delete", true, pending,
				)
				d = d.SetSize(m.mainWidth(), 8)
				m.confirmDialog = &d
				return m, nil
			}
			return m, pending
		}

	case ConfigMapSavedMsg:
		gen := m.setStatus("✓ Saved configmap: "+msg.Name, false)
		if m.navStack.Current() == ViewConfigMapForm {
			m.navStack.Back()
		}
		m.configMapView = m.configMapView.ClearSelection()
		m.configMapsReqID++
		return m, tea.Batch(
			loadConfigMapsCmd(m.factory, m.currentCtx, m.currentNS, m.configMapsReqID),
			clearStatusAfter(4*time.Second, gen),
		)

	case ConfigMapErrMsg:
		gen := m.setStatus("Error: "+msg.Err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── pod data ──
	case podsLoadedMsg:
		if msg.requestID != m.podsReqID {
			return m, nil
		}
		m.podView = m.podView.SetPods(msg.pods)
		if name := m.pendingSelectPod; name != "" {
			if m.podView.SelectByName(name) {
				m.pendingSelectPod = ""
			}
		}
		return m, nil

	case podsErrMsg:
		if msg.requestID != m.podsReqID {
			return m, nil
		}
		gen := m.setStatus("Failed to load pods: "+msg.err.Error(), true)
		return m, clearStatusAfter(5*time.Second, gen)

	// ── pod actions (view detail, logs, delete) ──
	case PodActionMsg:
		switch msg.Action {
		case "view":
			m.podDetailView = NewPodDetailModel(m.factory, m.currentCtx, m.currentNS, msg.Pod, m.styles)
			m.podDetailView = m.podDetailView.SetSize(m.mainWidth(), m.contentHeight())
			m.navStack.Push(ViewPodDetail)
			return m, m.podDetailView.Init()
		case "logs":
			container := FirstContainer(msg.Pod)
			m.logStreamView = NewLogStreamModel(m.factory, m.currentCtx, m.currentNS, msg.Pod.Name, container, m.styles)
			m.logStreamView = m.logStreamView.SetSize(m.mainWidth(), m.contentHeight())
			m.navStack.Push(ViewLogStream)
			return m, m.logStreamView.Start(1)
		case "delete":
			if m.cfg.ConfirmDeletes {
				podName := msg.Pod.Name
				pending := m.deletePodCmd(podName)
				d := NewConfirmDialog(
					"Delete pod?",
					"Pod '"+podName+"' in namespace '"+m.currentNS+"' will be permanently removed.",
					"delete", true, pending,
				)
				d = d.SetSize(m.mainWidth(), 8)
				m.confirmDialog = &d
				return m, nil
			}
			client, err := m.factory.ForContext(m.currentCtx)
			if err != nil {
				gen := m.setStatus("Delete failed: "+err.Error(), true)
				return m, clearStatusAfter(5*time.Second, gen)
			}
			if err := kube.DeletePod(context.Background(), client, m.currentNS, msg.Pod.Name); err != nil {
				gen := m.setStatus("Delete failed: "+err.Error(), true)
				return m, clearStatusAfter(5*time.Second, gen)
			}
			m.podsReqID++
			gen := m.setStatus("✓ Deleted pod: "+msg.Pod.Name, false)
			return m, tea.Batch(
				loadPodsCmd(m.factory, m.currentCtx, m.currentNS, m.podsReqID),
				clearStatusAfter(4*time.Second, gen),
			)
		case "batch_delete":
			pending := m.batchDeletePodsCmd(msg.Names)
			if m.cfg.ConfirmDeletes {
				body := fmt.Sprintf("%d pod(s) in namespace '%s' will be permanently removed.", len(msg.Names), m.currentNS)
				d := NewConfirmDialog(
					"Delete multiple pods?",
					body,
					"delete", true, pending,
				)
				d = d.SetSize(m.mainWidth(), 8)
				m.confirmDialog = &d
				return m, nil
			}
			return m, pending
		}

	case podDeletedMsg:
		m.podView = m.podView.ClearSelection()
		m.podsReqID++
		gen := m.setStatus("✓ Deleted pod: "+msg.name, false)
		return m, tea.Batch(
			loadPodsCmd(m.factory, m.currentCtx, m.currentNS, m.podsReqID),
			clearStatusAfter(4*time.Second, gen),
		)

	// ── namespace selected → persist ──
	case NamespaceSelectedMsg:
		if err := kube.SetContextNamespace(m.kubeconfigPath, m.currentCtx, msg.Namespace); err != nil {
			gen := m.setStatus("Namespace switch failed: "+err.Error(), true)
			return m, clearStatusAfter(5*time.Second, gen)
		}
		m.currentNS = msg.Namespace
		gen := m.setStatus("✓ Namespace set to: "+msg.Namespace, false)
		m.navStack.Back()
		m.sidebar = m.sidebar.SetCurrent(ViewContextList)
		m.sidebar = m.sidebar.SetCurrentNS(msg.Namespace)
		m.namespaceView = m.namespaceView.SetNamespaces(nil, msg.Namespace)
		m.ctxReqID++
		return m, tea.Batch(
			loadContextsCmd(m.kubeconfigPath, m.ctxReqID),
			clearStatusAfter(4*time.Second, gen),
			m.persistConfig(),
		)

	// ── back navigation ──
	case NavigateBackMsg:
		// If the log stream was active, cancel it now so the streaming
		// goroutine and the underlying kube log connection are released.
		if m.navStack.Current() == ViewLogStream {
			m.logStreamView = m.logStreamView.Stop()
		}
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
		switch msg.View {
		case ViewSecretList:
			m.secretsReqID++
			cmd = loadSecretsCmd(m.factory, m.currentCtx, m.currentNS, m.secretsReqID)
		case ViewConfigMapList:
			m.configMapsReqID++
			cmd = loadConfigMapsCmd(m.factory, m.currentCtx, m.currentNS, m.configMapsReqID)
		case ViewNamespaceList:
			m.nsReqID++
			cmd = loadNamespacesCmd(m.factory, m.currentCtx, m.nsReqID)
		case ViewPodList:
			m.podsReqID++
			cmd = loadPodsCmd(m.factory, m.currentCtx, m.currentNS, m.podsReqID)
		case ViewRBAC:
			m.rbacView = m.rbacView.SetFactory(m.factory, m.currentCtx, m.currentNS)
			m.rbacReqID++
			cmd = m.rbacView.Load(m.rbacReqID)
		case ViewHeatmap:
			m.heatmapView = m.heatmapView.SetFactory(m.factory, m.currentCtx, m.currentNS)
			m.heatmapReqID++
			cmd = m.heatmapView.Load(m.heatmapReqID)
		case ViewDebugPod:
			m.debugPodView = m.debugPodView.SetFactory(m.factory, m.currentCtx, m.currentNS)
			cmd = m.debugPodView.Load(0)
		case ViewPortForward:
			m.portForwardView = m.portForwardView.SetFactory(m.factory, m.currentCtx, m.currentNS)
			cmd = m.portForwardView.Load()
		case ViewMultiWatch:
			m.multiWatchView = m.multiWatchView.SetFactory(m.factory, m.currentCtx, m.currentNS)
			m.multiWatchReqID++
			cmd = m.multiWatchView.Load()
		}

		return m, cmd

	// ── status clear ──
	case statusClearMsg:
		// Drop the clear if a newer status message has overwritten
		// this slot in the meantime.
		if msg.generation != m.statusGen {
			return m, nil
		}
		m.statusText = ""
		m.statusIsErr = false
		return m, nil

	case configSavedMsg:
		if msg.err != nil {
			gen := m.setStatus("⚠ Could not save config: "+msg.err.Error(), true)
			return m, clearStatusAfter(5*time.Second, gen)
		}
		return m, nil

	// ── palette ───────────────────────────────────────────────────────
	case PaletteSelectedMsg:
		m.palette = nil
		target := msg.Entry.ViewForKind()
		// Switch to the target view. If we're already there, just
		// highlight the chosen row; otherwise push and reload.
		alreadyThere := false
		for i := len(m.navStack.stack) - 1; i >= 0; i-- {
			if m.navStack.stack[i] == target {
				alreadyThere = true
				break
			}
		}
		var cmd tea.Cmd
		if !alreadyThere {
			m.navStack.Push(target)
		}
		m.sidebar = m.sidebar.SetCurrent(target)
		switch target {
		case ViewSecretList:
			m.secretsReqID++
			cmd = loadSecretsCmd(m.factory, m.currentCtx, m.currentNS, m.secretsReqID)
			m.pendingSelectSecret = msg.Entry.Name
		case ViewConfigMapList:
			m.configMapsReqID++
			cmd = loadConfigMapsCmd(m.factory, m.currentCtx, m.currentNS, m.configMapsReqID)
			m.pendingSelectConfigMap = msg.Entry.Name
		case ViewPodList:
			m.podsReqID++
			cmd = loadPodsCmd(m.factory, m.currentCtx, m.currentNS, m.podsReqID)
			m.pendingSelectPod = msg.Entry.Name
		default:
			m.palette = nil
		}
		return m, cmd

	case PaletteDismissedMsg:
		m.palette = nil
		return m, nil

	// ── mouse ──
	case tea.MouseMsg:
		if m.state != stateMain {
			return m, nil
		}
		// Left-click → switch sidebar items if the click landed inside
		// the sidebar's nav rows. Other clicks and wheel events fall
		// through to the active view's Update so the bubble list (or
		// other widget) can handle them — including row selection and
		// scrolling.
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if m.width >= narrowTerminalMinWidth && msg.X < sidebarWidth {
				if idx := m.sidebar.RowAt(msg.Y - 2); idx >= 0 { // -2 for top bar
					e := flatNavEntries()[idx]
					if e.available {
						return m, func() tea.Msg { return SidebarSelectedMsg{View: e.view} }
					}
				}
				return m, nil
			}
		}
		// Fall through: dispatch the mouse event to the active view so
		// wheel / non-sidebar clicks reach the underlying component.
		return m.updateActiveView(msg)
	}

	// ── delegate to active sub-model ──
	if m.state == stateMain {
		// If a confirm dialog is open, route messages there first.
		if m.confirmDialog != nil {
			if km, ok := msg.(tea.KeyMsg); ok {
				var cmd tea.Cmd
				*m.confirmDialog, cmd, _ = m.confirmDialog.Update(km)
				return m, cmd
			}
		}
		// Global undo: recreate the most recently deleted secret or
		// configmap. Only valid within 30s of the delete — outside
		// that window the user has probably moved on and we'd just be
		// creating a stale entry.
		if km, ok := msg.(tea.KeyMsg); ok && key.Matches(km, DefaultKeyMap.Undo) {
			if cmd, ok := m.undoDelete(); ok {
				return m, cmd
			}
		}
		// Wheel events anywhere in the body scroll the active list.
		// The sidebar, top bar and status bar don't react to wheel.
		if mm, ok := msg.(tea.MouseMsg); ok && isWheelMouseMsg(mm) {
			return m.updateActiveView(msg)
		}
		return m.updateActiveView(msg)
	}

	return m, nil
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

	header := m.renderViewHeader()
	activeView := m.renderActiveView()

	// On very narrow terminals the sidebar eats the whole screen; hide
	// it so the main view is still readable. mainWidth() already returns
	// the full width in that case.
	var sidebar string
	if m.width >= narrowTerminalMinWidth {
		sidebar = m.sidebar.View()
	}

	mainArea := lipgloss.NewStyle().
		Width(m.mainWidth()).
		Height(m.bodyHeight()).
		Render(header + "\n" + activeView)

	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, mainArea)

	statusBar := RenderStatusBar(m.width, m.statusText, m.statusIsErr, m.statusHints(), m.theme)

	out := lipgloss.JoinVertical(lipgloss.Left, topBar, body, statusBar)

	// Overlay the confirm dialog if open. The dialog is composited on top of
	// the existing frame so the top bar, sidebar, and main pane stay
	// visible behind a centered modal — instead of being replaced by a
	// whitespace-padded block (which is what lipgloss.Place would do).
	if m.confirmDialog != nil {
		dialog := m.confirmDialog.View()
		dlW := lipgloss.Width(dialog)
		dlH := lipgloss.Height(dialog)
		x := max((m.width-dlW)/2, 0)
		y := max((m.height-dlH)/2, 0)
		out = overlayAt(out, dialog, x, y, m.width)
	}

	// Overlay the global search palette if open. We render it last so
	// it sits on top of every other view, including the confirm dialog.
	if m.palette != nil {
		palette := m.palette.View()
		pW := lipgloss.Width(palette)
		x := max((m.width-pW)/2, 0)
		y := 2 // small offset from the top edge
		out = overlayAt(out, palette, x, y, m.width)
	}
	return out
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
		ViewConfigMapForm: "ConfigMap Form",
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
	pad := max(w-titleW-hintW, 1)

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
	case ViewPodList:
		return m.podView.View()
	case ViewPodDetail:
		return m.podDetailView.View()
	case ViewLogStream:
		return m.logStreamView.View()
	case ViewSecretList:
		return m.secretView.View()
	case ViewSecretForm:
		if !m.secretFormReady {
			return lipgloss.NewStyle().Foreground(m.theme.Subtle).Padding(2, 2).
				Render("Open Secrets view first to initialize this form.")
		}
		return m.secretForm.View()
	case ViewConfigMapList:
		return m.configMapView.View()
	case ViewConfigMapForm:
		if !m.configMapFormReady {
			return lipgloss.NewStyle().Foreground(m.theme.Subtle).Padding(2, 2).
				Render("Open ConfigMaps view first to initialize this form.")
		}
		return m.configMapForm.View()
	case ViewYAML:
		if !m.yamlReady {
			return lipgloss.NewStyle().Foreground(m.theme.Subtle).Padding(2, 2).
				Render("Loading YAML…")
		}
		return m.yamlView.View()
	case ViewRBAC:
		return m.rbacView.View()
	case ViewHeatmap:
		return m.heatmapView.View()
	case ViewDebugPod:
		return m.debugPodView.View()
	case ViewPortForward:
		return m.portForwardView.View()
	case ViewMultiWatch:
		return m.multiWatchView.View()
	default:
		return lipgloss.NewStyle().
			Foreground(m.theme.Subtle).
			Padding(2, 2).
			Render("Coming soon in a future phase…")
	}
}

// updateActiveView routes key events to either the sidebar or the current
// content view — never both simultaneously.
func (m AppModel) updateActiveView(msg tea.Msg) (tea.Model, tea.Cmd) {
	// While the palette overlay is open every keystroke goes to it.
	if m.palette != nil {
		var cmd tea.Cmd
		*m.palette, cmd = m.palette.Update(msg)
		return m, cmd
	}
	// Tab toggles sidebar focus.
	if kmsg, ok := msg.(tea.KeyMsg); ok && key.Matches(kmsg, DefaultKeyMap.Tab) {
		m.sidebarFocused = !m.sidebarFocused
		m.sidebar = m.sidebar.SetFocused(m.sidebarFocused)
		return m, nil
	}
	// Ctrl+K opens the global palette overlay regardless of which view
	// currently owns focus. The palette takes over input until it's
	// dismissed or selects an entry.
	if kmsg, ok := msg.(tea.KeyMsg); ok && key.Matches(kmsg, DefaultKeyMap.Palette) {
		return m, m.openPalette()
	}
	// Alt+← emits a NavigateBackMsg so all the side-effects (sidebar
	// highlight, list reload) run from a single place. This is the
	// nav-history shorthand for "Esc" — it lets the user step back
	// through where they've been without first understanding the
	// distinction.
	if kmsg, ok := msg.(tea.KeyMsg); ok && key.Matches(kmsg, DefaultKeyMap.PrevView) {
		if m.navStack.CanBack() {
			return m, func() tea.Msg { return NavigateBackMsg{} }
		}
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
	case ViewPodList:
		m.podView, cmd = m.podView.Update(msg)
	case ViewPodDetail:
		m.podDetailView, cmd = m.podDetailView.Update(msg)
	case ViewLogStream:
		m.logStreamView, cmd = m.logStreamView.Update(msg)
	case ViewSecretList:
		m.secretView, cmd = m.secretView.Update(msg)
	case ViewSecretForm:
		m.secretForm, cmd = m.secretForm.Update(msg)
	case ViewConfigMapList:
		m.configMapView, cmd = m.configMapView.Update(msg)
	case ViewConfigMapForm:
		m.configMapForm, cmd = m.configMapForm.Update(msg)
	case ViewYAML:
		if m.yamlReady {
			m.yamlView, cmd = m.yamlView.Update(msg)
		}
	case ViewRBAC:
		m.rbacView, cmd = m.rbacView.Update(msg)
	case ViewHeatmap:
		m.heatmapView, cmd = m.heatmapView.Update(msg)
	case ViewDebugPod:
		m.debugPodView, cmd = m.debugPodView.Update(msg)
	case ViewPortForward:
		m.portForwardView, cmd = m.portForwardView.Update(msg)
	case ViewMultiWatch:
		m.multiWatchView, cmd = m.multiWatchView.Update(msg)
	}
	return m, cmd
}

// openPalette launches the global search overlay. The palette is built
// lazily against the in-memory caches from the three list views so it
// doesn't trigger any extra K8s round-trips. The first non-blank
// keystroke after this point is routed by updateActiveView's palette
// branch instead of into the underlying view.
func (m AppModel) openPalette() tea.Cmd {
	p := NewPaletteModel(m.styles, m.secretView.Items(), m.configMapView.Items(), m.podView.Items())
	p = p.SetSize(m.mainWidth(), m.bodyHeight())
	m.palette = &p
	return nil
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

const (
	sidebarWidth = 24
	// minMainContentWidth is the minimum usable width for the main view
	// (after the sidebar and its 1-col border are subtracted). Below
	// this we hide the sidebar entirely.
	minMainContentWidth = 15
	// narrowTerminalMinWidth is the threshold below which the sidebar is
	// hidden. Derived from sidebarWidth + border + minMainContentWidth
	// so the three stay in sync.
	narrowTerminalMinWidth = sidebarWidth + 1 + minMainContentWidth
)

// deleteSecretCmd returns a tea.Cmd that performs a delete + reload. The
// AppModel captures its current context/namespace values at call time so
// the closure is safe even if the user changes context while the
// confirmation is open.
func (m AppModel) deleteSecretCmd(name string) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return SecretErrMsg{Err: err}
		}
		if err := kube.DeleteSecret(context.Background(), client, nsName, name); err != nil {
			return SecretErrMsg{Err: err}
		}
		return SecretSavedMsg{Name: name + " (deleted)"}
	}
}

// batchDeleteSecretsCmd deletes N secrets sequentially. Returns a single
// SecretErrMsg on the first failure (the remaining names are skipped) or
// a SecretSavedMsg saying "N deleted" on full success. The list model
// reloads itself on either response.
func (m AppModel) batchDeleteSecretsCmd(names []string) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return SecretErrMsg{Err: err}
		}
		var firstErr error
		for _, n := range names {
			if err := kube.DeleteSecret(context.Background(), client, nsName, n); err != nil {
				firstErr = fmt.Errorf("delete %s: %w", n, err)
				break
			}
		}
		if firstErr != nil {
			return SecretErrMsg{Err: firstErr}
		}
		return SecretSavedMsg{Name: fmt.Sprintf("%d secrets (deleted)", len(names))}
	}
}

func (m AppModel) deleteConfigMapCmd(name string) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return ConfigMapErrMsg{Err: err}
		}
		if err := kube.DeleteConfigMap(context.Background(), client, nsName, name); err != nil {
			return ConfigMapErrMsg{Err: err}
		}
		return ConfigMapSavedMsg{Name: name + " (deleted)"}
	}
}

// batchDeleteConfigMapsCmd deletes N configmaps sequentially. See
// batchDeleteSecretsCmd for the failure semantics.
func (m AppModel) batchDeleteConfigMapsCmd(names []string) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return ConfigMapErrMsg{Err: err}
		}
		var firstErr error
		for _, n := range names {
			if err := kube.DeleteConfigMap(context.Background(), client, nsName, n); err != nil {
				firstErr = fmt.Errorf("delete %s: %w", n, err)
				break
			}
		}
		if firstErr != nil {
			return ConfigMapErrMsg{Err: firstErr}
		}
		return ConfigMapSavedMsg{Name: fmt.Sprintf("%d configmaps (deleted)", len(names))}
	}
}

func (m AppModel) deletePodCmd(name string) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return podsErrMsg{err: err}
		}
		if err := kube.DeletePod(context.Background(), client, nsName, name); err != nil {
			return podsErrMsg{err: err}
		}
		// We don't fire a reload here — the caller follows up with one if
		// they want to. Returning a sentinel lets the AppModel know the
		// action completed.
		return podDeletedMsg{name: name}
	}
}

// batchDeletePodsCmd deletes N pods sequentially. Pods are stateless so
// the delete just needs to succeed — we don't capture them for undo.
func (m AppModel) batchDeletePodsCmd(names []string) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	return func() tea.Msg {
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return podsErrMsg{err: err}
		}
		var firstErr error
		for _, n := range names {
			if err := kube.DeletePod(context.Background(), client, nsName, n); err != nil {
				firstErr = fmt.Errorf("delete %s: %w", n, err)
				break
			}
		}
		if firstErr != nil {
			return podsErrMsg{err: firstErr}
		}
		return podDeletedMsg{name: fmt.Sprintf("%d pods (deleted)", len(names))}
	}
}

// podDeletedMsg signals a pod delete completed; the AppModel reloads the
// list and sets a status.
type podDeletedMsg struct{ name string }

// isWheelMouseMsg reports whether the MouseMsg represents a wheel
// event. The bubbles MouseMsg type only re-exposes String(), so we test
// the underlying button type directly via MouseEvent to avoid an
// unwanted type conversion chain at every event.
func isWheelMouseMsg(m tea.MouseMsg) bool {
	b := m.Button
	return b == tea.MouseButtonWheelUp ||
		b == tea.MouseButtonWheelDown ||
		b == tea.MouseButtonWheelLeft ||
		b == tea.MouseButtonWheelRight
}

// undoTTl is how long a deleted resource remains undoable. After this
// window the captured pointer is considered stale and the user must
// recreate the resource manually.
const undoTTl = 30 * time.Second

// undoDelete rebuilds the most-recently deleted secret or configmap and
// fires the load command so the list refreshes. Returns false if there
// is nothing to undo or the TTL has expired.
func (m AppModel) undoDelete() (tea.Cmd, bool) {
	if time.Since(m.lastDeletedAt) > undoTTl {
		// Don't surface a status here — the keystroke is captured at
		// top-level so flashing a message for an expired undo would be
		// noisy.
		m.lastDeletedSecret = nil
		m.lastDeletedConfigMap = nil
		return nil, false
	}
	factory, ctxName, nsName := m.factory, m.currentCtx, m.currentNS
	if m.lastDeletedSecret != nil {
		sec := m.lastDeletedSecret.DeepCopy()
		m.lastDeletedSecret = nil
		m.lastDeletedConfigMap = nil
		return func() tea.Msg {
			client, err := factory.ForContext(ctxName)
			if err != nil {
				return SecretErrMsg{Err: err}
			}
			if err := kube.CreateSecret(context.Background(), client, nsName, sec); err != nil {
				return SecretErrMsg{Err: err}
			}
			return SecretSavedMsg{Name: sec.Name + " (restored)"}
		}, true
	}
	if m.lastDeletedConfigMap != nil {
		cm := m.lastDeletedConfigMap.DeepCopy()
		m.lastDeletedSecret = nil
		m.lastDeletedConfigMap = nil
		return func() tea.Msg {
			client, err := factory.ForContext(ctxName)
			if err != nil {
				return ConfigMapErrMsg{Err: err}
			}
			if err := kube.CreateConfigMap(context.Background(), client, nsName, cm); err != nil {
				return ConfigMapErrMsg{Err: err}
			}
			return ConfigMapSavedMsg{Name: cm.Name + " (restored)"}
		}, true
	}
	return nil, false
}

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
	// When the sidebar is hidden, the main content owns the full terminal
	// width. Keeping this logic here means resize handlers, forms, list
	// delegates and renderViewHeader all receive the same width.
	if m.width < narrowTerminalMinWidth {
		return max(m.width, 10)
	}
	return max(m.width-sidebarWidth-1, 10) // sidebar right border eats 1 col
}

// ── tea.Cmd factories ─────────────────────────────────────────────────────

func loadContextsCmd(kubeconfigPath string, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		contexts, err := kube.ListContexts(kubeconfigPath)
		if err != nil {
			return contextListErrMsg{err: err, requestID: requestID}
		}
		return contextListLoadedMsg{contexts: contexts, requestID: requestID}
	}
}

func loadNamespacesCmd(factory *kube.ClientFactory, contextName string, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return namespacesErrMsg{err: err, requestID: requestID}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		nsList, err := kube.ListNamespaces(ctx, client)
		if err != nil {
			return namespacesErrMsg{err: err, requestID: requestID}
		}
		return namespacesLoadedMsg{namespaces: nsList, requestID: requestID}
	}
}

func loadSecretsCmd(factory *kube.ClientFactory, contextName, namespace string, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return secretsErrMsg{err: err, requestID: requestID}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		secrets, err := kube.ListSecrets(ctx, client, namespace)
		if err != nil {
			return secretsErrMsg{err: err, requestID: requestID}
		}
		return secretsLoadedMsg{secrets: secrets, requestID: requestID}
	}
}

func loadConfigMapsCmd(factory *kube.ClientFactory, contextName, namespace string, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return configMapsErrMsg{err: err, requestID: requestID}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		configMaps, err := kube.ListConfigMaps(ctx, client, namespace)
		if err != nil {
			return configMapsErrMsg{err: err, requestID: requestID}
		}
		return configMapsLoadedMsg{configMaps: configMaps, requestID: requestID}
	}
}

func loadPodsCmd(factory *kube.ClientFactory, contextName, namespace string, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return podsErrMsg{err: err, requestID: requestID}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		pods, err := kube.ListPods(ctx, client, namespace)
		if err != nil {
			return podsErrMsg{err: err, requestID: requestID}
		}
		return podsLoadedMsg{pods: pods, requestID: requestID}
	}
}

func healthCheckCmd(factory *kube.ClientFactory, contextName string) tea.Cmd {
	return func() tea.Msg {
		client, err := factory.ForContext(contextName)
		if err != nil {
			return healthCheckDoneMsg{report: kube.HealthReport{Warnings: []string{err.Error()}}}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return healthCheckDoneMsg{report: kube.CheckHealth(ctx, client)}
	}
}

func clearStatusAfter(d time.Duration, gen uint64) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return statusClearMsg{generation: gen}
	})
}

// setStatus updates the status bar text and bumps statusGen so any
// outstanding clear command (scheduled for an older generation) becomes a
// no-op. Returns the new generation so callers can pass it to
// clearStatusAfter.
//
// Note: this mutates the model in-place and returns the new gen because
// Bubble Tea's value semantics mean callers hold the model by value and
// need both pieces of information back.
func (m *AppModel) setStatus(text string, isErr bool) uint64 {
	m.statusText = text
	m.statusIsErr = isErr
	m.statusGen++
	return m.statusGen
}

// persistConfig writes the current context/namespace to disk. Errors are
// silently logged as a status message — we don't want config write
// failures to block a switch.
func (m *AppModel) persistConfig() tea.Cmd {
	if m.cfgStore == nil {
		return nil
	}
	store := m.cfgStore
	cfg := m.cfg
	cfg.LastContext = m.currentCtx
	cfg.LastNamespace = m.currentNS
	return func() tea.Msg {
		if err := store.Save(cfg); err != nil {
			// Use a status message so the user sees it but doesn't crash.
			return configSavedMsg{err: err}
		}
		return configSavedMsg{}
	}
}

type configSavedMsg struct{ err error }

// ShowYAMLMsg is sent by list views to push the YAML viewer onto the
// stack. The host opens the YAML view with the named resource.
type ShowYAMLMsg struct {
	Kind string
	Name string
}

type healthCheckDoneMsg struct {
	report kube.HealthReport
}
