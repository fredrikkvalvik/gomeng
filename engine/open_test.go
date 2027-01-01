package engine

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// These are about what a game needs to make its own parts: components by type,
// the family and the corners of an entity, and what the mouse does.

// plays lets one update pass with the pointer at a place and with some keys down.
func (h *hand) plays(x, y, scrolled float64, keys ...api.Key) {
	now := typing{held: map[api.Key]bool{}, scrolled: api.Vec2{Y: scrolled}}
	for _, key := range keys {
		now.held[key] = true
		if !h.g.keys[key] {
			now.pressed = append(now.pressed, key)
		}
	}
	h.g.play(1./60, pointing{at: api.Vec2{X: x, Y: y}, outside: x < 0}, now)
}

func (h *hand) seen(id api.EntityID, name api.FieldName, target any) {
	h.t.Helper()
	require.NoError(h.t, value.Into(field(h.t, h.g, h.g.Entity(id), name), target))
}

func TestOwnButton(t *testing.T) {
	h := newHand(t, withScript(part(t, "switch", "", panel(20, 20)), "Switch"))
	h.g.Entity("switch").Transform.Position = api.Vec2{X: 50, Y: 50}
	presses := func() (n int) { h.seen("switch", "Presses", &n); return n }
	look := func() api.HexColor { return scene.ComponentsOf[scene.Panel](h.g.Entity("switch"))[0].Color }
	h.plays(50, 50, 0)
	assert.EqualValues(t, "#ffffff", look(), "the mouse is on it")
	h.plays(50, 50, 0, script.MouseRight)
	h.plays(50, 50, 0)
	assert.Zero(t, presses(), "that was the other button")
	h.plays(50, 50, 0, script.MouseLeft)
	h.plays(50, 50, 0)
	assert.Equal(t, 1, presses())
	h.plays(50, 50, 0, script.MouseLeft)
	h.plays(90, 50, 0, script.MouseLeft)
	h.plays(90, 50, 0)
	assert.Equal(t, 1, presses(), "it was released somewhere else")
	assert.EqualValues(t, "#000000", look())
	assert.Empty(t, h.g.ScriptProblem())
}

func TestOwnRow(t *testing.T) {
	h := newHand(t,
		withScript(part(t, "line", ""), "Line"), part(t, "a", "line", panel(10, 10)), part(t, "in", "a", panel(99, 99)),
		part(t, "b", "line", &scene.Text{Text: "Words", Size: 10, Align: api.TextLeft}), part(t, "c", "line", panel(20, 6)))
	h.sets("line", "Gap", number(2))
	h.g.Entity("c").Transform.Scale = api.Vec2{X: 2, Y: 1}
	h.g.step(0.1)
	require.Empty(t, h.g.ScriptProblem())
	at := h.places("a", "b", "c", "in")
	words := h.g.Areas(h.g.Entity("b"))[0]
	assert.Equal(t, api.Vec2{X: 5, Y: 5}, at[0])
	assert.Equal(t, 12-words.Min.X, at[1].X, "a text to the right of its position")
	assert.InDelta(t, 12+words.Max.X-words.Min.X+2+20, at[2].X, 1e-9, "twice as wide")
	assert.Zero(t, at[3], "it is not a child of the line")
}

func TestCoversInUnits(t *testing.T) {
	h := newSurveyor(t)
	covers := func(id api.EntityID) []api.Vec2 {
		e, _ := h.g.forScripts(h.g.Entity(id))
		first, last := e.Covers()
		return []api.Vec2{first, last}
	}
	add(t, h.g, part(t, "wall", "map", panel(32, 16)))
	add(t, h.g, part(t, "label", "hand", panel(32, 16)))
	h.g.Entity("wall").Transform.Position = api.Vec2{X: 3, Y: 1}
	assert.Equal(t, []api.Vec2{{X: 2, Y: 0.5}, {X: 4, Y: 1.5}}, covers("wall"))
	assert.Equal(t, []api.Vec2{{X: -16, Y: -8}, {X: 16, Y: 8}}, covers("label"), "it is in pixels on the screen")
	assert.Equal(t, []api.Vec2{{X: 1, Y: 2}, {X: 1, Y: 2}}, covers("map"), "it shows nothing")
}

