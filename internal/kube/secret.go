package kube

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// ListSecrets retrieves a list of Secrets in a specific namespace.
func ListSecrets(ctx context.Context, client *kubernetes.Clientset, namespace string) ([]corev1.Secret, error) {
	if client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}

	secretList, err := client.CoreV1().Secrets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing secrets: %w", err)
	}

	return secretList.Items, nil
}

// CreateSecret creates a new secret in the target namespace.
func CreateSecret(ctx context.Context, client *kubernetes.Clientset, namespace string, secret *corev1.Secret) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	_, err := client.CoreV1().Secrets(namespace).Create(ctx, secret, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("creating secret: %w", err)
	}
	return nil
}

// UpdateSecret updates an existing secret in the target namespace.
func UpdateSecret(ctx context.Context, client *kubernetes.Clientset, namespace string, secret *corev1.Secret) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	_, err := client.CoreV1().Secrets(namespace).Update(ctx, secret, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("updating secret: %w", err)
	}
	return nil
}

// DeleteSecret removes a secret from the target namespace.
func DeleteSecret(ctx context.Context, client *kubernetes.Clientset, namespace, name string) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}

	err := client.CoreV1().Secrets(namespace).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		return fmt.Errorf("deleting secret: %w", err)
	}
	return nil
}
