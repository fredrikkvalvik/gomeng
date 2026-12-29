package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestPreviewFollowsTheSelection(t *testing.T) {
	s := newScreen(t)
	v := towersView()
	v.Phase = session.Running
	v.Tables[1].Preview = true
	s.show(v)
	p := s.m.shownEntry
	p.space = image.Pt(300, 200) // as if it had been painted
	asked := func() shownEntry {
		t.Helper()
		s.frame()
		require.NotEmpty(t, s.r.entries)
		return s.r.entries[len(s.r.entries)-1]
	}
	picture := func(key, problem string) protocol.EntryPicture {
		return protocol.EntryPicture{Table: "towers", Key: key, Problem: problem, Picture: protocol.Picture{Size: image.Pt(1, 1), Screen: image.Pt(1, 1), Scale: 1, Pixels: make([]byte, 4)}}
	}
	message := func() string {
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.message()
	}
	assert.False(t, s.shown(previewPaneID))

	s.m.openTable("towers")
	assert.Equal(t, shownEntry{session.Place{Table: "towers", Key: "archer"}, p.space, scene.Rect{}}, asked())
	assert.True(t, s.shown(previewPaneID))
	assert.Equal(t, "Loading the preview…", message())
	p.takeEntry(picture("wall", ""))
	assert.Nil(t, p.newest, "it is of another entry")
	p.takeEntry(picture("archer", ""))
	assert.NotNil(t, p.newest)

	s.m.entry.Set("wall")
	assert.Equal(t, "wall", asked().at.Key)
	assert.NotNil(t, p.newest, "the old one stays until the new one is there")
	p.takeEntry(picture("wall", "no sheet"))
	assert.Nil(t, p.newest)
	assert.Equal(t, "no sheet", message())

	before := len(s.r.entries)
	p.pointer(fluidui.SurfacePointer{Phase: "down"})
	p.pointer(fluidui.SurfacePointer{Phase: "up"})
	assert.Len(t, s.r.entries, before+1, "a click starts it over")
	assert.Equal(t, "wall", asked().at.Key)

	s.m.openTable("cards")
	assert.Zero(t, asked().space, "cards have no preview")
	assert.False(t, s.shown(previewPaneID))
	s.m.openTable("towers")
	assert.NotZero(t, asked().space)
	s.m.closeTable()
	assert.Zero(t, asked().space, "nobody sees it next to the scene")
}
