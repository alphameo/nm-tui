package models

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/alphameo/nm-tui/internal/ui/styles"
	"github.com/alphameo/nm-tui/internal/ui/tools/renderer"
	"github.com/alphameo/nm-tui/internal/ui/widgets"
)

type networkProfilesKeyMap struct {
	edit       key.Binding
	activate   key.Binding
	deactivate key.Binding
	delete     key.Binding
}

type NetworkProfilesModel struct {
	table              widgets.Table
	focusedTableStyles table.Styles
	bluredTableStyles  table.Styles

	focus bool

	keys networkProfilesKeyMap

	netMngr NetworksManager

	focusedStyle lipgloss.Style
	bluredStyle  lipgloss.Style
}

type networkProfilesConfig struct {
	stateColIdx int
	modeColIdx  int
	ssidColIdx  int
	nameColIdx  int
	uuidColIdx  int

	modeColTitle string
	ssidColTitle string
	nameColTitle string
	uuidColTitle string

	uuidWidthProportion float32
}

var networkProfilesCfg = networkProfilesConfig{
	stateColIdx: 0,
	modeColIdx:  1,
	ssidColIdx:  2,
	nameColIdx:  3,
	uuidColIdx:  4,

	modeColTitle: "Mode",
	ssidColTitle: "SSID",
	nameColTitle: "Name",
	uuidColTitle: "UUID",

	uuidWidthProportion: 0.5,
}

func NewNetworkProfilesModel(keys networkProfilesKeyMap, networksManager NetworksManager) *NetworkProfilesModel {
	cols := make([]table.Column, 5)
	cols[networkProfilesCfg.stateColIdx] = table.Column{
		Title: "State",
		Width: len("State"),
	}
	cols[networkProfilesCfg.modeColIdx] = table.Column{
		Title: networkProfilesCfg.modeColTitle,
		Width: len(networkProfilesCfg.modeColTitle),
	}
	cols[networkProfilesCfg.ssidColIdx] = table.Column{
		Title: networkProfilesCfg.ssidColTitle,
		Width: len(networkProfilesCfg.ssidColTitle),
	}
	cols[networkProfilesCfg.nameColIdx] = table.Column{
		Title: networkProfilesCfg.nameColTitle,
		Width: len(networkProfilesCfg.nameColTitle),
	}
	cols[networkProfilesCfg.uuidColIdx] = table.Column{
		Title: networkProfilesCfg.uuidColTitle,
		Width: len(networkProfilesCfg.uuidColTitle),
	}

	t := widgets.NewTable(widgets.WithColumns(cols))
	t.SetOnActivate(func(row table.Row) tea.Cmd {
		if len(row) <= networkProfilesCfg.uuidColIdx {
			return nil
		}
		return OpenProfileEditorCmd(row[networkProfilesCfg.uuidColIdx])
	})

	model := &NetworkProfilesModel{
		table:              t,
		focusedTableStyles: table.DefaultStyles(),
		bluredTableStyles:  table.DefaultStyles(),

		keys:         keys,
		netMngr:      networksManager,
		focusedStyle: lipgloss.NewStyle(),
		bluredStyle:  lipgloss.NewStyle(),
	}

	return model
}

func (m *NetworkProfilesModel) Resize(width, height int) {
	m.focusedStyle = m.focusedStyle.Width(width).Height(height)
	m.bluredStyle = m.bluredStyle.Width(width).Height(height)

	border := m.focusedStyle.GetBorderStyle()
	width -= border.GetLeftSize() + border.GetRightSize()
	height -= border.GetBottomSize() + border.GetTopSize()

	m.table.SetWidth(width)
	m.table.SetHeight(height)

	tablePaddingOffset := len(m.table.Columns()) * 2

	stateWidth := m.table.Columns()[networkProfilesCfg.stateColIdx].Width
	modeWidth := m.table.Columns()[networkProfilesCfg.modeColIdx].Width

	computedWidth := width - tablePaddingOffset - stateWidth - modeWidth
	uuidWidth := int(float32(computedWidth) * networkProfilesCfg.uuidWidthProportion)
	ssidWidth := int(float32(computedWidth-uuidWidth) * 0.5)
	nameWidth := computedWidth - ssidWidth - uuidWidth

	m.table.Columns()[networkProfilesCfg.uuidColIdx].Width = uuidWidth
	m.table.Columns()[networkProfilesCfg.nameColIdx].Width = nameWidth
	m.table.Columns()[networkProfilesCfg.ssidColIdx].Width = ssidWidth
	m.table.UpdateViewport()
}

func (m *NetworkProfilesModel) Width() int { return m.focusedStyle.GetWidth() }

func (m *NetworkProfilesModel) Height() int { return m.focusedStyle.GetHeight() }

func (m *NetworkProfilesModel) Focus() tea.Cmd {
	m.focus = true
	m.table.Focus()
	m.table.SetStyles(m.focusedTableStyles)
	return nil
}

func (m *NetworkProfilesModel) Blur() {
	m.focus = false
	m.table.Blur()
	m.table.SetStyles(m.bluredTableStyles)
}

func (m *NetworkProfilesModel) Focused() bool {
	return m.focus
}

func (m *NetworkProfilesModel) activeStyle() *lipgloss.Style {
	if m.focus {
		return &m.focusedStyle
	}
	return &m.bluredStyle
}

