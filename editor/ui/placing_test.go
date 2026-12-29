package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// fromAbove shows the ground from straight above: 10 pixels are a metre, and the middle of
// the screen is the middle of the world.
var fromAbove = scene.Matrix3D{{10, 0, 0, 200}, {0, 0, 10, 100}, {0, 0, 0, 0}, {0, 0, 0, 1}}

// newFloor returns a game with files whose picture shows a scene, in 3D or not.
func newFloor(t *testing.T, in3D bool) *screen {
	t.Helper()
	s := newStage(t, nil)
	s.show(session.View{
		Phase: session.Running, SceneFile: "main.toml", Files: someFiles, Templates: []string{"templates/tree.toml"},
		Entities: []session.Entity{{ID: "a", Is3D: in3D}},
		Tables:   []session.Table{{Name: api.SheetTable, Entries: []api.DataEntry{{Key: "walker"}}}},
	})
	picture := protocol.Picture{Size: image.Pt(200, 100), Screen: image.Pt(400, 200), Scale: 0.5, Scene: scene.Matrix{A: 2, D: 2, X: 10}}
	if in3D {
		picture.Eye, picture.World = true, &fromAbove
		s.m.panel.look = looking{eye: home, scene: "main.toml"}
	}
	s.m.panel.take(picture)
	s.m.panel.shown = placedPicture{bounds: fluidui.Rect{W: 200, H: 100}, scale: 0.5}
	return s
}

func (s *screen) dropped(card fileCard, at api.Vec2) session.New {
	s.t.Helper()
	before := len(s.r.added)
	s.m.panel.drop(card, at)
	require.Len(s.t, s.r.added, before+1)
	assert.Equal(s.t, "b", s.m.selected.Get(), "what is new is selected")
	return s.r.added[before]
}

func shows(component, field, path string) []scene.ComponentData {
	return []scene.ComponentData{{Type: component, Fields: []api.Field{{Name: field, Value: text(path)}}}}
}

func TestDropIn2D(t *testing.T) {
	s := newFloor(t, false)
	at := api.Vec2{X: 110.4, Y: 60}
	got := s.dropped(fileCard{file: someFiles[0]}, at)
	assert.Equal(t, session.New{
		Name: "hero", Components: shows("Sprite", "Image", "assets/hero.png"),
		Place: session.OnScreen{At: api.Vec2{X: 110, Y: 60}, View: scene.Matrix{A: 2, D: 2, X: 10}},
	}, got)
	got = s.dropped(fileCard{file: session.File{Path: "walker", Kind: sheetKind}}, at)
	assert.Equal(t, shows("Sprite", "Sheet", "walker"), got.Components)
}

func TestDropIn3D(t *testing.T) {
	s := newFloor(t, true)
	got := s.dropped(fileCard{file: someFiles[1]}, api.Vec2{X: 230, Y: 80})
	assert.Equal(t, session.New{Name: "big", Components: shows("Model", "File", "assets/rocks/big.glb"), Place: session.InWorld{At: api.Vec3{X: 3, Z: -2}}}, got)
	got = s.dropped(fileCard{file: someFiles[0]}, api.Vec2{X: 230, Y: 80})
	assert.IsType(t, session.InWorld{}, got.Place, "an image is in the 3D world too, if that is what the user sees")
	got = s.dropped(fileCard{file: someFiles[0]}, api.Vec2{X: 1e6, Y: 80})
	assert.Equal(t, session.InWorld{}, got.Place, "not out of sight, close to the horizon")
}

func TestWhatCannotBeDropped(t *testing.T) {
	s := newFloor(t, false)
	for _, c := range []struct {
		file session.File
		want string
	}{
		{someFiles[1], "is 3D"},
		{someFiles[4], "nothing to see"},
		{session.File{Path: "templates/box.toml", Kind: templateKind}, "box is 3D"},
	} {
		s.m.panel.drop(fileCard{file: c.file}, api.Vec2{})
		assert.Contains(t, s.m.mistake.Get(), c.want)
	}
	assert.Empty(t, s.r.added)
}

func TestAddInTheMiddleOfTheView(t *testing.T) {
	s := newFloor(t, true)
	s.m.addEntity()
	assert.Equal(t, session.New{Place: session.InWorld{}}, s.r.added[0])
	s = newFloor(t, false)
	s.m.panel.shown.pan = api.Vec2{X: 1000}
	s.m.addEntity()
	assert.Equal(t, session.New{Place: session.OnScreen{At: api.Vec2{X: 1200, Y: 100}, View: scene.Matrix{A: 2, D: 2, X: 10}}}, s.r.added[0])
	s = newStage(t, nil)
	s.m.panel.clear()
	s.m.addEntity()
	assert.Equal(t, session.New{}, s.r.added[0], "without a picture there is no middle")
}

// The mouse drags a card, while the game keeps sending what is new.
func TestDragACardIntoTheScene(t *testing.T) {
	s := newFloor(t, false)
	card, target := "files/assets/hero.png", s.widget(sceneID)
	from, _ := s.ui.Bounds(card)
	to, _ := s.ui.Bounds(target.ID)
	s.ui.PointerDown(from.X+from.W/2, from.Y+from.H/2)
	s.ui.PointerMove(from.X+from.W/2+10, from.Y+from.H/2)
	s.m.tables.Set([]session.Table{{Name: api.SheetTable, Entries: []api.DataEntry{{Key: "walker"}}}})
	s.frame()
	s.ui.PointerMove(to.X+20, to.Y+30)
	s.ui.PointerUp(to.X+20, to.Y+30)
	s.frame()
	require.Len(t, s.r.added, 1)
	assert.Equal(t, api.Vec2{X: 40, Y: 60}, s.r.added[0].Place.(session.OnScreen).At)
}

func TestTheFilesPanel(t *testing.T) {
	s := newFloor(t, false)
	var played []string
	s.m.playSound = func(file string) error { played = append(played, file); return nil }
	s.m.browser.kind.Set(sheetKind)
	s.frame()
	assert.Equal(t, []string{"walker"}, names(s.m.browser.shown.Get()))
	s.m.browser.kind.Set(templateKind)
	s.frame()
	assert.Equal(t, []string{"tree"}, names(s.m.browser.shown.Get()))
	s.m.browser.kind.Set(api.FileSound)
	s.m.browser.folder.Set("assets/sounds")
	s.frame()
	s.press("files/assets/sounds/click.wav/play")
	assert.Equal(t, []string{"assets/sounds/click.wav"}, played)
	s.press("files-close")
	assert.False(t, s.m.filesOpen.Get())
	s.press("files-button")
	assert.True(t, s.m.filesOpen.Get())
}

func names(cards []fileCard) (all []string) {
	for _, c := range cards {
		all = append(all, c.name())
	}
	return all
}
