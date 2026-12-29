// Package tabview provides model for tabbed view
package tabview

import (
	"strconv"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	zone "github.com/lrstanley/bubblezone/v2"
)

// TabOps is a set of operations bound to a concrete tab content. Erasing the
// concrete type at the tabview boundary lets tabview hold heterogeneous tabs
// while each tab's [tabModel.Update] still returns its exact type.
type TabOps struct {
	init    func() tea.Cmd
	update  func(msg tea.Msg) tea.Cmd
	view    func() string
	resize  func(width, height int)
	width   func() int
	focused func() bool
	focus   func()
	blur    func()
}

// tabModel describes the operations a tab content must provide to be bound
// into a tabview. It is used only as a compile-time bound by [Bind], which routes
// [tabModel.Update] (returning the exact concrete type T) through a closure.
type tabModel[T any] interface {
	Init() tea.Cmd
	Update(msg tea.Msg) (T, tea.Cmd)
	View() string
	Resize(width, height int)
	Width() int
	Focused() bool
	Focus()
	Blur()
}

// Bind binds a concrete tab content model into a TabOps. [TabOps.update] is dispatched
// through the content's [tabModel.Update], which returns the exact concrete type T.
func Bind[T tabModel[T]](m *T) TabOps {
	return TabOps{
		init: (*m).Init,
		update: func(msg tea.Msg) tea.Cmd {
			_, cmd := (*m).Update(msg)
			return cmd
		},
		view:    (*m).View,
		resize:  (*m).Resize,
		width:   (*m).Width,
		focused: (*m).Focused,
		focus:   (*m).Focus,
		blur:    (*m).Blur,
	}
}

type Model struct {
	activeTab int

	tabTitles []string
	tabOps    []TabOps

	cachedTabBarView string
	zonePrefix       string

	styles Styles

	tabBarHeight int

	Keys KeyMap
}

type Tab struct {
	Title   string
	Content TabOps
}

func New(tabs []Tab) Model {
	zone.NewGlobal()
	tabTitles := make([]string, 0, len(tabs))
	tabOps := make([]TabOps, 0, len(tabs))
	for _, t := range tabs {
		t.Content.blur()
		tabTitles = append(tabTitles, t.Title)
		tabOps = append(tabOps, t.Content)
	}
	m := Model{
		tabTitles:  tabTitles,
		tabOps:     tabOps,
		zonePrefix: zone.NewPrefix(),
		Keys:       DefaultKeys(),
		styles:     DefaultStyles(),
	}
	border := m.styles.ActiveTabStyle.GetBorderStyle()
	m.tabBarHeight = border.GetBottomSize() + border.GetTopSize() + 1
	if len(tabOps) > 0 {
		m.tabOps[0].focus()
	}
	m.renderTabBar()
	return m
}

func (m *Model) SetStyles(styles Styles) {
	border := styles.ActiveTabStyle.GetBorderStyle()
	tabBarHeight := border.GetBottomSize() + border.GetTopSize() + 1
	m.styles = styles
	m.tabBarHeight = tabBarHeight
	m.renderTabBar()
}

func (m *Model) Resize(width, height int) {
	height -= m.tabBarHeight

	for _, op := range m.tabOps {
		op.resize(width, height)
	}

	m.renderTabBar()
}

func (m *Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, op := range m.tabOps {
		cmds = append(cmds, op.init())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.Keys.Next):
			return m, m.activateTab(m.activeTab + 1)
		case key.Matches(msg, m.Keys.Prev):
			return m, m.activateTab(m.activeTab - 1)
		}
	case tea.MouseReleaseMsg:
		if msg.Button == tea.MouseLeft {
			if idx, ok := m.tabAt(msg); ok {
				return m, m.activateTab(idx)
			}
		}
	}

	var cmds []tea.Cmd
	for _, op := range m.tabOps {
		cmds = append(cmds, op.update(msg))
	}
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if len(m.tabOps) == 0 || m.activeTab < 0 || m.activeTab >= len(m.tabOps) {
		return m.cachedTabBarView
	}
	tabView := m.tabOps[m.activeTab].view()

	return lipgloss.JoinVertical(
		lipgloss.Center,
		m.cachedTabBarView,
		tabView,
	)
}

func (m *Model) ActiveTabIndex() int { return m.activeTab }

func (m *Model) activateTab(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.tabOps) || idx == m.activeTab {
		return nil
	}

	m.tabOps[m.activeTab].blur()
	m.activeTab = idx
	m.tabOps[m.activeTab].focus()
	m.renderTabBar()
	return m.tabOps[m.activeTab].init()
}

func (m Model) tabAt(msg tea.MouseMsg) (int, bool) {
	for i := range m.tabTitles {
		if zone.Get(m.tabZoneID(i)).InBounds(msg) {
			return i, true
		}
	}
	return -1, false
}

func (m Model) tabZoneID(index int) string {
	return m.zonePrefix + strconv.Itoa(index)
}

func (m *Model) renderTabBar() {
	if len(m.tabOps) == 0 {
		m.cachedTabBarView = ""
		return
	}
	width := m.tabOps[m.activeTab].width()
	m.cachedTabBarView = renderTabBar(
		m.tabTitles,
		m.styles.ActiveTabStyle,
		m.styles.InactiveTabStyle,
		width,
		m.activeTab,
		func(index int, tabView string) string {
			return zone.Mark(m.tabZoneID(index), tabView)
		},
	)
}
