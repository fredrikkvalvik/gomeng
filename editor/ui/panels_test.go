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

func TestViewsSwapPanels(t *testing.T) {
	s := newSceneScreen(t)
	var kept session.Layout
	s.m.panels.keep = func(l session.Layout) { kept = l }
	assert.Equal(t, leftPanel, s.panelOf(treeID))
	assert.Equal(t, rightPanel, s.panelOf("inspector"))

	s.m.panels.choose(leftPanel, inspectorView)
	s.frame()
	assert.Equal(t, rightPanel, s.panelOf(treeID), "a view is only in one place")
	assert.Equal(t, leftPanel, s.panelOf("inspector"))
	assert.Equal(t, "a", s.m.tree.view.State().Selected)
	assert.Equal(t, inspectorView, kept.Left.View)

	s.m.panels.choose(bottomPanel, logView)
	s.frame()
	assert.Equal(t, bottomPanel, s.panelOf(logID))
	_, ok := s.ui.Lookup("files")
	assert.False(t, ok)
	s.m.panels.toggleView(filesView)
	s.frame()
	assert.Equal(t, bottomPanel, s.panelOf("files"))
	assert.False(t, s.m.panels.shows(logView))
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

func TestFindShowsTheList(t *testing.T) {
	s := newSceneScreen(t)
	s.press("toggle-left")
	s.shortcut("f", false)
	assert.True(t, s.shown(leftPanel))
	assert.Equal(t, searchID, s.ui.Focused())
}

// A table in a panel and what is in the middle are used side by side.
func TestATableInAPanel(t *testing.T) {
	s := newScreen(t)
	s.show(towersView())
	s.m.panels.choose(bottomPanel, tableViews+"towers")
	s.frame()
	assert.False(t, s.shown("table-pane"))
	inPanel := s.m.panels.tables["towers"]
	require.NotNil(t, inPanel)

	inPanel.pick("wall")
	s.frame()
	assert.Contains(t, s.m.rows.Get()[0].key, "data/towers/wall", "the inspector shows what was clicked last")
	s.m.selected.Set("a")
	s.frame()
	assert.Empty(t, s.m.table.Get())
	assert.Equal(t, "wall", inPanel.grid.Selected(), "it stays selected")
	s.press("table/towers-duplicate")
	assert.Equal(t, "towers", s.m.table.Get(), "the button is about its own table")

	// Another table can be in the middle. This one opens where it is.
	s.m.openTable("cards")
	s.frame()
	assert.True(t, s.shown("table-pane"))
	s.m.openEntry("towers", "archer")
	s.frame()
	assert.Equal(t, "archer", inPanel.grid.Selected())
	assert.Equal(t, "cards", s.m.middle.Get())

	s.m.panels.choose(bottomPanel, tableViews+"cards")
	s.frame()
	assert.False(t, s.shown("table-pane"), "it has moved")
	assert.Empty(t, s.m.table.Get(), "nobody sees towers any more")
	s.m.openTable("towers")
	s.frame()
	assert.Equal(t, "towers", s.m.middle.Get())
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
