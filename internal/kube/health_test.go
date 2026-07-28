package kube

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestCheckHealthHappyPath(t *testing.T) {
	client := fake.NewSimpleClientset(
		&corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: "n1"},
			Status: corev1.NodeStatus{
				Conditions: []corev1.NodeCondition{
					{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
				},
			},
		},
		&corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: "n2"},
			Status: corev1.NodeStatus{
				Conditions: []corev1.NodeCondition{
					{Type: corev1.NodeReady, Status: corev1.ConditionFalse},
				},
			},
		},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
	)

	hr := CheckHealth(context.Background(), client)
	if !hr.Reachable {
		t.Error("expected Reachable=true")
	}
	if hr.ServerVersion == "" {
		t.Error("expected ServerVersion to be set")
	}
	if hr.NodeCount != 2 {
		t.Errorf("NodeCount = %d, want 2", hr.NodeCount)
	}
	if hr.ReadyNodes != 1 {
		t.Errorf("ReadyNodes = %d, want 1", hr.ReadyNodes)
	}
	if hr.NamespaceCount != 1 {
		t.Errorf("NamespaceCount = %d, want 1", hr.NamespaceCount)
	}
	if len(hr.Warnings) == 0 {
		t.Error("expected warning about NotReady nodes")
	}
}

func TestCheckHealthNilClient(t *testing.T) {
	hr := CheckHealth(context.Background(), nil)
	if hr.Reachable {
		t.Error("expected Reachable=false for nil client")
	}
	if len(hr.Warnings) == 0 {
		t.Error("expected a warning for nil client")
	}
}