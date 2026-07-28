// Package config persists user preferences across runs. The file is a
// small JSON document at $XDG_CONFIG_HOME/kubeflare/config.json (default
// ~/.config/kubeflare/config.json). Schema is intentionally simple — any
// unknown keys are preserved on read so adding new fields doesn't break
// old configs.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Config is the on-disk user preferences document.
type Config struct {
	// LastContext is the context name chosen on the previous run.
	LastContext string `json:"last_context,omitempty"`
	// LastNamespace is the namespace chosen on the previous run.
	LastNamespace string `json:"last_namespace,omitempty"`
	// LastView is the top-level view that was active at exit.
	LastView string `json:"last_view,omitempty"`
	// ConfirmDeletes gates destructive actions (secrets, configmaps, pods).
	// The default is true and the user can opt out via the dialog.
	ConfirmDeletes bool `json:"confirm_deletes"`
	// VerboseLogs enables debug-level logging by default.
	VerboseLogs bool `json:"verbose_logs,omitempty"`
	// Theme names the active color theme (e.g. "kubeflare", "dracula",
	// "nord", "solarized", "light"). Unknown names are ignored at load
	// time and the default theme is used instead.
	Theme string `json:"theme,omitempty"`
}

// Default returns a Config with sensible defaults.
func Default() Config {
	return Config{
		ConfirmDeletes: true,
	}
}

// Store handles atomic read/write of the config file. It is safe to use
// from multiple goroutines.
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore returns a Store rooted at the user's config dir. The directory
// is created if missing.
func NewStore() (*Store, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("creating config dir: %w", err)
	}
	return &Store{path: filepath.Join(dir, "config.json")}, nil
}

// Path returns the on-disk file path. Used by `kubeflare config --path`.
func (s *Store) Path() string { return s.path }

// Load reads the config; missing file returns Default with no error.
func (s *Store) Load() (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), fmt.Errorf("reading config: %w", err)
	}
	c := Default()
	if err := json.Unmarshal(data, &c); err != nil {
		// Don't fail hard — a corrupt config file shouldn't brick the app.
		// Log via the returned error and start from defaults.
		return Default(), fmt.Errorf("parsing config (using defaults): %w", err)
	}
	return c, nil
}

// Save writes the config atomically (write to a temp file, then rename).
func (s *Store) Save(c Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling config: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("renaming config: %w", err)
	}
	return nil
}

// configDir returns $XDG_CONFIG_HOME/kubeflare or ~/.config/kubeflare.
func configDir() (string, error) {
	if dir := os.Getenv("KUBEFLARE_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "kubeflare"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating home dir: %w", err)
	}
	return filepath.Join(home, ".config", "kubeflare"), nil
}