func TestPointer(t *testing.T) {
	h := newHand(t, part(t, "house", ""), withScript(part(t, "looker", "house"), "Looker"), touchable("low", "Feeler", 50, 50), part(t, "high", "", panel(20, 20)))
	h.g.Entity("house").Transform.Position = api.Vec2{X: 10, Y: 20}
	h.g.Entity("high").Transform.Position = api.Vec2{X: 55, Y: 50}
	var at api.Vec2
	var inside bool
	var over, above api.EntityRef
	var there []api.EntityRef
	var keys []string
	var scrolled float64
	look := func() {
		t.Helper()
		require.Empty(t, h.g.ScriptProblem())
		for name, target := range map[api.FieldName]any{"Mouse": &at, "Inside": &inside, "Over": &over, "Above": &above, "There": &there, "Keys": &keys, "Scrolled": &scrolled} {
			h.seen("looker", name, target)
		}
	}
	h.plays(50, 50, 3, script.MouseLeft, "A")
	look()
	assert.Equal(t, api.Vec2{X: 40, Y: 30}, at, "as its parent sees it")
	assert.True(t, inside)
	assert.Equal(t, entityRef("low"), over, "the other one has no Area")
	assert.Equal(t, []api.EntityRef{entityRef("high"), entityRef("low")}, there)
	assert.Equal(t, entityRef("house"), above)
	assert.ElementsMatch(t, []string{"MouseLeft", "A"}, keys)
	assert.Equal(t, 3., scrolled)

	h.plays(-5, 50, 0)
	look()
	assert.False(t, inside)
	assert.Empty(t, over)

	add(t, h.g, part(t, "window", "", panel(200, 100), &scene.Window{}))
	add(t, h.g, withScript(part(t, "inner", "window"), "Looker"))
	h.plays(50, 50, 3, script.MouseLeft)
	h.plays(50, 50, 3, script.MouseLeft)
	look()
	assert.Equal(t, api.Vec2{X: 40, Y: 30}, at)
	assert.Empty(t, over)
	assert.Len(t, keys, 2, "a Window keeps the buttons")
	assert.Equal(t, 3., scrolled, "and the wheel")
	h.seen("inner", "Scrolled", &scrolled)
	assert.Equal(t, 6., scrolled)
}

func TestSet(t *testing.T) {
	logs := logged(t)
	h := newHand(t, withScript(part(t, "looker", "", &scene.Text{Text: "Hi", Align: api.TextLeft}, &scene.Anchor{Side: "left"}), "Looker"))
	add(t, h.g, withScript(scene.EntityData{ID: "camera", Name: "camera", Transform: scene.NewTransform(), Components: []scene.ComponentData{{Type: "Camera"}}}, "Looker"))
	left := h.places("looker")[0]
	h.sets("looker", "Side", textValue("right"))
	h.sets("looker", "Color", textValue("#ff0000"))
	h.sets("camera", "Zoom", number(2))
	h.g.step(0.1)
	assert.Greater(t, h.places("looker")[0].X, left.X)
	assert.EqualValues(t, "#ff0000", scene.ComponentsOf[scene.Text](h.g.Entity("looker"))[0].Color)
	assert.Equal(t, 2., scene.ComponentsOf[scene.Camera](h.g.Entity("camera"))[0].Zoom)
	h.g.step(0.1)
	assert.True(t, h.g.arranged, "nothing has changed, so there is nothing to lay out")
	assert.Empty(t, logs.String())

	h.sets("looker", "Side", textValue("nowhere"))
	h.g.step(0.1)
	assert.Equal(t, api.SideRight, scene.ComponentsOf[scene.Anchor](h.g.Entity("looker"))[0].Side)
	assert.Contains(t, logs.String(), "anchor not changed")

	e, _ := h.g.forScripts(h.g.Entity("camera"))
	script.Set(e, script.Camera{Zoom: math.NaN()})
	script.Set(e, script.Panel{})
	assert.Equal(t, 2., scene.ComponentsOf[scene.Camera](h.g.Entity("camera"))[0].Zoom)
	assert.Contains(t, logs.String(), "camera not changed")
	assert.Contains(t, logs.String(), "api.Panel of an entity that has none")
	_, ok := script.Get[script.Panel](e)
	assert.False(t, ok)
	type own struct{ N int }
	_, ok = script.Get[own](e)
	assert.False(t, ok, "a game's own type is not a component")
}
