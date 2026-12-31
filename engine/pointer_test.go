package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// touchable describes an entity of 20 by 20 with an Area and a script.
func touchable(id, script string, x, y float64) scene.EntityData {
	data := scene.EntityData{ID: scene.EntityID(id), Name: id, Transform: scene.NewTransform(), Components: []scene.ComponentData{
		{Type: "Script", Fields: []api.Field{{Name: "Name", Value: textValue(script)}}},
		{Type: "Area", Fields: []api.Field{{Name: "Size", Value: api.Value{Kind: api.KindList, List: []api.Value{
			{Kind: api.KindFloat, Float: 20}, {Kind: api.KindFloat, Float: 20},
		}}}}},
	}}
	data.Transform.Position = api.Vec2{X: x, Y: y}
	return data
}

// hand is a pointer in a test.
type hand struct {
	t    *testing.T
	g    *game
	down bool
}

// moves lets one update pass with the pointer at a point on the screen.
func (h *hand) moves(x, y float64) {
	h.g.point(pointing{at: api.Vec2{X: x, Y: y}, down: h.down})
	h.g.step(1. / 60)
}

func (h *hand) presses(x, y float64) {
	h.down = true
	h.g.point(pointing{at: api.Vec2{X: x, Y: y}, pressed: true, down: true})
	h.g.step(1. / 60)
}

func (h *hand) releases(x, y float64) {
	h.down = false
	h.moves(x, y)
}

// heard returns what a Feeler has written down since the last time.
func (h *hand) heard(id string) (lines []string) {
	h.t.Helper()
	for _, v := range field(h.t, h.g, h.g.Entity(id), "Heard").List {
		lines = append(lines, v.String)
	}
	_, err := h.g.setScriptField(h.g.worldOf(id), scene.SetField{Entity: scene.EntityID(id), Field: "Heard", Value: api.Value{Kind: api.KindList}})
	require.NoError(h.t, err)
	return lines
}

func (h *hand) clicks(id string) int64 {
	h.t.Helper()
	return field(h.t, h.g, h.g.Entity(id), "Clicks").Int
}

func newHand(t *testing.T, entities ...scene.EntityData) *hand {
	g := newSmall(t, "")
	for _, data := range entities {
		add(t, g, data)
	}
	return &hand{t: t, g: g}
}

func TestHoverAndClick(t *testing.T) {
	h := newHand(t, touchable("a", "Feeler", 50, 50), touchable("b", "Feeler", 65, 50))
	h.moves(45, 50)
	h.moves(46, 50)
	assert.Equal(t, []string{"entered {45 50}"}, h.heard("a"))
	h.moves(58, 50)
	assert.Equal(t, []string{"left"}, h.heard("a"), "the other is on top here")
	assert.Equal(t, []string{"entered {58 50}"}, h.heard("b"))
	h.presses(58, 50)
	h.moves(60, 50)
	assert.Empty(t, h.heard("b"), "nothing has been decided yet")
	h.releases(60, 50)
	assert.Equal(t, []string{"clicked {60 50}"}, h.heard("b"), "a shaky click is a click")
	assert.Empty(t, h.heard("a"), "the click does not go through")

	h.g.point(pointing{at: api.Vec2{X: 60, Y: 50}, pressed: true})
	h.g.step(1. / 60)
	assert.Equal(t, []string{"clicked {60 50}"}, h.heard("b"), "pressed and released within one update")

	h.g.point(pointing{at: api.Vec2{X: 60, Y: 50}, outside: true})
	h.g.step(1. / 60)
	assert.Equal(t, []string{"left"}, h.heard("b"))
}

func TestAWindowBlocksWhatIsBehindIt(t *testing.T) {
	window := touchable("window", "Counter", 50, 50) // its script knows nothing of the pointer
	text := scene.EntityData{ID: "words", Name: "words", Transform: scene.NewTransform(), Components: []scene.ComponentData{{Type: "Text"}}}
	text.Transform.Position = api.Vec2{X: 50, Y: 50}
	h := newHand(t, window, touchable("behind", "Button", 50, 50), text)
	click := func() {
		h.presses(50, 50)
		h.releases(50, 50)
	}
	click()
	assert.EqualValues(t, 1, h.clicks("behind"), "the button is on top, and text lets the pointer through")
	h.g.Entity("window").Transform.Layer = 1
	click()
	assert.EqualValues(t, 1, h.clicks("behind"), "the window is on top")
	child := touchable("inside", "Button", 0, 0)
	child.Parent = "window"
	add(t, h.g, child)
	click()
	assert.EqualValues(t, 1, h.clicks("inside"))
}

