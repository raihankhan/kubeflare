package cmd

import (
	"fmt"

	"github.com/raihankhan/kubeflare/internal/kube"
	"github.com/spf13/cobra"
)

var ctxCmd = &cobra.Command{
	Use:   "ctx [context-name]",
	Short: "Switch or list Kubernetes contexts",
	Long: `Without arguments, lists all available contexts.
With a context name, switches the active context in your kubeconfig.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return listContexts()
		}
		return switchContext(args[0])
	},
}

func listContexts() error {
	contexts, err := kube.ListContexts(kubeconfigFlag)
	if err != nil {
		return fmt.Errorf("loading contexts: %w", err)
	}
	for _, c := range contexts {
		prefix := "  "
		if c.IsActive {
			prefix = "* "
		}
		fmt.Printf("%s%s  (%s)\n", prefix, c.Name, c.Namespace)
	}
	return nil
}

func switchContext(name string) error {
	if err := kube.SetCurrentContext(kubeconfigFlag, name); err != nil {
		return err
	}
	fmt.Printf("Switched to context %q\n", name)
	return nil
}
