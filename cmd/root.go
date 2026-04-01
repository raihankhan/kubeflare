package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/raihankhan/kubeflare/internal/ui"
	"github.com/spf13/cobra"
)

var (
	kubeconfigFlag string
	contextFlag    string
	namespaceFlag  string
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

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(ctxCmd)
	rootCmd.AddCommand(nsCmd)
}

func runTUI() error {
	m := ui.NewAppModel(kubeconfigFlag, contextFlag, namespaceFlag)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
