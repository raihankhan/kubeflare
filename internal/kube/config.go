package kube

import (
	"fmt"
	"sort"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

// KubeContext holds display information about a kubeconfig context.
type KubeContext struct {
	Name      string
	Cluster   string
	Namespace string
	AuthInfo  string
	IsActive  bool
	Server    string
}

// ListContexts reads all contexts from the kubeconfig file.
// The active context appears first; the rest are sorted alphabetically.
func ListContexts(kubeconfigPath string) ([]KubeContext, error) {
	config, err := clientcmd.LoadFromFile(kubeconfigPath)
	if err != nil {
		return nil, fmt.Errorf("loading kubeconfig: %w", err)
	}

	currentCtx := config.CurrentContext
	var contexts []KubeContext

	for name, ctx := range config.Contexts {
		server := ""
		if cluster, ok := config.Clusters[ctx.Cluster]; ok {
			server = cluster.Server
		}
		ns := ctx.Namespace
		if ns == "" {
			ns = "default"
		}
		contexts = append(contexts, KubeContext{
			Name:      name,
			Cluster:   ctx.Cluster,
			Namespace: ns,
			AuthInfo:  ctx.AuthInfo,
			IsActive:  name == currentCtx,
			Server:    server,
		})
	}

	sort.Slice(contexts, func(i, j int) bool {
		if contexts[i].IsActive != contexts[j].IsActive {
			return contexts[i].IsActive
		}
		return contexts[i].Name < contexts[j].Name
	})

	return contexts, nil
}

// CurrentContext returns the active context name from the kubeconfig.
func CurrentContext(kubeconfigPath string) (string, error) {
	config, err := clientcmd.LoadFromFile(kubeconfigPath)
	if err != nil {
		return "", fmt.Errorf("loading kubeconfig: %w", err)
	}
	return config.CurrentContext, nil
}

// SetCurrentContext updates the current-context field in the kubeconfig file.
func SetCurrentContext(kubeconfigPath, contextName string) error {
	config, err := clientcmd.LoadFromFile(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("loading kubeconfig: %w", err)
	}
	if _, ok := config.Contexts[contextName]; !ok {
		return fmt.Errorf("context %q not found in kubeconfig", contextName)
	}
	config.CurrentContext = contextName
	if err := clientcmd.WriteToFile(*config, kubeconfigPath); err != nil {
		return fmt.Errorf("writing kubeconfig: %w", err)
	}
	return nil
}

// SetContextNamespace updates the default namespace for the given context.
func SetContextNamespace(kubeconfigPath, contextName, namespace string) error {
	config, err := clientcmd.LoadFromFile(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("loading kubeconfig: %w", err)
	}
	ctx, ok := config.Contexts[contextName]
	if !ok {
		return fmt.Errorf("context %q not found in kubeconfig", contextName)
	}
	ctx.Namespace = namespace
	config.Contexts[contextName] = ctx
	if err := clientcmd.WriteToFile(*config, kubeconfigPath); err != nil {
		return fmt.Errorf("writing kubeconfig: %w", err)
	}
	return nil
}

// AddNewContext adds a new context, cluster, and user to the kubeconfig.
func AddNewContext(kubeconfigPath, contextName, clusterName, serverURL, userName, token string) error {
	config, err := clientcmd.LoadFromFile(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("loading kubeconfig: %w", err)
	}

	if config.Clusters == nil {
		config.Clusters = make(map[string]*api.Cluster)
	}
	config.Clusters[clusterName] = &api.Cluster{
		Server: serverURL,
	}

	if config.AuthInfos == nil {
		config.AuthInfos = make(map[string]*api.AuthInfo)
	}
	config.AuthInfos[userName] = &api.AuthInfo{
		Token: token,
	}

	if config.Contexts == nil {
		config.Contexts = make(map[string]*api.Context)
	}
	config.Contexts[contextName] = &api.Context{
		Cluster:  clusterName,
		AuthInfo: userName,
	}

	if err := clientcmd.WriteToFile(*config, kubeconfigPath); err != nil {
		return fmt.Errorf("writing kubeconfig: %w", err)
	}
	return nil
}
