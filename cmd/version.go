package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/raihankhan/kubeflare/pkg/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("KubeFlare v%s\n", version.Version)
	},
}
