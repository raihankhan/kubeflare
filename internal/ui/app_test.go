package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/raihankhan/kubeflare/internal/config"
	"github.com/raihankhan/kubeflare/internal/kube"
)

func newTestModel(t *testing.T) AppModel {
	t.Helper()
	return NewAppModel("", "", "", config.Default(), nil)
}

// drive sends msg into m and returns the next model. Bubble Tea uses
// value semantics, so we always pass the latest copy back.
func drive(t *testing.T, m AppModel, msgs ...tea.Msg) AppModel {
	t.Helper()
	for _, msg := range msgs {
		var cmd tea.Cmd
		next, c := m.Update(msg)
		m, _ = next.(AppModel)
		_ = cmd
		_ = c
	}
	return m
}

func TestAppModelQuitFromGreeting(t *testing.T) {
	m := newTestModel(t)
	if m.state != stateGreeting {
		t.Fatal("expected stateGreeting on init")
	}
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if _, ok := out.(AppModel); !ok {
		t.Fatal("Update returned wrong model type")
	}
}

func TestAppModelEnterMainFromGreeting(t *testing.T) {
	m := newTestModel(t)
	out, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(AppModel)
	if m.state != stateMain {
		t.Errorf("expected stateMain, got %v", m.state)
	}
}

func TestContextLoadedMessage(t *testing.T) {
	m := newTestModel(t)
	m = drive(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	m = drive(t, m, contextListLoadedMsg{
		contexts: []kube.KubeContext{
			{Name: "alpha", IsActive: true, Namespace: "default"},
			{Name: "beta", IsActive: false, Namespace: "kube-system"},
		},
		requestID: m.ctxReqID,
	})
	if len(m.contextView.list.Items()) != 2 {
		t.Errorf("expected 2 items, got %d", len(m.contextView.list.Items()))
	}
}

func TestStaleContextLoadedDropped(t *testing.T) {
	m := newTestModel(t)
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	// Inject a stale message with requestID=0 — should be ignored.
	m = drive(t, m, contextListLoadedMsg{
		contexts:  []kube.KubeContext{{Name: "stale"}},
		requestID: 999,
	})
	if len(m.contextView.list.Items()) != 0 {
		t.Errorf("expected 0 items after stale load, got %d", len(m.contextView.list.Items()))
	}
}

func TestStatusGenRace(t *testing.T) {
	m := newTestModel(t)
	// Setting status bumps the generation counter.
	gen1 := m.setStatus("first", false)
	if gen1 != 1 {
		t.Errorf("gen after first = %d, want 1", gen1)
	}
	gen2 := m.setStatus("second", true)
	if gen2 != 2 {
		t.Errorf("gen after second = %d, want 2", gen2)
	}

	// An older clear command must not wipe the newer status.
	m2, _ := m.Update(statusClearMsg{generation: gen1})
	m = m2.(AppModel)
	if m.statusText != "second" {
		t.Errorf("older clear wiped newer status: %q", m.statusText)
	}
	// A matching clear must wipe.
	m2, _ = m.Update(statusClearMsg{generation: gen2})
	m = m2.(AppModel)
	if m.statusText != "" {
		t.Errorf("matching clear did not wipe: %q", m.statusText)
	}
}

func TestSidebarSelectViewAdvancement(t *testing.T) {
	m := newTestModel(t)
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	start := m.navStack.Current()
	m2, _ := m.Update(SidebarSelectedMsg{View: ViewSecretList})
	m = m2.(AppModel)
	if m.navStack.Current() != ViewSecretList {
		t.Errorf("expected ViewSecretList on top, got %v", m.navStack.Current())
	}
	if m.navStack.Current() == start && start != ViewSecretList {
		t.Errorf("nav stack didn't advance")
	}
}

func TestNavStackBackStopsAtRoot(t *testing.T) {
	m := newTestModel(t)
	if got := m.navStack.Back(); got != ViewContextList {
		t.Errorf("Back at root = %v, want ViewContextList", got)
	}
	m.navStack.Push(ViewSecretList)
	if got := m.navStack.Back(); got != ViewContextList {
		t.Errorf("Back after push = %v, want ViewContextList", got)
	}
}

func TestViewBeforeWindowSize(t *testing.T) {
	m := newTestModel(t)
	if got := m.View(); got != "" {
		t.Errorf("View with width=0 = %q, want empty", got)
	}
}

func TestQuitFromMain(t *testing.T) {
	m := newTestModel(t)
	m = drive(t, m, tea.WindowSizeMsg{Width: 100, Height: 30})
	m = drive(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	out, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	m = out.(AppModel)
	if cmd == nil {
		t.Fatal("expected tea.Quit cmd on q")
	}
	_ = m
}
