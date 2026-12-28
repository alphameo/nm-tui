package models

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"
)

func TestInnerSize(t *testing.T) {
	t.Parallel()

	style := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), true, true, true, true).
		Padding(1, 2, 3, 4) // top, right, bottom, left

	w, h := innerSize(style, 40, 20)
	if w != 32 || h != 14 {
		t.Fatalf("innerSize() = (%d, %d), want (32, 14)", w, h)
	}
}

func TestSizedStyle(t *testing.T) {
	t.Parallel()

	style := sizedStyle(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), 20, 6)

	if got := style.GetWidth(); got != 20 {
		t.Fatalf("style width = %d, want 20", got)
	}
	if got := style.GetHeight(); got != 6 {
		t.Fatalf("style height = %d, want 6", got)
	}

	overflowing := strings.Repeat(strings.Repeat("x", 40)+"\n", 20)
	rendered := style.Render(overflowing)
	if w := lipgloss.Width(rendered); w > 20 {
		t.Fatalf("rendered width = %d, want <= 20", w)
	}
	if h := lipgloss.Height(rendered); h > 6 {
		t.Fatalf("rendered height = %d, want <= 6", h)
	}
}

func TestResizeViewport(t *testing.T) {
	t.Parallel()

	vp := viewport.New()
	vp.Style = lipgloss.NewStyle().Padding(0, 2)

	resizeViewport(&vp, 30, 10)

	if got := vp.Width(); got != 26 {
		t.Fatalf("viewport width = %d, want 26", got)
	}
	if got := vp.Height(); got != 10 {
		t.Fatalf("viewport height = %d, want 10", got)
	}
}
