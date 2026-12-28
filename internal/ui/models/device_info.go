package models

import (
	"context"
	"fmt"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/alphameo/nm-tui/internal/ui/styles"
	"github.com/alphameo/nm-tui/internal/ui/tools/compositor"
	"github.com/alphameo/nm-tui/internal/ui/tools/renderer"
	zone "github.com/lrstanley/bubblezone/v2"
)

type deviceInfoConfig struct {
	title    string
	windowID string
}

var deviceInfoCfg = deviceInfoConfig{
	title:    "Device Info",
	windowID: "window",
}

type DeviceInfoModel struct {
	viewport viewport.Model

	sysMngr SystemManager
	Style   lipgloss.Style
}

func NewDeviceInfoModel(deviceManager SystemManager) *DeviceInfoModel {
	info := newDefaultViewport()
	model := &DeviceInfoModel{
		viewport: info,
		sysMngr:  deviceManager,
		Style:    lipgloss.NewStyle(),
	}

	return model
}

func (m *DeviceInfoModel) setNewDeviceCmd(name string) tea.Cmd {
	info, err := m.sysMngr.GetDeviceInfo(context.Background(), name)
	if err != nil {
		return NotifyCmd(
			fmt.Sprintf("Cannot get information about device %q", name),
		)
	}

	m.viewport.SetContent(info)
	_ = m.viewport.GotoTop()
	return nil
}

func (m *DeviceInfoModel) Resize(width, height int) {
	m.Style = m.Style.Width(width).Height(height)

	border := m.Style.GetBorderStyle()
	width -= border.GetLeftSize() + border.GetRightSize()
	height -= border.GetBottomSize() + border.GetTopSize()

	m.viewport.SetWidth(width)
	m.viewport.SetHeight(height)
}

func (m *DeviceInfoModel) Init() tea.Cmd {
	m.viewport.GotoTop()
	return nil
}

func (m *DeviceInfoModel) Update(msg tea.Msg) (*DeviceInfoModel, tea.Cmd) {
	if mouseMsg, ok := msg.(tea.MouseReleaseMsg); ok {
		if !zone.Get(deviceInfoCfg.windowID).InBounds(mouseMsg) {
			return m, ClosePopupCmd()
		}
	}
	var cmd tea.Cmd
	var cmds []tea.Cmd

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m *DeviceInfoModel) View() string {
	view := m.viewport.View()

	view = m.Style.Render(view)
	title := styles.DefaultStyle.Render(renderer.RenderTitle(deviceInfoCfg.title))
	view = compositor.Compose(
		title,
		view,
		compositor.Center,
		compositor.Begin,
		0,
		0,
	)
	zone.Mark(deviceInfoCfg.windowID, view)

	return view
}
