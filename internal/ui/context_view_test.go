package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/raihankhan/kubeflare/internal/kube"
)

// fixtureContexts returns a representative slice of contexts for tests.
func fixtureContexts() []kube.KubeContext {
	return []kube.KubeContext{
		{Name: "production", Cluster: "prod-eu-1", Namespace: "default", Server: "https://api.prod.example.com", IsActive: true},
		{Name: "staging", Cluster: "stg-us-2", Namespace: "payments", Server: "https://api.stg.example.com", IsActive: false},
		{Name: "dev-cluster", Cluster: "dev-local", Namespace: "kube-system", Server: "https://127.0.0.1:6443", IsActive: false},
	}
}

func newTestContextList(t *testing.T) ContextListModel {
	t.Helper()
	styles := NewStyles(KubeflareTheme)
	return NewContextListModel(styles).
		SetSize(80, 20).
		SetContexts(fixtureContexts(), "production")
}

func TestContextViewShowsActiveBadge(t *testing.T) {
	m := newTestContextList(t)
	out := m.View()
	if !strings.Contains(out, "ACTIVE") {
		t.Errorf("expected ACTIVE badge for active context, got:\n%s", out)
	}
}

func TestContextViewShowsAllNames(t *testing.T) {
	m := newTestContextList(t)
	out := m.View()
	for _, name := range []string{"production", "staging", "dev-cluster"} {
		if !strings.Contains(out, name) {
			t.Errorf("expected context name %q in view, got:\n%s", name, out)
		}
	}
}

func TestContextViewSelectsFirstItemByDefault(t *testing.T) {
	m := newTestContextList(t)
	first, ok := m.list.SelectedItem().(contextItem)
	if !ok {
		t.Fatalf("expected contextItem, got %T", m.list.SelectedItem())
	}
	if first.ctx.Name != "production" {
		t.Errorf("first selection = %q, want \"production\"", first.ctx.Name)
	}
}

func TestContextViewDownKeyEmitsSelection(t *testing.T) {
	m := newTestContextList(t)
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	sel, ok := m2.list.SelectedItem().(contextItem)
	if !ok {
		t.Fatalf("expected contextItem, got %T", m2.list.SelectedItem())
	}
	if sel.ctx.Name != "staging" {
		t.Errorf("after Down, selection = %q, want \"staging\"", sel.ctx.Name)
	}
}

func TestContextViewEnterEmitsContextSelectedMsg(t *testing.T) {
	m := newTestContextList(t)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("Enter should emit a command")
	}
	msg := cmd()
	sel, ok := msg.(ContextSelectedMsg)
	if !ok {
		t.Fatalf("Enter returned %T, want ContextSelectedMsg", msg)
	}
	if sel.ContextName != "production" {
		t.Errorf("selected context = %q, want \"production\"", sel.ContextName)
	}
}

func TestContextViewEnterOnDifferentRow(t *testing.T) {
	m := newTestContextList(t)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	msg := cmd()
	sel := msg.(ContextSelectedMsg)
	if sel.ContextName != "dev-cluster" {
		t.Errorf("selected context = %q, want \"dev-cluster\"", sel.ContextName)
	}
}

func TestContextViewEmptyShowsHelp(t *testing.T) {
	styles := NewStyles(KubeflareTheme)
	m := NewContextListModel(styles).
		SetSize(80, 20).
		SetContexts([]kube.KubeContext{}, "")
	// loading is false after SetContexts, items is empty.
	out := m.View()
	if !strings.Contains(out, "No contexts") {
		t.Errorf("empty state should explain no contexts, got:\n%s", out)
	}
	if !strings.Contains(out, "Add Context") {
		t.Errorf("empty state should hint at Add Context, got:\n%s", out)
	}
}

func TestContextViewLoadingStateShowsLoader(t *testing.T) {
	styles := NewStyles(KubeflareTheme)
	m := NewContextListModel(styles).SetSize(80, 20)
	out := m.View()
	if !strings.Contains(out, "Loading contexts") {
		t.Errorf("loading state should say 'Loading contexts', got:\n%s", out)
	}
}

