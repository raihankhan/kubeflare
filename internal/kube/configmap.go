package kube

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// ListConfigMaps retrieves a list of ConfigMaps in a specific namespace.
func ListConfigMaps(ctx context.Context, client kubernetes.Interface, namespace string) ([]corev1.ConfigMap, error) {
	if client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}

	cmList, err := client.CoreV1().ConfigMaps(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing configmaps: %w", err)
	}

	return cmList.Items, nil
}

// CreateConfigMap creates a new configmap in the target namespace.
func CreateConfigMap(ctx context.Context, client kubernetes.Interface, namespace string, configMap *corev1.ConfigMap) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	_, err := client.CoreV1().ConfigMaps(namespace).Create(ctx, configMap, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("creating configmap: %w", err)
	}
	return nil
}

// UpdateConfigMap updates an existing configmap in the target namespace.
func UpdateConfigMap(ctx context.Context, client kubernetes.Interface, namespace string, configMap *corev1.ConfigMap) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	_, err := client.CoreV1().ConfigMaps(namespace).Update(ctx, configMap, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("updating configmap: %w", err)
	}
	return nil
}

// DeleteConfigMap removes a configmap from the target namespace.
func DeleteConfigMap(ctx context.Context, client kubernetes.Interface, namespace, name string) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	err := client.CoreV1().ConfigMaps(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("deleting configmap: %w", err)
	}
	return nil
}
