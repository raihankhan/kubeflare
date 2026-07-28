package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// newTestSidebar returns a sidebar sized like the production layout
// (24 cols) and focused so we can exercise cursor/footer behavior.
func newTestSidebar(focused bool, withCtx bool) SidebarModel {
	s := NewSidebarModel(NewStyles(KubeflareTheme)).
		SetSize(24, 40).
		SetFocused(focused)
	if withCtx {
		s = s.SetCurrentCtx("production").SetCurrentNS("payments")
	}
	return s
}

func TestFlatNavEntriesMatchesSections(t *testing.T) {
	want := 0
	for _, sec := range navSections {
		want += len(sec.entries)
	}
	got := len(flatNavEntries())
	if got != want {
		t.Errorf("flatNavEntries() = %d entries, want %d", got, want)
	}
}

func TestSetCurrentResyncsCursor(t *testing.T) {
	s := newTestSidebar(true, false)
	// Cursor should track the current view's entry.
	s = s.SetCurrent(ViewHeatmap)
	expected := -1
	for i, e := range flatNavEntries() {
		if e.view == ViewHeatmap {
			expected = i
			break
		}
	}
	if expected < 0 {
		t.Fatalf("ViewHeatmap missing from navSections")
	}
	if s.cursor != expected {
		t.Errorf("cursor = %d, want %d", s.cursor, expected)
	}
}

func TestMoveCursorClampsAtEdges(t *testing.T) {
	entries := flatNavEntries()
	first := 0
	last := len(entries) - 1

	if got := moveCursor(0, -5, len(entries)); got != first {
		t.Errorf("moveCursor(0, -5) = %d, want %d", got, first)
	}
	if got := moveCursor(last, 5, len(entries)); got != last {
		t.Errorf("moveCursor(last, +5) = %d, want %d", got, last)
	}
	if got := moveCursor(2, 1, len(entries)); got != 3 {
		t.Errorf("moveCursor(2, +1) = %d, want 3", got)
	}
	// Empty list must not panic.
	if got := moveCursor(0, 1, 0); got != 0 {
		t.Errorf("moveCursor on empty list = %d, want 0", got)
	}
}

func TestDownKeyMovesCursorAndSubmits(t *testing.T) {
	s := newTestSidebar(true, false)
	// Move from default cursor (ViewContextList, index 0) downward twice.
	s2, _ := s.Update(tea.KeyMsg{Type: tea.KeyDown})
	if s2.cursor != 1 {
		t.Errorf("after one Down, cursor = %d, want 1", s2.cursor)
	}
	s3, _ := s2.Update(tea.KeyMsg{Type: tea.KeyDown})
	if s3.cursor != 2 {
		t.Errorf("after two Downs, cursor = %d, want 2", s3.cursor)
	}

	// Enter on the cursor's entry should emit SidebarSelectedMsg with the
	// matching view.
	m4, cmd := s3.Update(tea.KeyMsg{Type: tea.KeyEnter})
	_ = m4
	msg := cmd()
	sel, ok := msg.(SidebarSelectedMsg)
	if !ok {
		t.Fatalf("Enter did not return SidebarSelectedMsg, got %T", msg)
	}
	want := flatNavEntries()[s3.cursor].view
	if sel.View != want {
		t.Errorf("selected view = %v, want %v", sel.View, want)
	}
}

func TestRowAtMissesNonClickableRows(t *testing.T) {
	s := newTestSidebar(true, false) // no context pill
	// y=0..3 are the header (title, version, separator, blank).
	for y := 0; y < 4; y++ {
		if got := s.RowAt(y); got != -1 {
			t.Errorf("RowAt(%d) = %d, want -1 (header row)", y, got)
		}
	}
	// y=4 should be the first section label.
	if got := s.RowAt(4); got != -1 {
		t.Errorf("RowAt(4) = %d, want -1 (first section label)", got)
	}
	// y=5 should be the first navigable entry (ViewContextList).
	if got := s.RowAt(5); got != 0 {
		t.Errorf("RowAt(5) = %d, want 0 (first entry)", got)
	}
}

func TestRowAtWithContextPillShiftsEntries(t *testing.T) {
	noCtx := newTestSidebar(true, false)
	withCtx := newTestSidebar(true, true)

	// Without context pill, the first entry sits at y=5.
	if got := noCtx.RowAt(5); got != 0 {
		t.Errorf("no-context: RowAt(5) = %d, want 0", got)
	}
	// With context pill (2 lines + 1 blank = 3 extra rows), the first
	// entry should sit at y=5+3 = 8.
	if got := withCtx.RowAt(5); got != -1 {
		t.Errorf("with-context: RowAt(5) = %d, want -1 (context pill row)", got)
	}
	if got := withCtx.RowAt(8); got != 0 {
		t.Errorf("with-context: RowAt(8) = %d, want 0 (first entry)", got)
	}
}

