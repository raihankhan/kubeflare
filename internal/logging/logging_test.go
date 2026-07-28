package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestSetupJSONFormat(t *testing.T) {
	var buf bytes.Buffer
	logger := Setup(Options{Out: &buf, Format: "json", Level: "debug"})
	logger.Info("hello", slog.String("key", "value"))
	out := buf.String()
	if !strings.Contains(out, `"msg":"hello"`) {
		t.Errorf("expected JSON output, got %q", out)
	}
	if !strings.Contains(out, `"key":"value"`) {
		t.Errorf("expected key/value, got %q", out)
	}
	if !strings.Contains(out, `"program":"kubeflare"`) {
		t.Errorf("expected program tag, got %q", out)
	}
}

func TestSetupTextFormat(t *testing.T) {
	var buf bytes.Buffer
	logger := Setup(Options{Out: &buf, Format: "text", Level: "warn"})
	logger.Debug("ignored")
	logger.Warn("hello")
	out := buf.String()
	if !strings.Contains(out, "hello") {
		t.Errorf("expected warn msg, got %q", out)
	}
	if strings.Contains(out, "ignored") {
		t.Errorf("debug should be filtered out, got %q", out)
	}
}

func TestParseLevelDefaults(t *testing.T) {
	cases := map[string]slog.Level{
		"":        slog.LevelInfo,
		"info":    slog.LevelInfo,
		"INFO":    slog.LevelInfo,
		"debug":   slog.LevelDebug,
		"warn":    slog.LevelWarn,
		"warning": slog.LevelWarn,
		"error":   slog.LevelError,
		"trace":   slog.LevelInfo, // unknown → info
	}
	for in, want := range cases {
		if got := parseLevel(in); got != want {
			t.Errorf("parseLevel(%q) = %v, want %v", in, got, want)
		}
	}
}