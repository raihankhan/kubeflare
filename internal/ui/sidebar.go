package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ── nav model ──────────────────────────────────────────────────────────────

// navEntry is a single navigable row in the sidebar.
type navEntry struct {
	label     string
	view      ViewState
	available bool
}

// navSection groups related nav entries under a labelled header.
type navSection struct {
	title   string
	entries []navEntry
}

// navSections is the source of truth for sidebar contents and order.
// Editing this list is the only thing needed to add, remove, or reorder
// navigation items.
var navSections = []navSection{
	{title: "Cluster", entries: []navEntry{
		{label: "Switch Context", view: ViewContextList, available: true},
		{label: "Add Context", view: ViewAddContext, available: true},
		{label: "Namespaces", view: ViewNamespaceList, available: true},
	}},
	{title: "Workloads", entries: []navEntry{
		{label: "Secrets", view: ViewSecretList, available: true},
		{label: "ConfigMaps", view: ViewConfigMapList, available: true},
		{label: "Pods", view: ViewPodList, available: true},
	}},
	{title: "Operations", entries: []navEntry{
		{label: "Port Forwards", view: ViewPortForward, available: true},
		{label: "Debug Pod", view: ViewDebugPod, available: true},
	}},
	{title: "Insights", entries: []navEntry{
		{label: "RBAC", view: ViewRBAC, available: true},
		{label: "Heatmap", view: ViewHeatmap, available: true},
		{label: "Multi-Watch", view: ViewMultiWatch, available: true},
	}},
}

// flatNavEntries flattens navSections into a single indexable slice of
// *navigable* entries (section titles are skipped). The index used by
// `cursor` references this slice.
func flatNavEntries() []navEntry {
	out := make([]navEntry, 0, 16)
	for _, sec := range navSections {
		out = append(out, sec.entries...)
	}
	return out
}

// ── model ──────────────────────────────────────────────────────────────────

// SidebarSelectedMsg is sent when the user selects a sidebar nav item.
type SidebarSelectedMsg struct{ View ViewState }

// SidebarModel is the manually-rendered left navigation panel.
type SidebarModel struct {
	cursor     int
	current    ViewState
	focused    bool
	width      int
	height     int
	styles     *Styles
	currentCtx string
	currentNS  string
}

func NewSidebarModel(styles *Styles) SidebarModel {
	return SidebarModel{cursor: 0, styles: styles}
}

func (s SidebarModel) SetCurrent(v ViewState) SidebarModel {
	s.current = v
	entries := flatNavEntries()
	for i, e := range entries {
		if e.view == v {
			s.cursor = i
			return s
		}
	}
	return s
}

// SetCurrentCtx updates the contextual pill shown beneath the title.
func (s SidebarModel) SetCurrentCtx(name string) SidebarModel {
	s.currentCtx = name
	return s
}

// SetCurrentNS updates the contextual pill shown beneath the title.
func (s SidebarModel) SetCurrentNS(namespace string) SidebarModel {
	s.currentNS = namespace
	return s
}

func (s SidebarModel) SetFocused(f bool) SidebarModel {
	s.focused = f
	return s
}

func (s SidebarModel) SetSize(w, h int) SidebarModel {
	s.width = w
	s.height = h
	return s
}

func (s SidebarModel) Init() tea.Cmd { return nil }

// RowAt maps a y-coordinate (in sidebar-local space, 0-indexed from the
// top of the rendered content) to a flat navEntry index. Returns -1 if y
// is outside the entry list or hits a non-clickable row (header, section
// label, separator, footer, context pill). Used by mouse clicks.
func (s SidebarModel) RowAt(y int) int {
	return s.renderedRowToFlatEntry(y)
}

func (s SidebarModel) Update(msg tea.Msg) (SidebarModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		entries := flatNavEntries()
		switch {
		case key.Matches(msg, DefaultKeyMap.Up):
			s.cursor = moveCursor(s.cursor, -1, len(entries))
		case key.Matches(msg, DefaultKeyMap.Down):
			s.cursor = moveCursor(s.cursor, 1, len(entries))
		case key.Matches(msg, DefaultKeyMap.Enter):
			if e := entries[s.cursor]; e.available {
				return s, func() tea.Msg { return SidebarSelectedMsg{View: e.view} }
			}
		}
	}
	return s, nil
}

// moveCursor walks the flat navigable entries by delta, clamping at the
// ends. There are no longer any dividers or section headers to skip
// because `cursor` indexes only navigable entries.
func moveCursor(cur, delta, n int) int {
	if n == 0 {
		return 0
	}
	next := cur + delta
	if next < 0 {
		return 0
	}
	if next >= n {
		return n - 1
	}
	return next
}

// ── layout math ────────────────────────────────────────────────────────────

