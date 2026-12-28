package models

import (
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
