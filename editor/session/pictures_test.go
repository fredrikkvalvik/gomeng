package session

import (
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestPicturesArriveFromEveryGame(t *testing.T) {
	s, p := running(t)
	show := protocol.Show{Space: image.Pt(3, 4), Look: &scene.Look{Middle: api.Vec2{X: 5}, Scale: 2}}
	s.ShowPictures(show)
	assert.Equal(t, show, <-p.received)
	shows := func(p *player, pixel byte) {
		t.Helper()
		require.NoError(t, p.conn.Send(protocol.Picture{Size: image.Pt(1, 1), Pixels: []byte{pixel, 0, 0, 0}}))
		require.Eventually(t, func() bool { return s.picture().Pixels != nil && s.picture().Pixels[0] == pixel }, 5*time.Second, time.Millisecond)
	}
	shows(p, 1)

	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, show, <-p.received, "the new game does not know yet that there is a panel")
	shows(p, 2)
}

func TestEveryGameKnowsWhatStandsStill(t *testing.T) {
	s, p := running(t)
	s.StandStill(false) // as every game begins
	s.StandStill(true)
	assert.Equal(t, protocol.StandStill{On: true}, <-p.received)

	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, protocol.StandStill{On: true}, <-p.received)
	s.StandStill(false)
	assert.Equal(t, protocol.StandStill{}, <-p.received)
}

func TestOverlaysAreShownByEveryGame(t *testing.T) {
	s, p := running(t)
	chosen := settings.Overlays{}.With("Colliders", true).With("My own", true).With("Areas", true).With("Areas", false)
	s.ShowOverlays(chosen)
	want := protocol.ShowOverlays{Names: []string{"Colliders", "My own"}}
	assert.Equal(t, want, <-p.received)
	assert.Equal(t, chosen, s.settings.Overlays(), "it is kept")
	assert.Empty(t, s.settings.Problems(settings.OldLast))

	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, want, <-p.received)
	chosen.On = false
	s.ShowOverlays(chosen)
	assert.Equal(t, protocol.ShowOverlays{}, <-p.received)
	assert.Equal(t, chosen, s.settings.Overlays(), "which ones is kept too")
}

func TestPreviewsAreShownByEveryGame(t *testing.T) {
	s, p := running(t)
	archer := api.DataID{Table: "towers", Key: "archer"}
	show := protocol.ShowPreview{Space: image.Pt(3, 4), Of: archer, Round: 2, Speed: 1}
	s.ShowPreview(show)
	assert.Equal(t, show, <-p.received)
	shows := func(p *player, pixel byte) {
		t.Helper()
		require.NoError(t, p.conn.Send(protocol.PreviewPicture{Of: archer, Picture: protocol.Picture{Size: image.Pt(1, 1), Pixels: []byte{pixel, 0, 0, 0}}}))
		require.Eventually(t, func() bool {
			pixels := s.previewPicture().Picture.Pixels
			return pixels != nil && pixels[0] == pixel
		}, 5*time.Second, time.Millisecond)
	}
	shows(p, 1)

	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, show, <-p.received, "the new game does not know yet what is selected")
	shows(p, 2)
	require.NoError(t, p.conn.Send(protocol.PreviewPicture{Of: archer, Problem: "no sheet"}))
	require.Eventually(t, func() bool { return s.previewPicture().Problem == "no sheet" }, 5*time.Second, time.Millisecond)
}

func TestPick(t *testing.T) {
	s, p := running(t)
	answers := make(chan *protocol.Placement, 10)
	pick := func(x float64) protocol.Pick {
		s.Pick(api.Vec2{X: x}, func(hit *protocol.Placement) { answers <- hit })
		m := (<-p.received).(protocol.Pick)
		assert.Equal(t, x, m.At.X)
		return m
	}
	old, last := pick(1), pick(2)
	require.NoError(t, p.conn.Send(protocol.Picked{ID: old.ID}))
	require.NoError(t, p.conn.Send(protocol.Picked{ID: last.ID, Hit: &protocol.Placement{Entity: "a"}}))
	assert.Equal(t, api.EntityID("a"), (<-answers).Entity, "only the last one counts")

	require.NoError(t, p.conn.Send(protocol.Picked{ID: pick(3).ID}))
	assert.Nil(t, <-answers)
}

func TestMeasure(t *testing.T) {
	s, p := running(t)
	answers := make(chan scene.Extent, 10)
	measure := func() int {
		s.Measure(func(extent scene.Extent) { answers <- extent })
		return (<-p.received).(protocol.Measure).ID
	}
	old, last := measure(), measure()
	want := scene.Extent{World: &scene.Box{Max: api.Vec3{X: 3}}}
	require.NoError(t, p.conn.Send(protocol.Measured{ID: old}))
	require.NoError(t, p.conn.Send(protocol.Measured{ID: last, Extent: want}))
	assert.Equal(t, want, <-answers, "only the last one counts")
}

func TestPreviewIsNotAnEdit(t *testing.T) {
	s, p := running(t)
	s.Select(s.id)
	<-p.received
	at := func(x float64) scene.Edit {
		return scene.SetField{Entity: s.id, Component: scene.TransformIndex, Field: "Rotation", Value: float(x)}
	}
	s.Preview(at(5))
	s.Preview(at(6))
	for _, want := range []float64{5, 6} {
		assert.Equal(t, protocol.Change{Edit: at(want)}, <-p.received)
	}
	require.NoError(t, p.conn.Send(protocol.Refused{Reason: "no"}))
	view := s.viewer.view()
	assert.False(t, view.CanUndo)
	assert.False(t, view.Unsaved)

	require.NoError(t, s.Edit(at(6)))
	<-p.received
	s.Undo()
	undo := (<-p.received).(protocol.Change)
	assert.Equal(t, at(0), undo.Edit, "one step takes back all of it")
}

func TestAThumbnailComesFromTheNextGameIfNeedBe(t *testing.T) {
	s, p := running(t)
	s.DrawThumbnail("assets/rock.glb", 128)
	wanted := protocol.DrawThumbnail{File: "assets/rock.glb", Side: 128}
	assert.Equal(t, wanted, <-p.received)

	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, wanted, <-p.received, "the old game has not drawn it")
	drawn := protocol.Thumbnail{File: "assets/rock.glb", Uses: []paths.InGame{"assets/rock.glb"}, Pixels: []byte{1, 2, 3, 4}}
	require.NoError(t, p.conn.Send(drawn))
	require.Eventually(t, func() bool { return s.viewer.thumbnail().File != "" }, 5*time.Second, time.Millisecond)
	assert.Equal(t, drawn, s.viewer.thumbnail())

	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	s.Select(s.id)
	assert.IsType(t, protocol.Select{}, <-p.received, "that is done")
}
