package kube

import (
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// ClientFactory builds Kubernetes clients for any context in the kubeconfig.
type ClientFactory struct {
	configPath string
}

// NewClientFactory creates a ClientFactory backed by the given kubeconfig path.
func NewClientFactory(kubeconfigPath string) *ClientFactory {
	return &ClientFactory{configPath: kubeconfigPath}
}

// ForContext returns a clientset scoped to the named context.
func (f *ClientFactory) ForContext(contextName string) (*kubernetes.Clientset, error) {
	cfg, err := f.RESTConfigForContext(contextName)
	if err != nil {
		return nil, err
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("building clientset for context %q: %w", contextName, err)
	}
	return cs, nil
}

// ForCurrentContext uses the active current-context from the kubeconfig.
func (f *ClientFactory) ForCurrentContext() (*kubernetes.Clientset, error) {
	cfg, err := clientcmd.BuildConfigFromFlags("", f.configPath)
	if err != nil {
		return nil, fmt.Errorf("building rest config: %w", err)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("building clientset: %w", err)
	}
	return cs, nil
}

// RESTConfigForContext returns a *rest.Config for the named context.
func (f *ClientFactory) RESTConfigForContext(contextName string) (*rest.Config, error) {
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	loadingRules.ExplicitPath = f.configPath

	overrides := &clientcmd.ConfigOverrides{CurrentContext: contextName}
	clientConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, overrides)

	cfg, err := clientConfig.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("building rest config for context %q: %w", contextName, err)
	}
	return cfg, nil
}

// Ping does a cheap server version call to verify connectivity.
func Ping(client *kubernetes.Clientset) error {
	_, err := client.Discovery().ServerVersion()
	return err
}
