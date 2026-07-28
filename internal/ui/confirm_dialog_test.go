package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestConfirmDialogYes(t *testing.T) {
	m := NewConfirmDialog("Delete foo?", "This is permanent.", "delete", true, nil)
	_, cmd, drop := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'y'}})
	if !drop {
		t.Error("expected drop=true")
	}
	if cmd == nil {
		t.Fatal("expected a command")
	}
	msg := cmd()
	conf, ok := msg.(ConfirmMsg)
	if !ok {
		t.Fatalf("expected ConfirmMsg, got %T", msg)
	}
	if !conf.Confirmed {
		t.Error("expected Confirmed=true")
	}
}

func TestConfirmDialogNo(t *testing.T) {
	m := NewConfirmDialog("Delete foo?", "This is permanent.", "delete", true, nil)
	for _, key := range []string{"n", "esc"} {
		var km tea.KeyMsg
		if key == "esc" {
			km = tea.KeyMsg{Type: tea.KeyEsc}
		} else {
			km = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
		}
		_, cmd, drop := m.Update(km)
		if !drop {
			t.Errorf("key=%q: expected drop", key)
		}
		if cmd == nil {
			t.Fatalf("key=%q: expected cmd", key)
		}
		msg := cmd()
		conf, ok := msg.(ConfirmMsg)
		if !ok || conf.Confirmed {
			t.Errorf("key=%q: expected ConfirmMsg{Confirmed:false}, got %+v", key, msg)
		}
	}
}

func TestConfirmDialogView(t *testing.T) {
	m := NewConfirmDialog("Delete foo?", "This is permanent.", "delete", true, nil)
	out := m.View()
	for _, want := range []string{"Delete foo?", "delete", "cancel"} {
		if !strings.Contains(out, want) {
			t.Errorf("View missing %q", want)
		}
	}
}