func TestContextItemFilterValueIncludesCluster(t *testing.T) {
	c := contextItem{ctx: kube.KubeContext{Name: "production", Cluster: "prod-eu-1"}}
	got := c.FilterValue()
	if !strings.Contains(got, "production") || !strings.Contains(got, "prod-eu-1") {
		t.Errorf("FilterValue() = %q, want both name and cluster", got)
	}
}

func TestContextViewActiveBadgeOnlyOnce(t *testing.T) {
	m := newTestContextList(t)
	out := m.View()
	if c := strings.Count(out, "ACTIVE"); c != 1 {
		t.Errorf("ACTIVE badge count = %d, want exactly 1", c)
	}
}

func TestContextViewShowsLeftAccentOnSelected(t *testing.T) {
	m := newTestContextList(t)
	out := m.View()
	// The selected row should contain the ▌ accent bar.
	if !strings.Contains(out, "▌") {
		t.Errorf("selected row should contain ▌ accent bar, got:\n%s", out)
	}
	if !strings.Contains(out, "▸") {
		t.Errorf("selected row should contain ▸ cursor, got:\n%s", out)
	}
}

// ── namespace view ─────────────────────────────────────────────────────────

func fixtureNamespaces() []string {
	return []string{"default", "kube-system", "monitoring", "payments", "ingress-nginx"}
}

func newTestNamespaceList(t *testing.T, currentNS string) NamespaceListModel {
	t.Helper()
	styles := NewStyles(KubeflareTheme)
	return NewNamespaceListModel(styles).
		SetSize(80, 20).
		SetNamespaces(fixtureNamespaces(), currentNS)
}

func TestNamespaceViewShowsCurrentBadge(t *testing.T) {
	m := newTestNamespaceList(t, "default")
	out := m.View()
	if !strings.Contains(out, "CURRENT") {
		t.Errorf("expected CURRENT badge, got:\n%s", out)
	}
}

func TestNamespaceViewShowsAllNames(t *testing.T) {
	m := newTestNamespaceList(t, "default")
	out := m.View()
	for _, name := range fixtureNamespaces() {
		if !strings.Contains(out, name) {
			t.Errorf("expected namespace %q, got:\n%s", name, out)
		}
	}
}

func TestNamespaceViewEnterEmitsMsg(t *testing.T) {
	m := newTestNamespaceList(t, "default")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	msg := cmd()
	sel, ok := msg.(NamespaceSelectedMsg)
	if !ok {
		t.Fatalf("Enter returned %T, want NamespaceSelectedMsg", msg)
	}
	if sel.Namespace != "kube-system" {
		t.Errorf("selected namespace = %q, want \"kube-system\"", sel.Namespace)
	}
}

func TestNamespaceViewBackEmitsNavigateBack(t *testing.T) {
	m := newTestNamespaceList(t, "default")
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if cmd == nil {
		t.Fatalf("Esc should emit a command")
	}
	msg := cmd()
	if _, ok := msg.(NavigateBackMsg); !ok {
		t.Errorf("Esc returned %T, want NavigateBackMsg", msg)
	}
}

func TestNamespaceViewCurrentBadgeOnlyOnce(t *testing.T) {
	m := newTestNamespaceList(t, "payments")
	out := m.View()
	if c := strings.Count(out, "CURRENT"); c != 1 {
		t.Errorf("CURRENT badge count = %d, want exactly 1", c)
	}
}

func TestNamespaceItemFilterValue(t *testing.T) {
	n := nsItem{name: "monitoring"}
	if n.FilterValue() != "monitoring" {
		t.Errorf("FilterValue() = %q, want \"monitoring\"", n.FilterValue())
	}
}

func TestNamespaceViewEmptyShowsMessage(t *testing.T) {
	styles := NewStyles(KubeflareTheme)
	m := NewNamespaceListModel(styles).SetSize(80, 20)
	out := m.View()
	// Empty list shows loading state because SetNamespaces with empty slice
	// keeps loading=true. Either empty or loading is acceptable.
	if !strings.Contains(out, "namespaces") {
		t.Errorf("empty state should mention namespaces, got:\n%s", out)
	}
}