package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// overlayAt composites `overlay` on top of `base` at the given (x, y)
// column/row offset, preserving the underlying frame. Lines that fall
// outside base's height are dropped; lines wider than `screenW` are
// truncated to fit.
//
// This is a lightweight replacement for lipgloss.PlaceOverlay (which was
// introduced in lipgloss v1.2.0). The implementation walks the overlay
// line-by-line and overwrites the corresponding slice of base, leaving
// the rest of the frame untouched.
func overlayAt(base, overlay string, x, y, screenW int) string {
	if overlay == "" {
		return base
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	baseLines := strings.Split(base, "\n")
	overlayLines := strings.Split(overlay, "\n")

	// Pad base with empty lines if the overlay extends past the bottom.
	for len(baseLines) < y+len(overlayLines) {
		baseLines = append(baseLines, "")
	}

	for i, line := range overlayLines {
		row := y + i
		if row < 0 || row >= len(baseLines) {
			continue
		}
		// Build the new row by concatenating the visible prefix of
		// base, the overlay (clipped to screenW), and the trailing
		// portion of base that the overlay did not cover.
		runes := []rune(baseLines[row])
		prefix := ""
		if x < len(runes) {
			prefix = string(runes[:x])
		} else {
			// Pad the prefix with spaces so the overlay doesn't pull
			// the visible content leftwards.
			prefix = string(runes) + strings.Repeat(" ", x-len(runes))
		}
		// Determine where the overlay ends (visible).
		overlayW := lipgloss.Width(line)
		// The trailing portion of base that survives:
		trailingStart := x + overlayW
		trailing := ""
		if trailingStart < len(runes) {
			trailing = string(runes[trailingStart:])
		}
		// Clamp to screen width so we don't render past the right edge.
		combined := prefix + line + trailing
		combinedRunes := []rune(combined)
		if screenW > 0 && len(combinedRunes) > screenW {
			combined = string(combinedRunes[:screenW])
		}
		baseLines[row] = combined
	}
	return strings.Join(baseLines, "\n")
}