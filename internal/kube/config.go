package kube

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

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
// All identifiers (contextName, clusterName, userName) and the serverURL
// are validated before being written to disk.
func AddNewContext(kubeconfigPath, contextName, clusterName, serverURL, userName, token string) error {
	if err := validateKubeName(contextName); err != nil {
		return fmt.Errorf("context name: %w", err)
	}
	if err := validateKubeName(clusterName); err != nil {
		return fmt.Errorf("cluster name: %w", err)
	}
	if err := validateKubeName(userName); err != nil {
		return fmt.Errorf("user name: %w", err)
	}
	if err := validateServerURL(serverURL); err != nil {
		return fmt.Errorf("server URL: %w", err)
	}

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

// validateKubeName ensures a kubeconfig identifier is safe to write.
// Names must be non-empty, must not contain whitespace, control chars, or
// the YAML-significant characters `=`, `{`, `}`, `[`, `]`, `,`. The 253
// length cap mirrors the DNS subdomain rule kubernetes uses for many of
// its own identifiers.
func validateKubeName(name string) error {
	if name == "" {
		return fmt.Errorf("must not be empty")
	}
	if len(name) > 253 {
		return fmt.Errorf("must be 253 characters or fewer")
	}
	for _, r := range name {
		switch {
		case r == '=' || r == '{' || r == '}' || r == '[' || r == ']' || r == ',':
			return fmt.Errorf("must not contain %q", r)
		case r <= 0x20 || r == 0x7f:
			return fmt.Errorf("must not contain whitespace or control characters")
		case r == '/' || r == '\\':
			return fmt.Errorf("must not contain path separators")
		}
	}
	return nil
}

// validateServerURL ensures the cluster server URL is a syntactically valid
// http or https URL with a host and an explicit scheme.
func validateServerURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("must not be empty")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("scheme must be http or https (got %q)", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("host must be present")
	}
	// Reject embedded newlines / control chars (defense against header
	// injection via URL parsers that tolerate them).
	if strings.ContainsAny(raw, "\r\n\t") {
		return fmt.Errorf("must not contain control characters")
	}
	return nil
}
