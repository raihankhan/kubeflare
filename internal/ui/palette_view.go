package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"
)

// PaletteKind tags each entry in the palette by resource type.
type PaletteKind int

const (
	PaletteKindSecret PaletteKind = iota
	PaletteKindConfigMap
	PaletteKindPod
)

// PaletteEntry is one row in the palette list.
type PaletteEntry struct {
	Kind PaletteKind
	Name string
}

// PaletteSelectedMsg is emitted when the user picks an entry. The host
// switches the active view to the appropriate list and highlights the
// chosen row.
type PaletteSelectedMsg struct {
	Entry PaletteEntry
}

// PaletteDismissedMsg is emitted when the user closes the palette without
// picking anything.
type PaletteDismissedMsg struct{}

// PaletteModel is the Ctrl+K global search overlay. It walks the
// in-memory caches from the three list views (no extra K8s calls) and
// filters them by name as the user types.
type PaletteModel struct {
	input    textinput.Model
	query    string
	entries  []PaletteEntry
	filtered []PaletteEntry
	cursor   int

	styles *Styles
	width  int
	height int
}

// NewPaletteModel builds a palette pre-seeded with the current contents
// of the secret, configmap and pod lists. If any of those are nil/empty
// they're simply skipped.
func NewPaletteModel(styles *Styles, secrets []corev1.Secret, configmaps []corev1.ConfigMap, pods []corev1.Pod) PaletteModel {
	inp := textinput.New()
	inp.Placeholder = "Search secrets, configmaps, pods…"
	inp.PromptStyle = styles.InputPrompt
	inp.TextStyle = styles.InputText
	inp.Focus()
	inp.CharLimit = 128

	var entries []PaletteEntry
	for i := range secrets {
		entries = append(entries, PaletteEntry{Kind: PaletteKindSecret, Name: secrets[i].Name})
	}
	for i := range configmaps {
		entries = append(entries, PaletteEntry{Kind: PaletteKindConfigMap, Name: configmaps[i].Name})
	}
	for i := range pods {
		entries = append(entries, PaletteEntry{Kind: PaletteKindPod, Name: pods[i].Name})
	}

	m := PaletteModel{
		input:    inp,
		entries:  entries,
		filtered: entries, // empty query → show everything
		styles:   styles,
	}
	m.recompute()
	return m
}

// Init starts the textinput blink animation.
func (m PaletteModel) Init() tea.Cmd { return textinput.Blink }

// recompute re-runs the filter against the current query.
func (m *PaletteModel) recompute() {
	q := strings.ToLower(strings.TrimSpace(m.query))
	if q == "" {
		m.filtered = m.entries
	} else {
		out := make([]PaletteEntry, 0, len(m.entries))
		for _, e := range m.entries {
			if strings.Contains(strings.ToLower(e.Name), q) {
				out = append(out, e)
			}
		}
		m.filtered = out
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// Sealed returns whether the palette currently has no entries to show.
// The host decides whether to launch the palette at all.
func (m PaletteModel) Empty() bool { return len(m.filtered) == 0 }

// Update handles key input.
func (m PaletteModel) Update(msg tea.Msg) (PaletteModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back) || key.Matches(msg, DefaultKeyMap.Cancel):
			return m, func() tea.Msg { return PaletteDismissedMsg{} }
		case key.Matches(msg, DefaultKeyMap.Up):
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case key.Matches(msg, DefaultKeyMap.Down):
			if m.cursor < len(m.filtered)-1 {
				m.cursor++
			}
			return m, nil
		case key.Matches(msg, DefaultKeyMap.Enter):
			if m.cursor >= 0 && m.cursor < len(m.filtered) {
				entry := m.filtered[m.cursor]
				return m, func() tea.Msg { return PaletteSelectedMsg{Entry: entry} }
			}
			return m, nil
		}
	}

	// Forward non-esc/enter keystrokes into the text input.
	var cmd tea.Cmd
	prev := m.input.Value()
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prev {
		m.query = m.input.Value()
		m.recompute()
	}
	return m, cmd
}

// SetSize updates the palette's frame dimensions.
func (m PaletteModel) SetSize(w, h int) PaletteModel {
	m.width = w
	m.height = h
	// Reserve some slack for border/padding/title; keep inputs usable.
	m.input.Width = max(w-8, 8)
	return m
}

// View renders the palette as a centered overlay.
func (m PaletteModel) View() string {
	th := m.styles.theme
	boxW := max(m.width-4, 24)
	boxH := max(m.height-4, 6)

	var b strings.Builder
	title := m.styles.TextAccent.Bold(true).Render("⚡ Quick Search")
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(m.input.View())
	b.WriteString("\n\n")

	if len(m.filtered) == 0 {
		b.WriteString(m.styles.TextMuted.Render("No matches."))
	} else {
		// Bound the rendered list so a long result set doesn't blow the box.
		maxRows := max(boxH-6, 1)
		end := min(m.cursor+maxRows/2+1, len(m.filtered))
		start := max(end-maxRows, 0)

		for i := start; i < end; i++ {
			e := m.filtered[i]
			label := paletteEntryLabel(e)
			line := paletteKindLabel(e.Kind) + "  " + label
			if i == m.cursor {
				line = m.styles.PureWhite.Bold(true).Render("▸ ") + m.styles.ActiveItem.Render(line)
			} else {
				line = m.styles.TextMuted.Render("  ") + m.styles.NormalItem.Render(line)
			}
			b.WriteString(line)
			if i < end-1 {
				b.WriteString("\n")
			}
		}
		if start > 0 {
			b.WriteString("\n")
			b.WriteString(m.styles.TextFaint.Render("↑ …more"))
		}
		if end < len(m.filtered) {
			b.WriteString("\n")
			b.WriteString(m.styles.TextFaint.Render("↓ …more"))
		}
	}

	b.WriteString("\n\n")
	hint := m.styles.TextFaint.Render("↑↓ navigate  ↵ select  esc close")
	b.WriteString(hint)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(th.Primary).
		Padding(1, 2).
		Width(boxW).
		Background(th.Surface)

	return box.Render(b.String())
}

// paletteEntryLabel returns the human-friendly label for an entry.
func paletteEntryLabel(e PaletteEntry) string {
	switch e.Kind {
	case PaletteKindSecret:
		return e.Name + "  secret"
	case PaletteKindConfigMap:
		return e.Name + "  configmap"
	case PaletteKindPod:
		return e.Name + "  pod"
	}
	return e.Name
}

// paletteKindLabel is the short tag shown at the start of each row.
func paletteKindLabel(k PaletteKind) string {
	switch k {
	case PaletteKindSecret:
		return "SEC    "
	case PaletteKindConfigMap:
		return "CM     "
	case PaletteKindPod:
		return "POD    "
	}
	return "       "
}

// ViewForKind maps a palette entry to the view that should host it.
func (e PaletteEntry) ViewForKind() ViewState {
	switch e.Kind {
	case PaletteKindSecret:
		return ViewSecretList
	case PaletteKindConfigMap:
		return ViewConfigMapList
	case PaletteKindPod:
		return ViewPodList
	}
	return ViewContextList
}
