package ui

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// PortForwardModel is a port-forward helper. In v1 it shows services +
// pods with ports in the current namespace and copies a kubectl
// port-forward command to the clipboard-like status bar — running the
// actual forward requires an external terminal. This keeps the TUI
// dependency-free (no SPDY transport plumbing).
type PortForwardModel struct {
	factory *kube.ClientFactory
	ctxName string
	nsName  string
	styles  *Styles

	list    list.Model
	entries []pfEntry

	loading bool
	err     string
	width   int
}

type pfEntry struct {
	kind string // "Pod" or "Service"
	name string
	port int32
}

func (p pfEntry) FilterValue() string { return p.name }

type pfDelegate struct {
	width  int
	styles *Styles
}

func (d pfDelegate) Height() int                             { return 2 }
func (d pfDelegate) Spacing() int                            { return 1 }
func (d pfDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d pfDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(pfEntry)
	if !ok {
		return
	}
	isSel := index == m.Index()
	title := fmt.Sprintf("  [%s] %s", item.kind, item.name)
	meta := fmt.Sprintf("    port %d — copy & run: kubectl port-forward -n <ns> %s/%s %d:%d",
		item.port, strings.ToLower(item.kind), item.name, item.port, item.port)

	titleStyle := rowNameStyle(d.styles, isSel)
	metaStyle := rowMetaStyle(d.styles, isSel)
	if isSel {
		bg := d.styles.RowSelected.Width(d.width)
		title = bg.Render(title)
		meta = bg.Render(meta)
	}
	fmt.Fprintf(w, "%s\n%s", titleStyle.Render(Truncate(title, max(d.width-2, 1))), metaStyle.Render(Truncate(meta, max(d.width, 1)))) //nolint:errcheck
}

func NewPortForwardModel(styles *Styles) PortForwardModel {
	d := pfDelegate{width: 80, styles: styles}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)
	return PortForwardModel{list: l, styles: styles, loading: true}
}

func (m PortForwardModel) SetFactory(f *kube.ClientFactory, ctx, ns string) PortForwardModel {
	m.factory = f
	m.ctxName = ctx
	m.nsName = ns
	return m
}

func (m PortForwardModel) SetSize(w, h int) PortForwardModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(pfDelegate{width: w, styles: m.styles})
	return m
}

func (m PortForwardModel) Init() tea.Cmd { return nil }

type pfLoadedMsg struct {
	entries []pfEntry
}
type pfErrMsg struct{ err error }

func (m PortForwardModel) Load() tea.Cmd {
	factory, ctxName, nsName := m.factory, m.ctxName, m.nsName
	return func() tea.Msg {
		if factory == nil {
			return pfErrMsg{err: fmt.Errorf("no factory")}
		}
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return pfErrMsg{err: err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var entries []pfEntry

		pods, err := client.CoreV1().Pods(nsName).List(ctx, metav1.ListOptions{})
		if err == nil && pods != nil {
			for _, p := range pods.Items {
				for _, c := range p.Spec.Containers {
					for _, port := range c.Ports {
						if port.ContainerPort > 0 {
							entries = append(entries, pfEntry{
								kind: "Pod", name: p.Name + " (" + c.Name + ")", port: port.ContainerPort,
							})
						}
					}
				}
			}
		}

		svcs, err := client.CoreV1().Services(nsName).List(ctx, metav1.ListOptions{})
		if err == nil && svcs != nil {
			for _, s := range svcs.Items {
				for _, port := range s.Spec.Ports {
					if port.Port > 0 {
						entries = append(entries, pfEntry{
							kind: "Service", name: s.Name, port: port.Port,
						})
					}
				}
			}
		}

		sort.Slice(entries, func(i, j int) bool {
			if entries[i].kind != entries[j].kind {
				return entries[i].kind < entries[j].kind
			}
			return entries[i].name < entries[j].name
		})

		return pfLoadedMsg{entries: entries}
	}
}

func (m PortForwardModel) Update(msg tea.Msg) (PortForwardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case pfLoadedMsg:
		m.entries = msg.entries
		m.loading = false
		items := make([]list.Item, len(msg.entries))
		for i, e := range msg.entries {
			items[i] = e
		}
		m.list.SetItems(items)
		return m, nil
	case pfErrMsg:
		m.err = msg.err.Error()
		m.loading = false
		return m, nil
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, DefaultKeyMap.Back):
			return m, func() tea.Msg { return NavigateBackMsg{} }
		case msg.String() == "r":
			return m, m.Load()
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// Selected returns the currently highlighted entry, if any.
func (m PortForwardModel) Selected() (pfEntry, bool) {
	item, ok := m.list.SelectedItem().(pfEntry)
	return item, ok
}

func (m PortForwardModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading port-forward targets…")
	}
	if m.err != "" {
		return m.styles.ErrorSoft.Padding(1, 2).Render("Error: " + m.err)
	}
	if len(m.entries) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No pods/services with ports in this namespace.")
	}
	hint := m.styles.TextFaint.Render("[r] refresh  [esc] back")
	return m.list.View() + "\n" + hint
}

// Suppress unused import warnings for corev1 if the package is ever pruned.
var _ corev1.PodPhase = ""
