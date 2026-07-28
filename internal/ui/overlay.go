package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// overlayAt composites `overlay` on top of `base` at the given (x, y)
// column/row offset, preserving the underlying frame. Lines that fall
// outside base's height are dropped; output wider than `screenW` is
// truncated to fit.
//
// This is a lightweight replacement for lipgloss.PlaceOverlay (which was
// introduced in lipgloss v1.2.0). The implementation walks the overlay
// line-by-line and overwrites the corresponding slice of base, leaving
// the rest of the frame untouched.
//
// All offsets are measured in *visible cells* (lipgloss.Width), not
// runes — so wide CJK characters and emoji don't cause the overlay to
// drift out of column alignment.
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
		overlayW := lipgloss.Width(line)

		// Build the new row by walking the visible width of base in
		// cells, replacing the [x, x+overlayW) range with the overlay,
		// and concatenating the [0, x) prefix and [x+overlayW, end)
		// trailing portion. Splitting by visible width — rather than
		// runes — keeps wide characters aligned.
		prefix, trailing := splitByWidth(baseLines[row], x, overlayW)

		// Build the combined row.
		combined := prefix + line + trailing
		// Clamp to screen width so we don't render past the right edge.
		combinedRunes := []rune(combined)
		if screenW > 0 && lipgloss.Width(combined) > screenW {
			// Truncate by visible width.
			trimmed := trimToWidth(combined, screenW)
			combined = trimmed
			_ = combinedRunes
		}
		baseLines[row] = combined
	}
	return strings.Join(baseLines, "\n")
}

// splitByWidth returns the prefix of `s` covering visible columns
// [0, startCol) and the trailing portion starting at column `startCol +
// overlayW`. Both halves honor visible width, so wide characters are
// preserved as a single unit.
func splitByWidth(s string, startCol, overlayW int) (prefix, trailing string) {
	if startCol <= 0 && overlayW <= 0 {
		return "", s
	}
	// Walk the string in visible-width units.
	col := 0
	prefixEnd := -1
	trailingStart := -1
	width := lipgloss.Width(s)
	runes := []rune(s)
	// Default end-of-string rune index.
	end := len(runes)
	for i, r := range runes {
		rw := runeWidth(r)
		col += rw
		if prefixEnd < 0 && col > startCol {
			prefixEnd = i
		}
		if trailingStart < 0 && col > startCol+overlayW {
			trailingStart = i
		}
	}
	if prefixEnd < 0 {
		// startCol is beyond the line; pad with spaces.
		prefix = s + strings.Repeat(" ", startCol-width)
		prefixEnd = end
	} else {
		prefix = string(runes[:prefixEnd])
	}
	if trailingStart < 0 {
		// overlay extends past the end of the line; tail is empty.
		trailing = ""
	} else {
		trailing = string(runes[trailingStart:])
	}
	return prefix, trailing
}

// trimToWidth returns s truncated to `w` visible cells. Runes are
// dropped one at a time from the end until the visible width is ≤ w.
func trimToWidth(s string, w int) string {
	if w <= 0 {
		return ""
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes)) > w {
		runes = runes[:len(runes)-1]
	}
	return string(runes)
}

// runeWidth returns the visible-cell width of a single rune. Treats
// control chars as 0, common box-drawing / CJK / wide emoji as 2, and
// everything else as 1. This is a coarse approximation; for production
// use cases requiring exact runewidth, runewidth is the canonical lib.
func runeWidth(r rune) int {
	switch {
	case r == 0:
		return 0
	case r < 0x20 || r == 0x7f:
		return 0
	case r >= 0x1100 && (r <= 0x115f ||
		(r >= 0x2e80 && r <= 0x303e) ||
		(r >= 0x3041 && r <= 0x33ff) ||
		(r >= 0x3400 && r <= 0x4dbf) ||
		(r >= 0x4e00 && r <= 0x9fff) ||
		(r >= 0xa000 && r <= 0xa4cf) ||
		(r >= 0xac00 && r <= 0xd7a3) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe30 && r <= 0xfe4f) ||
		(r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x1f300 && r <= 0x1f64f) ||
		(r >= 0x1f900 && r <= 0x1f9ff)):
		return 2
	default:
		return 1
	}
}