func TestAButtonIsNotDragged(t *testing.T) {
	h := newHand(t, touchable("a", "Button", 50, 50))
	h.presses(45, 50)
	h.moves(55, 50)
	h.releases(55, 50)
	assert.EqualValues(t, 1, h.clicks("a"))
	h.presses(45, 50)
	h.releases(80, 50)
	assert.EqualValues(t, 1, h.clicks("a"), "released beside it")
	h.presses(80, 50)
	h.releases(45, 50)
	assert.EqualValues(t, 1, h.clicks("a"), "pressed beside it")
}

func TestDragAndDrop(t *testing.T) {
	child := touchable("child", "Button", 5, 0)
	child.Parent = "a"
	h := newHand(t, touchable("field", "Feeler", 100, 50), touchable("a", "Feeler", 50, 50), child)
	h.presses(42, 50)
	h.heard("a")
	h.moves(48, 50)
	assert.Equal(t, []string{"started {42 50}", "dragged {48 50} by {6 0} over "}, h.heard("a"))
	h.g.Entity("a").Transform.Position = api.Vec2{X: 100, Y: 50} // as its script would do
	h.moves(98, 50)
	assert.Equal(t, []string{"dragged {98 50} by {50 0} over field"}, h.heard("a"), "it and its children do not count")
	assert.Empty(t, h.heard("field"), "the one that is dragged gets everything")
	h.moves(98, 50)
	assert.Empty(t, h.heard("a"), "the pointer did not move")
	h.releases(99, 50)
	assert.Equal(t, []string{"dragged {99 50} by {1 0} over field", "ended {99 50} over field"}, h.heard("a"))
	assert.Equal(t, []string{"got a at {99 50}"}, h.heard("field"))
}

func TestAnEntityDisappearsDuringADrag(t *testing.T) {
	logs := logged(t)
	h := newHand(t, touchable("field", "Feeler", 100, 50), touchable("a", "Feeler", 50, 50))
	h.presses(50, 50)
	h.moves(60, 50)
	h.g.destroy("a")
	h.moves(100, 50)
	h.releases(100, 50)
	assert.Equal(t, []string{"entered {100 50}"}, h.heard("field"), "nothing was dropped on it")

	h.presses(100, 50)
	require.NoError(t, h.g.switchScene(api.RefTo[api.SceneRef]("other")))
	h.moves(120, 50)
	h.releases(120, 50)
	assert.Empty(t, logs.String())
}

func TestPointerThroughACamera(t *testing.T) {
	camera := scene.EntityData{ID: "camera", Name: "Camera", Transform: scene.NewTransform(), Components: []scene.ComponentData{
		{Type: "Camera", Fields: []api.Field{{Name: "Zoom", Value: api.Value{Kind: api.KindFloat, Float: 2}}}},
	}}
	camera.Transform.Position = api.Vec2{X: 1000, Y: 500}
	fixed := touchable("fixed", "Feeler", 20, 20)
	fixed.Components = append(fixed.Components, scene.ComponentData{Type: "Fixed"})
	turned := touchable("turned", "Counter", 1000, 500)
	turned.Transform.Rotation = 90
	inside := touchable("inside", "Feeler", 30, 0) // below the middle of the screen
	inside.Parent = "turned"
	h := newHand(t, camera, touchable("world", "Feeler", 1030, 500), fixed, turned, inside)
	h.moves(160, 50) // the middle of the screen is at 100, 50
	assert.Equal(t, []string{"entered {1030 500}"}, h.heard("world"))
	h.presses(160, 50)
	h.moves(170, 50)
	assert.Equal(t, []string{"started {1030 500}", "dragged {1035 500} by {5 0} over "}, h.heard("world"))
	h.releases(170, 50)
	h.moves(20, 20)
	assert.Equal(t, []string{"entered {20 20}"}, h.heard("fixed"))
	assert.Equal(t, "inside", h.g.target(api.Vec2{X: 100, Y: 105}, nil).id())
	h.presses(100, 100)
	h.moves(100, 106)
	assert.Contains(t, h.heard("inside"), "dragged {28 0} by {3 0} over ", "relative to its parent")
}
