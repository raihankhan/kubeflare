package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/raihankhan/kubeflare/internal/kube"
	"github.com/spf13/cobra"
)

var nsCmd = &cobra.Command{
	Use:   "ns [namespace]",
	Short: "Switch or list namespaces in the current context",
	Long: `Without arguments, lists all namespaces in the current context.
With a namespace name, sets it as the default namespace for the current context.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		factory := kube.NewClientFactory(kubeconfigFlag)

		currentCtx := contextFlag
		if currentCtx == "" {
			var err error
			currentCtx, err = kube.CurrentContext(kubeconfigFlag)
			if err != nil {
				return fmt.Errorf("getting current context: %w", err)
			}
		}

		if len(args) == 0 {
			return listNamespaces(factory, currentCtx)
		}
		return switchNamespace(currentCtx, args[0])
	},
}

func listNamespaces(factory *kube.ClientFactory, contextName string) error {
	client, err := factory.ForContext(contextName)
	if err != nil {
		return fmt.Errorf("building client: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	namespaces, err := kube.ListNamespaces(ctx, client)
	if err != nil {
		return fmt.Errorf("listing namespaces: %w", err)
	}
	for _, ns := range namespaces {
		fmt.Println(ns)
	}
	return nil
}

func switchNamespace(contextName, namespace string) error {
	if err := kube.SetContextNamespace(kubeconfigFlag, contextName, namespace); err != nil {
		return err
	}
	fmt.Printf("Namespace set to %q in context %q\n", namespace, contextName)
	return nil
}