func (m *AvailableNetworksModel) UpdateTable() {
	if m.focus {
		m.table.SetStyles(m.focusedTableStyles)
	} else {
		m.table.SetStyles(m.bluredTableStyles)
	}
}

func (m *AvailableNetworksModel) SetTableStyles(focused, blured table.Styles) {
	m.bluredTableStyles = blured
	m.focusedTableStyles = focused
	m.UpdateTable()
}

func (m *NetworkProfilesModel) Update(msg tea.Msg) (*NetworkProfilesModel, tea.Cmd) {
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		if !m.focus {
			return m, nil
		}
		switch {
		case key.Matches(msg, m.keys.edit):
			row := m.table.SelectedRow()
			if row == nil {
				return m, nil
			}
			name := row[networkProfilesCfg.uuidColIdx]

			return m, OpenProfileEditorCmd(name)

		case key.Matches(msg, m.keys.activate):
			return m, m.activateConnToSelectedCmd()

		case key.Matches(msg, m.keys.deactivate):
			return m, m.deactivateConnToSelectedCmd()
		case key.Matches(msg, m.keys.delete):
			return m, m.deleteSelectedCmd()
		}
	}

	var cmd tea.Cmd
	var cmds []tea.Cmd

	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *NetworkProfilesModel) View() string {
	view := m.table.View()

	style := m.activeStyle()
	view = renderer.RenderWithTitleAndKeybind(
		view,
		"Network profiles",
		"2",
		*style,
		styles.AccentColor,
	)
	return view
}

func (m *NetworkProfilesModel) setProfiles(list []NetworkProfileShort, err error) tea.Cmd {
	rows := []table.Row{}
	for _, profile := range list {
		var stateIcon string
		if profile.Active {
			stateIcon = styles.SymbolCheck
		} else if profile.Available {
			stateIcon = styles.SymbolAvailable
		}
		row := make([]string, 5)
		row[networkProfilesCfg.uuidColIdx] = profile.UUID
		row[networkProfilesCfg.modeColIdx] = profile.Mode
		row[networkProfilesCfg.stateColIdx] = stateIcon
		row[networkProfilesCfg.nameColIdx] = profile.Name
		row[networkProfilesCfg.ssidColIdx] = profile.SSID
		rows = append(rows, row)
	}

	m.table.SetRows(rows)
	m.table.UpdateViewport()

	cmds := []tea.Cmd{SetNetworksStateCmd(NetsDone)}
	if err != nil {
		cmds = append(cmds, NotifyCmd("Cannot get network profiles"))
	}
	return tea.Batch(cmds...)
}

func (m *NetworkProfilesModel) activateConnToSelectedCmd() tea.Cmd {
	row := m.table.SelectedRow()
	if len(row) <= networkProfilesCfg.uuidColIdx {
		return nil
	}
	name := row[networkProfilesCfg.uuidColIdx]
	return tea.Sequence(
		SetNetworksStateCmd(NetsActivating),
		func() tea.Msg {
			err := m.netMngr.ActivateProfile(context.Background(), name)
			if err != nil {
				return tea.Batch(
					SetNetworksStateCmd(NetsDone),
					NotifyCmd(fmt.Sprintf("Cannot connect to %q", name)),
				)
			}
			return tea.Batch(
				SetNetworksStateCmd(NetsDone),
				m.gotoTop(),
				QuickRescanNetworksCmd(),
			)
		},
	)
}

func (m *NetworkProfilesModel) deactivateConnToSelectedCmd() tea.Cmd {
	row := m.table.SelectedRow()
	if len(row) <= networkProfilesCfg.uuidColIdx {
		return nil
	}
	name := row[networkProfilesCfg.uuidColIdx]
	return tea.Sequence(SetNetworksStateCmd(NetsDeactivating),
		func() tea.Msg {
			err := m.netMngr.DeactivateProfile(context.Background(), name)
			if err != nil {
				return tea.Batch(
					SetNetworksStateCmd(NetsDone),
					NotifyCmd(
						fmt.Sprintf("Error while deactivating connection with %q", name),
					),
				)
			}
			return tea.Batch(
				SetNetworksStateCmd(NetsDone),
				m.gotoTop(),
				QuickRescanNetworksCmd(),
			)
		})
}

func (m *NetworkProfilesModel) deleteSelectedCmd() tea.Cmd {
	row := m.table.SelectedRow()
	if len(row) <= max(networkProfilesCfg.uuidColIdx, networkProfilesCfg.nameColIdx) {
		return nil
	}
	uuid := row[networkProfilesCfg.uuidColIdx]
	name := row[networkProfilesCfg.nameColIdx]
	question := fmt.Sprintf("Confirm deletion of %q profile", name)
	return ConfirmCmd(question, m.delete(uuid))
}

func (m *NetworkProfilesModel) delete(id string) tea.Cmd {
	return func() tea.Msg {
		err := m.netMngr.DeleteProfile(context.Background(), id)
		if err != nil {
			return NotifyCmd(fmt.Sprintf("Error while deleting profile %q", id))
		}
		cursor := m.table.Cursor()
		if cursor == len(m.table.Rows())-1 {
			m.table.SetCursor(cursor - 1)
		}
		return QuickRescanNetworksCmd()
	}
}

func (m *NetworkProfilesModel) gotoTop() tea.Cmd {
	return func() tea.Msg {
		m.table.GotoTop()
		return NilCmd()
	}
}
