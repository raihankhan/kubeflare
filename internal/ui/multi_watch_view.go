package ui

import (
	"context"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// MultiWatchModel shows a merged feed of pod status + recent events so the
// user can see what's happening across multiple resources at once. This is
// a read-only view; updates happen on keypress / timer.
type MultiWatchModel struct {
	factory *kube.ClientFactory
	ctxName string
	nsName  string

	pods   []corev1.Pod
	events []corev1.Event

	loading bool
	err     string
	width   int
	list    list.Model
	styles  *Styles
}

type multiItem struct {
	title string
	meta  string
}

func (m multiItem) FilterValue() string { return m.title }

type multiDelegate struct {
	width  int
	styles *Styles
}

func (d multiDelegate) Height() int                             { return 2 }
func (d multiDelegate) Spacing() int                            { return 1 }
func (d multiDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d multiDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(multiItem)
	if !ok {
		return
	}
	isSel := index == m.Index()
	title := "  " + Truncate(item.title, max(d.width-2, 1))
	meta := Truncate(item.meta, max(d.width, 1))

	titleStyle := rowNameStyle(d.styles, isSel)
	metaStyle := rowMetaStyle(d.styles, isSel)
	if isSel {
		bg := d.styles.RowSelected.Width(d.width)
		title = bg.Render(title)
		meta = bg.Render(meta)
	}
	fmt.Fprintf(w, "%s\n%s", titleStyle.Render(title), metaStyle.Render(meta)) //nolint:errcheck
}

func NewMultiWatchModel(styles *Styles) MultiWatchModel {
	d := multiDelegate{width: 80, styles: styles}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	applyListTheme(&l, styles)
	return MultiWatchModel{list: l, styles: styles, loading: true}
}

func (m MultiWatchModel) SetFactory(f *kube.ClientFactory, ctx, ns string) MultiWatchModel {
	m.factory = f
	m.ctxName = ctx
	m.nsName = ns
	return m
}

func (m MultiWatchModel) SetSize(w, h int) MultiWatchModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(multiDelegate{width: w, styles: m.styles})
	return m
}

func (m MultiWatchModel) Init() tea.Cmd { return nil }

type mwLoadedMsg struct {
	pods   []corev1.Pod
	events []corev1.Event
}
type mwErrMsg struct{ err error }

func (m MultiWatchModel) Load() tea.Cmd {
	factory, ctxName, nsName := m.factory, m.ctxName, m.nsName
	return func() tea.Msg {
		if factory == nil {
			return mwErrMsg{err: fmt.Errorf("no factory")}
		}
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return mwErrMsg{err: err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		pods, _ := client.CoreV1().Pods(nsName).List(ctx, metav1.ListOptions{})
		events, _ := client.CoreV1().Events(nsName).List(ctx, metav1.ListOptions{})
		var pList []corev1.Pod
		if pods != nil {
			pList = pods.Items
		}
		var eList []corev1.Event
		if events != nil {
			eList = events.Items
			// Most recent first; sort by LastTimestamp then CreationTimestamp.
			sort.SliceStable(eList, func(i, j int) bool {
				ti := eList[i].LastTimestamp.Time
				if ti.IsZero() {
					ti = eList[i].CreationTimestamp.Time
				}
				tj := eList[j].LastTimestamp.Time
				if tj.IsZero() {
					tj = eList[j].CreationTimestamp.Time
				}
				return ti.After(tj)
			})
			if len(eList) > 50 {
				eList = eList[:50]
			}
		}
		return mwLoadedMsg{pods: pList, events: eList}
	}
}

func (m MultiWatchModel) Update(msg tea.Msg) (MultiWatchModel, tea.Cmd) {
	switch msg := msg.(type) {
	case mwLoadedMsg:
		m.pods = msg.pods
		m.events = msg.events
		m.loading = false
		items := []list.Item{}
		for _, p := range m.pods {
			items = append(items, multiItem{
				title: "[Pod] " + p.Name,
				meta:  fmt.Sprintf("    phase=%s  ready=%d/%d", podPhaseString(p), podReadyCount(p), len(p.Spec.Containers)),
			})
		}
		for _, e := range m.events {
			items = append(items, multiItem{
				title: fmt.Sprintf("[Event] %s/%s", e.InvolvedObject.Kind, e.InvolvedObject.Name),
				meta:  fmt.Sprintf("    [%s] %s: %s", e.Type, e.Reason, Truncate(e.Message, 60)),
			})
		}
		m.list.SetItems(items)
		return m, nil
	case mwErrMsg:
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

func (m MultiWatchModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading multi-watch…")
	}
	if m.err != "" {
		return m.styles.ErrorSoft.Padding(1, 2).Render("Error: " + m.err)
	}
	hint := m.styles.TextFaint.Render("[r] refresh  [esc] back")
	if len(m.list.Items()) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("Nothing to show.") + "\n" + hint
	}
	return m.list.View() + "\n" + hint
}
