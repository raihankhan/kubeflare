package ui

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/raihankhan/kubeflare/internal/kube"
)

// RBACModel shows roles, role bindings, and cluster roles visible to the
// current namespace/context.
type RBACModel struct {
	factory *kube.ClientFactory
	ctxName string
	nsName  string
	list    list.Model
	styles  *Styles
	loading bool
	width   int
}

type rbacItem struct {
	title string
	meta  string
}

func (r rbacItem) FilterValue() string { return r.title }

type rbacDelegate struct {
	width  int
	styles *Styles
}

func (d rbacDelegate) Height() int                             { return 2 }
func (d rbacDelegate) Spacing() int                            { return 1 }
func (d rbacDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d rbacDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(rbacItem)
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

func NewRBACModel(styles *Styles) RBACModel {
	d := rbacDelegate{width: 80, styles: styles}
	l := list.New(nil, d, 80, 20)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	applyListTheme(&l, styles)
	return RBACModel{list: l, styles: styles, loading: true, width: 80}
}

func (m RBACModel) SetFactory(f *kube.ClientFactory, ctx, ns string) RBACModel {
	m.factory = f
	m.ctxName = ctx
	m.nsName = ns
	return m
}

func (m RBACModel) SetSize(w, h int) RBACModel {
	m.width = w
	m.list.SetSize(w, h)
	m.list.SetDelegate(rbacDelegate{width: w, styles: m.styles})
	return m
}

func (m RBACModel) Init() tea.Cmd { return nil }

type rbacLoadedMsg struct {
	roles        []rbacv1.Role
	bindings     []rbacv1.RoleBinding
	clusterRoles []rbacv1.ClusterRole
	requestID    uint64
}
type rbacErrMsg struct {
	err       error
	requestID uint64
}

func (m RBACModel) Load(requestID uint64) tea.Cmd {
	factory, ctxName, nsName := m.factory, m.ctxName, m.nsName
	return func() tea.Msg {
		if factory == nil {
			return rbacErrMsg{err: fmt.Errorf("no client factory"), requestID: requestID}
		}
		client, err := factory.ForContext(ctxName)
		if err != nil {
			return rbacErrMsg{err: err, requestID: requestID}
		}
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		roles, _ := client.RbacV1().Roles(nsName).List(bgCtx, metav1.ListOptions{})
		bindings, _ := client.RbacV1().RoleBindings(nsName).List(bgCtx, metav1.ListOptions{})
		crs, _ := client.RbacV1().ClusterRoles().List(bgCtx, metav1.ListOptions{})

		var rList []rbacv1.Role
		if roles != nil {
			rList = roles.Items
		}
		var bList []rbacv1.RoleBinding
		if bindings != nil {
			bList = bindings.Items
		}
		var crList []rbacv1.ClusterRole
		if crs != nil {
			crList = crs.Items
		}

		return rbacLoadedMsg{
			roles: rList, bindings: bList, clusterRoles: crList,
			requestID: requestID,
		}
	}
}

func (m RBACModel) Update(msg tea.Msg) (RBACModel, tea.Cmd) {
	switch msg := msg.(type) {
	case rbacLoadedMsg:
		m.loading = false
		items := []list.Item{}
		for _, r := range msg.clusterRoles {
			items = append(items, rbacItem{
				title: "[CR] " + r.Name,
				meta:  fmt.Sprintf("    cluster role  |  rules: %d", len(r.Rules)),
			})
		}
		for _, r := range msg.roles {
			items = append(items, rbacItem{
				title: "[Role] " + r.Name,
				meta:  fmt.Sprintf("    namespace role  |  rules: %d", len(r.Rules)),
			})
		}
		for _, b := range msg.bindings {
			subjects := []string{}
			for _, s := range b.Subjects {
				subjects = append(subjects, fmt.Sprintf("%s/%s", s.Kind, s.Name))
			}
			items = append(items, rbacItem{
				title: "[Binding] " + b.Name,
				meta:  "    " + b.RoleRef.Kind + "/" + b.RoleRef.Name + "  →  " + strings.Join(subjects, ", "),
			})
		}
		m.list.SetItems(items)
		return m, nil
	case rbacErrMsg:
		m.loading = false
		return m, nil
	case tea.KeyMsg:
		if key.Matches(msg, DefaultKeyMap.Back) {
			return m, func() tea.Msg { return NavigateBackMsg{} }
		}
		if msg.String() == "r" {
			return m, m.Load(0)
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m RBACModel) View() string {
	if m.loading {
		return m.styles.TextMuted.Padding(1, 2).Render("Loading RBAC…")
	}
	if len(m.list.Items()) == 0 {
		return m.styles.ListEmptyText.Padding(1, 2).Render("No roles, role bindings, or cluster roles visible in this namespace.")
	}
	return m.list.View()
}
