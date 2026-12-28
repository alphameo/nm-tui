package tabview

import "charm.land/lipgloss/v2"

func RenderTabBar(
	titles []string,
	activeStyle,
	inactiveStyle lipgloss.Style,
	fullWidth int,
	active int,
) string {
	return renderTabBar(titles, activeStyle, inactiveStyle, fullWidth, active, nil)
}

func renderTabBar(
	titles []string,
	activeStyle,
	inactiveStyle lipgloss.Style,
	fullWidth int,
	active int,
	wrap func(index int, tabView string) string,
) string {
	tabCount := len(titles)
	if tabCount == 0 {
		return ""
	}
	tabWidth := fullWidth / tabCount
	tail := fullWidth % tabCount
	renderedTabs := make([]string, 0, tabCount)
	for i, t := range titles {
		style := inactiveStyle
		isActive := i == active
		if isActive {
			style = activeStyle
		}
		extraWidth := tail > 0
		if extraWidth {
			tail--
		}
		tabView := renderTab(t, style, tabWidth, i == 0, i == tabCount-1, isActive, extraWidth)
		if wrap != nil {
			tabView = wrap(i, tabView)
		}
		renderedTabs = append(renderedTabs, tabView)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, renderedTabs...)
}

func renderTab(
	title string,
	style lipgloss.Style,
	tabWidth int,
	isFirst, isLast, isActive, extraWidth bool,
) string {
	border, _, _, _, _ := style.GetBorder()
	if isFirst && isActive {
		border.BottomLeft = border.Left
	}
	if isFirst && !isActive {
		border.BottomLeft = border.MiddleLeft
	}
	if isLast && isActive {
		border.BottomRight = border.Right
	}
	if isLast && !isActive {
		border.BottomRight = border.MiddleRight
	}
	style = style.Border(border)
	if extraWidth {
		style = style.Width(tabWidth + 1)
	} else {
		style = style.Width(tabWidth)
	}
	return style.Render(title)
}
