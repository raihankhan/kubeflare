package ui

// ViewState identifies which view occupies the main content area.
type ViewState int

const (
	ViewContextList ViewState = iota
	ViewAddContext
	ViewNamespaceList
	ViewPodList
	ViewPodDetail
	ViewLogStream
	ViewSecretList
	ViewSecretForm
	ViewConfigMapList
	ViewConfigMapForm
	ViewYAML
	ViewPortForward
	ViewDebugPod
	ViewRBAC
	ViewHeatmap
	ViewMultiWatch
	ViewPalette
)

// NavStack provides push/pop navigation so Esc always goes back.
type NavStack struct {
	stack []ViewState
}

func NewNavStack() NavStack {
	return NavStack{stack: []ViewState{ViewContextList}}
}

func (n *NavStack) Push(v ViewState) {
	// If the same view is pushed twice in a row, don't grow the stack
	// — that creates a no-op Shift+Tab step that's more confusing
	// than helpful.
	if len(n.stack) > 0 && n.stack[len(n.stack)-1] == v {
		return
	}
	n.stack = append(n.stack, v)
}

// Back pops the top and returns the new current. Never pops past the root.
func (n *NavStack) Back() ViewState {
	if len(n.stack) <= 1 {
		return n.stack[0]
	}
	n.stack = n.stack[:len(n.stack)-1]
	return n.stack[len(n.stack)-1]
}

// CanBack reports whether Back would change the current view.
func (n *NavStack) CanBack() bool { return len(n.stack) > 1 }

// Current returns the top of the stack.
func (n *NavStack) Current() ViewState {
	if len(n.stack) == 0 {
		return ViewContextList
	}
	return n.stack[len(n.stack)-1]
}
