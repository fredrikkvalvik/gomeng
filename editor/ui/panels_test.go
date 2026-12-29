package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// parentOf returns the panel that a widget is in, or the middle.
func (s *screen) panelOf(id string) string {
	s.t.Helper()
	for w := s.widget(id); ; w = s.widget(w.Parent) {
		switch w.ID {
		case leftPanel, rightPanel, bottomPanel, middleID:
			return w.ID
		}
		require.NotEmpty(s.t, w.Parent, "%s is in no panel", id)
	}
}

func TestPanelsHideAndKeepTheirSize(t *testing.T) {
	s := newSceneScreen(t)
	width := func(id string) float64 {
		b, _ := s.ui.Bounds(id)
		return b.W
	}
	left, right := width(leftPanel), width(rightPanel)
	assert.InDelta(t, 798*0.17, left, 1)
	for range 3 {
		s.press("toggle-left")
		assert.False(t, s.shown(leftPanel))
		assert.InDelta(t, right, width(rightPanel), 1, "only the middle grows")
		s.press("toggle-left")
	}
	assert.InDelta(t, left, width(leftPanel), 1)

	var kept session.Layout
	s.m.panels.keep = func(l session.Layout) { kept = l }
	require.NoError(t, s.ui.Focus(panesID+"::handle:0"))
	s.ui.KeyDown(fluidui.KeyRight, false)
	s.frame()
	assert.Equal(t, 22., kept.Left.Size)
	assert.Equal(t, 31., kept.Right.Size)
}

func TestATableThatIsGone(t *testing.T) {
	s := newScreen(t)
	s.show(view(5))
	s.m.panels.choose(rightPanel, tableViews+"towers")
	s.frame()
	assert.True(t, s.shown(rightPanel))
	s.show(towersView())
	assert.NotNil(t, s.m.panels.tables["towers"], "it is there as soon as the game has it")
}
