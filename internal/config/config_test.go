package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	d := Default()
	if !d.ConfirmDeletes {
		t.Error("ConfirmDeletes should default to true")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KUBEFLARE_CONFIG_DIR", dir)

	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if filepath.Dir(s.Path()) != dir {
		t.Errorf("path = %q, want %q", s.Path(), dir)
	}

	// First load: no file → defaults.
	c, err := s.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.LastContext != "" {
		t.Errorf("fresh load should have empty context, got %q", c.LastContext)
	}

	// Save and reload.
	c.LastContext = "prod"
	c.LastNamespace = "team-a"
	c.ConfirmDeletes = false
	if err := s.Save(c); err != nil {
		t.Fatalf("Save: %v", err)
	}
	c2, err := s.Load()
	if err != nil {
		t.Fatalf("Load after save: %v", err)
	}
	if c2.LastContext != "prod" || c2.LastNamespace != "team-a" || c2.ConfirmDeletes {
		t.Errorf("round-trip mismatch: %+v", c2)
	}

	// File should have restrictive perms.
	info, err := os.Stat(s.Path())
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("perm = %v, want 0600", info.Mode().Perm())
	}
}

func TestStoreCorruptFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KUBEFLARE_CONFIG_DIR", dir)

	s, err := NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := os.WriteFile(s.Path(), []byte("not json"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	c, err := s.Load()
	if err == nil {
		t.Error("expected error from corrupt file")
	}
	if c.LastContext != "" {
		t.Error("expected defaults on corrupt file")
	}
	if !c.ConfirmDeletes {
		t.Error("expected defaults on corrupt file")
	}
}