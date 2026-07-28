package kube

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestListNamespacesDefaultFirst(t *testing.T) {
	client := fake.NewSimpleClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "zeta"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "alpha"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
	)
	got, err := ListNamespaces(context.Background(), client)
	if err != nil {
		t.Fatalf("ListNamespaces: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[0] != "default" {
		t.Errorf("first = %q, want default", got[0])
	}
	if got[1] != "alpha" || got[2] != "zeta" {
		t.Errorf("rest not sorted: %#v", got)
	}
}

func TestListSecrets(t *testing.T) {
	client := fake.NewSimpleClientset(
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "s1", Namespace: "ns"},
			Data:       map[string][]byte{"k": []byte("v")},
		},
		&corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "s2", Namespace: "ns"},
		},
	)
	got, err := ListSecrets(context.Background(), client, "ns")
	if err != nil {
		t.Fatalf("ListSecrets: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("len = %d, want 2", len(got))
	}
}

func TestSecretCreateUpdateDelete(t *testing.T) {
	client := fake.NewSimpleClientset()
	ctx := context.Background()
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "alpha", Namespace: "ns"},
		Data:       map[string][]byte{"k": []byte("v")},
	}
	if err := CreateSecret(ctx, client, "ns", secret); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := UpdateSecret(ctx, client, "ns", secret); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := DeleteSecret(ctx, client, "ns", "alpha"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got, err := ListSecrets(ctx, client, "ns")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("len after delete = %d, want 0", len(got))
	}
}

func TestConfigMapCRUD(t *testing.T) {
	client := fake.NewSimpleClientset()
	ctx := context.Background()
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: "config", Namespace: "ns"},
		Data:       map[string]string{"k": "v"},
	}
	if err := CreateConfigMap(ctx, client, "ns", cm); err != nil {
		t.Fatalf("Create: %v", err)
	}
	cm.Data["k2"] = "v2"
	if err := UpdateConfigMap(ctx, client, "ns", cm); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err := ListConfigMaps(ctx, client, "ns")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Data["k2"] != "v2" {
		t.Errorf("after update: %#v", got)
	}
	if err := DeleteConfigMap(ctx, client, "ns", "config"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := DeleteConfigMap(ctx, client, "ns", "missing"); err == nil {
		t.Error("expected error deleting missing configmap")
	}
}

func TestNilClientGuards(t *testing.T) {
	if _, err := ListSecrets(context.Background(), nil, "ns"); err == nil {
		t.Error("expected error for nil client in ListSecrets")
	}
	if err := CreateSecret(context.Background(), nil, "ns", &corev1.Secret{}); err == nil {
		t.Error("expected error for nil client in CreateSecret")
	}
	if err := CreateConfigMap(context.Background(), nil, "ns", &corev1.ConfigMap{}); err == nil {
		t.Error("expected error for nil client in CreateConfigMap")
	}
	if err := DeleteConfigMap(context.Background(), nil, "ns", "x"); err == nil {
		t.Error("expected error for nil client in DeleteConfigMap")
	}
}