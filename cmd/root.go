package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/raihankhan/kubeflare/internal/config"
	"github.com/raihankhan/kubeflare/internal/logging"
	"github.com/raihankhan/kubeflare/internal/ui"
	"github.com/spf13/cobra"
)

var (
	kubeconfigFlag string
	contextFlag    string
	namespaceFlag  string
	logFormatFlag  string
	logLevelFlag   string
	themeFlag      string
)

var rootCmd = &cobra.Command{
	Use:   "kubeflare",
	Short: "A beautiful TUI for Kubernetes",
	Long:  `KubeFlare is an interactive terminal UI for managing Kubernetes clusters.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runTUI()
	},
}

// Execute is the entry point called by main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	home, _ := os.UserHomeDir()
	defaultKubeconfig := filepath.Join(home, ".kube", "config")
	if env := os.Getenv("KUBECONFIG"); env != "" {
		defaultKubeconfig = env
	}

	rootCmd.PersistentFlags().StringVar(&kubeconfigFlag, "kubeconfig", defaultKubeconfig, "Path to kubeconfig file")
	rootCmd.PersistentFlags().StringVar(&contextFlag, "context", "", "Kubernetes context to use")
	rootCmd.PersistentFlags().StringVar(&namespaceFlag, "namespace", "", "Kubernetes namespace")
	rootCmd.PersistentFlags().StringVar(&logFormatFlag, "log-format", "", "Log format: text|json (default auto)")
	rootCmd.PersistentFlags().StringVar(&logLevelFlag, "log-level", "", "Log level: debug|info|warn|error")
	rootCmd.PersistentFlags().StringVar(&themeFlag, "theme", "", "Color theme: kubeflare|dracula|nord|solarized|light")

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(ctxCmd)
	rootCmd.AddCommand(nsCmd)
}

func runTUI() error {
	logger := logging.Setup(logging.Options{
		Level:  logLevelFlag,
		Format: logFormatFlag,
	})

	// Load saved preferences — last context/namespace win unless the user
	// overrode them on the CLI this invocation.
	cfgStore, err := config.NewStore()
	if err != nil {
		logger.Warn("config store unavailable", slog.String("err", err.Error()))
	}
	var cfg config.Config
	if cfgStore != nil {
		var cfgErr error
		cfg, cfgErr = cfgStore.Load()
		if cfgErr != nil {
			logger.Warn("loading config (using defaults)", slog.String("err", cfgErr.Error()))
		}
	}
	if contextFlag == "" && cfg.LastContext != "" {
		contextFlag = cfg.LastContext
	}
	if namespaceFlag == "" && cfg.LastNamespace != "" {
		namespaceFlag = cfg.LastNamespace
	}
	if logLevelFlag == "" && cfg.VerboseLogs {
		logLevelFlag = "debug"
		// Re-setup with debug now that we know.
		logger = logging.Setup(logging.Options{Level: logLevelFlag, Format: logFormatFlag})
	}
	// `--theme` overrides any persisted choice for this session.
	if themeFlag == "" {
		themeFlag = cfg.Theme
	}
	// Validate the chosen theme; drop unknown values silently.
	themeName := themeFlag
	if _, ok := ui.AvailableThemes[themeName]; !ok {
		themeName = "kubeflare"
	}
	cfg.Theme = themeName

	logger.Info("starting kubeflare",
		slog.String("kubeconfig", kubeconfigFlag),
		slog.String("context", contextFlag),
		slog.String("namespace", namespaceFlag),
		slog.String("theme", themeName),
	)
	m := ui.NewAppModel(kubeconfigFlag, contextFlag, namespaceFlag, cfg, cfgStore)
	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)
	_, err = p.Run()
	return err
}