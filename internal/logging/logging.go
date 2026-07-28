// Package logging is a tiny wrapper around log/slog that:
//   - honors KUBEFLARE_LOG=debug/info/warn/error
//   - writes JSON to stderr for machine consumers, text to stderr in TTY mode
//   - tags every record with the program name
//
// We avoid a third-party logger so the binary stays small and the
// behaviour is easy to audit. Bubble Tea handles the TUI log stream
// separately — this package is for the CLI side.
package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// Options controls Setup.
type Options struct {
	Level  string // "debug", "info", "warn", "error" — defaults to info
	Format string // "text" or "json" — defaults to text when stderr is a TTY, else json
	Out    io.Writer
}

// Setup installs a default slog logger and returns it. The returned logger
// is also installed as slog's default so any package that calls
// slog.Info(...) picks it up.
func Setup(opts Options) *slog.Logger {
	if opts.Out == nil {
		opts.Out = os.Stderr
	}
	if opts.Format == "" {
		opts.Format = detectFormat(opts.Out)
	}
	if opts.Level == "" {
		if v := strings.ToLower(os.Getenv("KUBEFLARE_LOG")); v != "" {
			opts.Level = v
		} else {
			opts.Level = "info"
		}
	}

	handlerOpts := &slog.HandlerOptions{Level: parseLevel(opts.Level)}
	var h slog.Handler
	switch opts.Format {
	case "json":
		h = slog.NewJSONHandler(opts.Out, handlerOpts)
	default:
		h = slog.NewTextHandler(opts.Out, handlerOpts)
	}
	logger := slog.New(h).With(slog.String("program", "kubeflare"))
	slog.SetDefault(logger)
	return logger
}

func detectFormat(w io.Writer) string {
	if f, ok := w.(*os.File); ok {
		// stderr is line-buffered with isatty-safe behaviour: if it's a TTY
		// we prefer human-readable output.
		info, err := f.Stat()
		if err != nil {
			return "json"
		}
		if info.Mode()&os.ModeCharDevice != 0 {
			return "text"
		}
	}
	return "json"
}

func parseLevel(s string) slog.Level {
	switch strings.ToLower(s) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}