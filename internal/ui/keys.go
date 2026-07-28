package ui

import "github.com/charmbracelet/bubbles/key"

// KeyMap holds all global key bindings. The bindings are split into
// "global" (work in every view) and view-specific groups. Use the
// `WithEnabled()` mask on the binding to scope it to a particular view
// when needed.
type KeyMap struct {
	// ── global ────────────────────────────────────────────────────────
	Up      key.Binding
	Down    key.Binding
	Left    key.Binding
	Right   key.Binding
	Enter   key.Binding
	Search  key.Binding
	Back    key.Binding
	Quit    key.Binding
	Help    key.Binding
	Refresh key.Binding
	Tab     key.Binding
	Palette key.Binding

	// ── list ──────────────────────────────────────────────────────────
	Add         key.Binding
	Edit        key.Binding
	Delete      key.Binding // lowercase x
	YAML        key.Binding // lowercase y
	Logs        key.Binding // lowercase l (pod)
	MultiSelect key.Binding // space, toggle current row

	// ── batch ─────────────────────────────────────────────────────────
	BatchDelete key.Binding // uppercase X

	// ── log stream ─────────────────────────────────────────────────────
	Follow key.Binding
	Clear  key.Binding
	Top    key.Binding // g
	Bottom key.Binding // G

	// ── form ───────────────────────────────────────────────────────────
	Save      key.Binding // ctrl+s
	PrevField key.Binding // shift+tab
	NextField key.Binding // tab (when in form)

	// ── navigation history ────────────────────────────────────────────
	PrevView key.Binding // alt+left — pop the view history

	// ── dialog ────────────────────────────────────────────────────────
	Confirm key.Binding // y
	Cancel  key.Binding // n / esc

	// ── global destructive ─────────────────────────────────────────────
	Undo key.Binding // u
}

// DefaultKeyMap is the global key binding set.
var DefaultKeyMap = KeyMap{
	Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Left:    key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left")),
	Right:   key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "right")),
	Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("↵", "select")),
	Search:  key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
	Back:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
	Tab:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "focus nav")),
	Palette: key.NewBinding(key.WithKeys("ctrl+k"), key.WithHelp("^k", "palette")),

	Add:         key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	Edit:        key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete:      key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "delete")),
	YAML:        key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "yaml")),
	Logs:        key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "logs")),
	MultiSelect: key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "select")),

	BatchDelete: key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "delete N")),

	Follow: key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "follow")),
	Clear:  key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "clear")),
	Top:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top")),
	Bottom: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom")),

	Save:      key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("^s", "save")),
	PrevField: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("⇧tab", "prev")),
	NextField: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next")),

	PrevView: key.NewBinding(key.WithKeys("alt+left"), key.WithHelp("⌥←", "back")),

	Confirm: key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "confirm")),
	Cancel:  key.NewBinding(key.WithKeys("n", "esc"), key.WithHelp("n/esc", "cancel")),

	Undo: key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "undo")),
}
