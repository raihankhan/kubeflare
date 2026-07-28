package ui

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestPaletteModel_FilterByName(t *testing.T) {
	secrets := []corev1.Secret{
		{ObjectMeta: metav1.ObjectMeta{Name: "payments-api"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "orders-api"}},
	}
	cms := []corev1.ConfigMap{
		{ObjectMeta: metav1.ObjectMeta{Name: "payments-config"}},
	}
	pods := []corev1.Pod{
		{ObjectMeta: metav1.ObjectMeta{Name: "payment-api-7f8"}},
	}

	styles := NewStyles(KubeflareTheme)
	m := NewPaletteModel(styles, secrets, cms, pods)
	// Empty query should keep everything.
	if got := len(m.filtered); got != 4 {
		t.Fatalf("empty query: filtered = %d entries, want 4", got)
	}

	m.query = "PAY"
	m.recompute()
	if got := len(m.filtered); got != 3 {
		t.Fatalf("query PAY: filtered = %d entries, want 3 (case-insensitive match)", got)
	}

	m.query = "nope"
	m.recompute()
	if got := len(m.filtered); got != 0 {
		t.Fatalf("query nope: filtered = %d entries, want 0", got)
	}
}

func TestPruneSelection(t *testing.T) {
	selected := map[string]bool{
		"alive":   true,
		"deleted": true,
	}
	items := []struct {
		Name string
	}{
		{Name: "alive"},
		{Name: "newcomer"},
	}
	pruneSelection(selected, items, func(s struct{ Name string }) string { return s.Name })
	if selected["deleted"] {
		t.Errorf("deleted key should be pruned")
	}
	if !selected["alive"] {
		t.Errorf("alive key should remain")
	}
	if selected["newcomer"] {
		t.Errorf("newcomer should not appear unless pre-selected")
	}
}

func TestNavStack_PushBackCanBack(t *testing.T) {
	n := NewNavStack()
	if n.CanBack() {
		t.Errorf("empty stack should not be able to go back")
	}
	n.Push(ViewSecretList)
	if !n.CanBack() {
		t.Errorf("after push, stack should be able to go back")
	}
	if n.Current() != ViewSecretList {
		t.Errorf("Current() = %v, want ViewSecretList", n.Current())
	}
	// Pushing the same view twice shouldn't grow the stack.
	n.Push(ViewSecretList)
	if got := len(n.stack); got != 2 {
		t.Errorf("duplicate push grew stack to %d, want 2", got)
	}
	// Back should pop once.
	prev := n.Back()
	if prev != ViewContextList {
		t.Errorf("Back() = %v, want ViewContextList", prev)
	}
	if n.CanBack() {
		t.Errorf("after popping to root, stack should not be able to go back")
	}
}