// layoutRow describes one rendered line: entry is the flat index of a
// navigable entry, or -1 for non-clickable content (header, label, blank,
// footer, context pill).
type layoutRow struct {
	entry int
}

// computeLayout returns the y→entry map for the current render. Counts
// MUST match the line counts produced by View() — see the invariants
// documented in each block.
func (s SidebarModel) computeLayout() []layoutRow {
	rows := []layoutRow{}
	// Header: title (1) + version (1) + separator (1) + blank (1) = 4 lines.
	for i := 0; i < 4; i++ {
		rows = append(rows, layoutRow{entry: -1})
	}
	// Context pill: 2 lines + 1 blank IF a context is set; otherwise 0.
	if s.currentCtx != "" {
		rows = append(rows, layoutRow{entry: -1}, layoutRow{entry: -1})
		rows = append(rows, layoutRow{entry: -1}) // blank
	}
	// Sections: section label (1) + entry per (1) + blank line separator (1).
	entryIdx := 0
	for secIdx, sec := range navSections {
		_ = secIdx
		rows = append(rows, layoutRow{entry: -1}) // section label
		for range sec.entries {
			rows = append(rows, layoutRow{entry: entryIdx})
			entryIdx++
		}
		rows = append(rows, layoutRow{entry: -1}) // blank separator
	}
	// Footer: separator (1) + footer hint (1), only when focused.
	if s.focused {
		rows = append(rows, layoutRow{entry: -1}, layoutRow{entry: -1})
	}
	return rows
}

func (s SidebarModel) renderedRowToFlatEntry(y int) int {
	rows := s.computeLayout()
	if y < 0 || y >= len(rows) {
		return -1
	}
	return rows[y].entry
}

// ── view ──────────────────────────────────────────────────────────────────

func (s SidebarModel) View() string {
	if s.width == 0 {
		return ""
	}
	th := s.styles.theme
	innerW := s.width

	// ── header ──────────────────────────────────────────────────────────
	title := lipgloss.NewStyle().
		Foreground(th.TextAccent).Bold(true).
		Width(innerW).Padding(0, 1).
		Render("⚡ KUBEFLARE")

	version := lipgloss.NewStyle().
		Foreground(th.TextVersion).
		Width(innerW).Padding(0, 1).
		Render(AppVersion)

	borderColor := th.BorderInactive
	if s.focused {
		borderColor = th.BorderActive
	}
	sepLabel := ""
	if s.focused {
		sepLabel = " NAV "
	}
	sepLine := buildSepLine(innerW, sepLabel, borderColor)

	lines := []string{title, version, sepLine, ""}

	// ── context pill ────────────────────────────────────────────────────
	if s.currentCtx != "" {
		// Two labeled rows: "CTX  ● <name>" and "NS   <name>". The label
		// column is fixed-width uppercase faint text; the value column
		// takes the remainder and is truncated if too long.
		// Inner content width (after side padding) is innerW - 2.
		innerW2 := innerW - 2
		if innerW2 < 1 {
			innerW2 = 1
		}
		const labelW = 4 // "CTX " or "NS  "
		valueW := innerW2 - labelW - 1 // 1 for the space between
		if valueW < 1 {
			valueW = 1
		}

		ctxName := truncateRunes(s.currentCtx, valueW)
		nsName := s.currentNS
		if nsName == "" {
			nsName = "—"
		}
		nsName = truncateRunes(nsName, valueW)

		labelStyle := lipgloss.NewStyle().Foreground(th.TextFaint).Bold(true)
		ctxRow := labelStyle.Render("CTX") + " " +
			lipgloss.NewStyle().Foreground(th.Success).Bold(true).Render("● ") +
			lipgloss.NewStyle().Foreground(th.Text).Bold(true).Render(ctxName)
		nsRow := labelStyle.Render("NS ") + " " +
			lipgloss.NewStyle().Foreground(th.TextMuted).Render(nsName)

		// Force each row to fill the inner width so the right edge
		// aligns with the rest of the sidebar.
		ctxRowPadded := padToWidth(ctxRow, innerW2)
		nsRowPadded := padToWidth(nsRow, innerW2)

		lines = append(lines,
			lipgloss.NewStyle().Width(innerW).Padding(0, 1).Render(ctxRowPadded),
			lipgloss.NewStyle().Width(innerW).Padding(0, 1).Render(nsRowPadded),
			"",
		)
	}

	// ── sections ────────────────────────────────────────────────────────
	flat := flatNavEntries()
	flatIdx := 0
	for secIdx, sec := range navSections {
		label := buildSectionLabel(innerW, strings.ToUpper(sec.title), th.Subtle)
		lines = append(lines, label)
		for _, e := range sec.entries {
			isCursor := s.focused && flatIdx == s.cursor
			isCurrent := e.view == s.current
			entry := flat[flatIdx]
			lines = append(lines, renderNavEntry(innerW, entry, isCursor, isCurrent, th))
			flatIdx++
		}
		// Blank separator between sections, but skip the trailing one for
		// tighter visual rhythm — the footer separator carries the weight.
		if secIdx != len(navSections)-1 {
			lines = append(lines, "")
		}
	}

	// ── footer ──────────────────────────────────────────────────────────
	if s.focused {
		sep := buildSepLine(innerW, "", borderColor)
		// Pick the widest hint that fits without wrapping.
		var hint string
		switch {
		case innerW >= 32:
			hint = "[tab] back  ↑↓ nav  ↵ select"
		case innerW >= 24:
			hint = "[tab] back  ↑↓ nav  ↵"
		default:
			hint = "tab ⇄  ↑↓  ↵"
		}
		footer := lipgloss.NewStyle().
			Foreground(th.TextFaint).
			Width(innerW).Padding(0, 1).
			Render(hint)
		lines = append(lines, sep, footer)
	}

	content := strings.Join(lines, "\n")

	return lipgloss.NewStyle().
		Width(innerW).
		Height(s.height).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(borderColor).
		Render(content)
}