func TestRowAtOutOfBoundsReturnsNegativeOne(t *testing.T) {
	s := newTestSidebar(true, false)
	if got := s.RowAt(-1); got != -1 {
		t.Errorf("RowAt(-1) = %d, want -1", got)
	}
	if got := s.RowAt(9999); got != -1 {
		t.Errorf("RowAt(9999) = %d, want -1", got)
	}
}

func TestViewContainsSectionLabels(t *testing.T) {
	s := newTestSidebar(true, true)
	out := s.View()
	for _, sec := range navSections {
		upper := strings.ToUpper(sec.title)
		if !strings.Contains(out, upper) {
			t.Errorf("sidebar output missing section label %q", upper)
		}
	}
}

func TestViewContainsContextPillWhenSet(t *testing.T) {
	withCtx := newTestSidebar(true, true).SetCurrentCtx("production").SetCurrentNS("payments")
	noCtx := newTestSidebar(true, false)

	out := withCtx.View()
	if !strings.Contains(out, "CTX") {
		t.Errorf("context pill should show 'CTX' label, got:\n%s", out)
	}
	if !strings.Contains(out, "NS") {
		t.Errorf("context pill should show 'NS' label, got:\n%s", out)
	}
	if !strings.Contains(out, "production") {
		t.Errorf("sidebar with context pill should show context name, got:\n%s", out)
	}
	if !strings.Contains(out, "payments") {
		t.Errorf("sidebar with context pill should show namespace name, got:\n%s", out)
	}
	if strings.Contains(noCtx.View(), "production") {
		t.Errorf("sidebar without context should not contain context name")
	}
	if strings.Contains(noCtx.View(), "CTX") {
		t.Errorf("sidebar without context should not show 'CTX' label")
	}
}

func TestViewContainsFooterOnlyWhenFocused(t *testing.T) {
	focused := newTestSidebar(true, false).View()
	unfocused := newTestSidebar(false, false).View()

	if !strings.Contains(focused, "[tab]") {
		t.Errorf("focused sidebar should show footer hint")
	}
	if strings.Contains(unfocused, "[tab] back") {
		t.Errorf("unfocused sidebar should not show 'back' footer hint")
	}
}

func TestSectionLabelRendersCentered(t *testing.T) {
	out := buildSectionLabel(20, "CLUSTER", "10")
	if !strings.Contains(out, "CLUSTER") {
		t.Errorf("section label missing: %q", out)
	}
	// Should have at least one dash on each side.
	if !strings.HasPrefix(out, "─") || !strings.HasSuffix(out, "─") {
		t.Errorf("section label should be wrapped in dashes, got: %q", out)
	}
	// Total visible width must equal the requested budget so the row
	// doesn't wrap in narrow sidebars.
	if w := lipgloss.Width(out); w != 20 {
		t.Errorf("section label visible width = %d, want 20 (got %q)", w, out)
	}
}

func TestSectionLabelFallsBackOnNarrowWidth(t *testing.T) {
	out := buildSectionLabel(2, "CLUSTER", "10")
	if !strings.Contains(out, "─") {
		t.Errorf("narrow section label should fall back to plain rule, got: %q", out)
	}
	if strings.Contains(out, "CLUSTER") {
		t.Errorf("narrow section label should not include the text, got: %q", out)
	}
}

func TestTruncateRunes(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want string
	}{
		{"hello", 3, "hel…"},
		{"hello", 10, "hello"},
		{"hello", 0, ""},
		{"", 5, ""},
		// Multibyte: "héllo" — 'h','é','l','l','o' = 5 runes.
		{"héllo", 3, "hél…"},
	}
	for _, tc := range cases {
		if got := truncateRunes(tc.in, tc.n); got != tc.want {
			t.Errorf("truncateRunes(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
		}
	}
}

func TestCurrentMarkerRendersOnActiveView(t *testing.T) {
	s := newTestSidebar(false, true).SetCurrent(ViewPodList)
	out := s.View()
	// ◆ marker should appear exactly once when the current view is reachable.
	if c := strings.Count(out, "◆"); c != 1 {
		t.Errorf("◆ marker count = %d, want 1", c)
	}
}