// renderNavEntry renders a single nav row with the four-way
// (cursor × current) styling.
func renderNavEntry(innerW int, e navEntry, isCursor, isCurrent bool, th Theme) string {
	marker := "  "
	if isCurrent {
		marker = lipgloss.NewStyle().Foreground(th.TextEmphasis).Render("◆ ")
	}
	if isCursor {
		marker = lipgloss.NewStyle().Foreground(th.TextAccent).Bold(true).Render("▸ ")
	}

	// When the cursor wins, suppress the current diamond so the cursor
	// stays readable on its background.
	if isCursor && isCurrent {
		marker = lipgloss.NewStyle().Foreground(th.TextBright).Bold(true).Render("▶ ")
	}

	label := marker + e.label
	// Pad out so the row fills the full sidebar width.
	if pad := innerW - lipgloss.Width(label); pad > 0 {
		label += strings.Repeat(" ", pad)
	}

	switch {
	case !e.available:
		return lipgloss.NewStyle().Foreground(th.Divider).Width(innerW).Render(label)
	case isCursor && isCurrent:
		return lipgloss.NewStyle().
			Foreground(th.TextBright).
			Background(th.RowCurrentCursor).
			Bold(true).Width(innerW).
			Render(label)
	case isCursor:
		return lipgloss.NewStyle().
			Foreground(th.TextAccent).
			Background(th.RowCursor).
			Width(innerW).
			Render(label)
	case isCurrent:
		return lipgloss.NewStyle().
			Foreground(th.TextEmphasis).Bold(true).
			Width(innerW).Render(label)
	default:
		return lipgloss.NewStyle().Foreground(th.TextMuted).Width(innerW).Render(label)
	}
}

// ── separators ─────────────────────────────────────────────────────────────

// buildSepLine renders a horizontal separator with an optional centered label.
func buildSepLine(width int, label string, color lipgloss.Color) string {
	if label == "" {
		return lipgloss.NewStyle().Foreground(color).
			Render(strings.Repeat("─", width))
	}
	side := max((width-len(label))/2, 0)
	right := max(width-side-len(label), 0)
	line := strings.Repeat("─", side) + label + strings.Repeat("─", right)
	return lipgloss.NewStyle().Foreground(color).Render(line)
}

// buildSectionLabel renders a section header like "── CLUSTER ──" centered
// over the available width. Falls back to a plain rule if the label
// alone exceeds the width.
func buildSectionLabel(width int, label string, color lipgloss.Color) string {
	if width <= 0 {
		return ""
	}
	// Final layout is: <dashes> + " " + label + " " + <dashes>, total = width.
	// Bail out if there isn't room for at least one dash on each side.
	if len(label)+4 > width {
		return lipgloss.NewStyle().Foreground(color).
			Render(strings.Repeat("─", width))
	}
	side := max((width-len(label)-2)/2, 1)
	right := width - side - len(label) - 2
	if right < 1 {
		right = 1
	}
	line := strings.Repeat("─", side) + " " + label + " " + strings.Repeat("─", right)
	return lipgloss.NewStyle().Foreground(color).Bold(true).Render(line)
}

// truncateRunes returns the first n runes of s as a string. Used to
// context-pill content without cutting multibyte glyphs. If truncation
// happens, an ellipsis (…) is appended to signal it to the reader,
// matching the behavior of banner.Truncate.
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i] + "…"
		}
		count++
	}
	return s
}

// padToWidth appends spaces to s until its visible width is at least w.
// ANSI escape codes are ignored for the width calculation.
func padToWidth(s string, w int) string {
	if w <= 0 {
		return s
	}
	if pad := w - lipgloss.Width(s); pad > 0 {
		return s + strings.Repeat(" ", pad)
	}
	return s
}
