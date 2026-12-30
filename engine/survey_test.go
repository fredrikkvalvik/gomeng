package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// near checks a field of the Surveyor that is a Vec2.
func (h *hand) near(name string, x, y float64) {
	h.t.Helper()
	v := field(h.t, h.g, h.g.Entity("surveyor"), name)
	var at api.Vec2
	require.NoError(h.t, value.Into(v, &at))
	assert.InDelta(h.t, x, at.X, 1e-9, name)
	assert.InDelta(h.t, y, at.Y, 1e-9, name)
}

// newSurveyor starts a game of 320 by 180 pixels with 16 to a unit. A card is in
// a hand that is fixed to the screen, and a goblin is on a map in the world.
func newSurveyor(t *testing.T) *hand {
	at := func(data scene.EntityData, x, y float64) scene.EntityData {
		data.Transform.Position = api.Vec2{X: x, Y: y}
		return data
	}
	camera := scene.EntityData{ID: "camera", Name: "camera", Transform: scene.NewTransform(), Components: []scene.ComponentData{{Type: "Camera"}}}
	fixed := scene.EntityData{ID: "hand", Name: "hand", Transform: scene.NewTransform(), Components: []scene.ComponentData{{Type: "Fixed"}}}
	h := newHand(t,
		withScript(part(t, "surveyor", "", panel(40, 6), &scene.Music{Volume: 0.5}), "Surveyor"),
		at(camera, 10, 5.625), at(fixed, 160, 160), part(t, "card", "hand"),
		at(part(t, "map", ""), 1, 2), part(t, "goblin", "map"))
	before := h.g.settings
	t.Cleanup(func() { h.g.settings = before })
	h.g.settings.Width, h.g.settings.Height, h.g.settings.UnitPixels = 320, 180, 16
	h.sets("surveyor", "Width", number(-1))
	return h
}

func (h *hand) converts(from, to string, x, y float64) bool {
	h.t.Helper()
	h.sets("surveyor", "From", entityValue(from))
	h.sets("surveyor", "To", entityValue(to))
	at, err := value.Of(api.Vec2{X: x, Y: y})
	require.NoError(h.t, err)
	h.sets("surveyor", "At", at)
	h.g.step(0.1)
	require.Empty(h.t, h.g.ScriptProblem())
	return field(h.t, h.g, h.g.Entity("surveyor"), "Found").Bool
}

func TestConvert(t *testing.T) {
	h := newSurveyor(t)
	assert.True(t, h.converts("card", "goblin", 0, -64))
	h.near("Place", 9, 4) // 160, 96 on the screen is 10, 6 in the scene

	h.g.Entity("camera").Transform.Position = api.Vec2{X: 13, Y: 5.625}
	h.converts("card", "goblin", 0, -64)
	h.near("Place", 12, 4)
	h.converts("goblin", "card", 12, 4)
	h.near("Place", 0, -64)
	h.converts("goblin", "map", 1, 1)
	h.near("Place", 2, 3)

	parent := &h.g.Entity("map").Transform
	parent.Rotation, parent.Scale = 90, api.Vec2{X: 2, Y: 1}
	h.converts("goblin", "map", 1, 0)
	h.near("Place", 1, 4)

	assert.False(t, h.converts("goblin", "nobody", 1, 1))
	assert.False(t, h.converts("nobody", "goblin", 1, 1))
	parent.Scale = api.Vec2{}
	assert.False(t, h.converts("card", "goblin", 1, 1), "the map is flat")
	assert.True(t, h.converts("goblin", "card", 1, 1), "but it is somewhere")
}

func TestView(t *testing.T) {
	h := newSurveyor(t)
	h.g.step(0.1)
	h.near("Center", 10, 5.625)
	h.near("Size", 20, 11.25)
	assert.Zero(t, field(t, h.g, h.g.Entity("surveyor"), "Pixel").Float, "nothing has to be on whole pixels")

	h.g.settings.SmallScreen = true
	h.g.step(0.1)
	assert.Equal(t, 1./16, field(t, h.g, h.g.Entity("surveyor"), "Pixel").Float)

	h.g.Entity("camera").Transform.Position = api.Vec2{X: -3, Y: 4}
	scene.ComponentsOf[scene.Camera](h.g.Entity("camera"))[0].Zoom = 2
	h.g.step(0.1)
	h.near("Center", -3, 4)
	h.near("Size", 10, 5.625)
	assert.Equal(t, 1./32, field(t, h.g, h.g.Entity("surveyor"), "Pixel").Float)

	h.g.destroy("camera")
	h.g.step(0.1)
	h.near("Center", 10, 5.625)
}

func TestSetPanel(t *testing.T) {
	h := newSurveyor(t)
	logs := logged(t)
	bar := part(t, "fill", "surveyor", panel(40, 4), &scene.Anchor{Side: "left"})
	require.NoError(t, h.g.Apply(atTheEnd(h.g.current.scene, []scene.EntityData{bar})))
	assert.Equal(t, 0.0, h.places("fill")[0].X)
	h.sets("surveyor", "Width", number(60))
	h.g.step(0.1)
	h.near("Shown", 60, 6)
	assert.Equal(t, -10./16, h.places("fill")[0].X, "what is anchored to it moves along")
	h.g.step(0.1)
	assert.True(t, h.g.arranged, "nothing has changed, so there is nothing to lay out")
	h.sets("surveyor", "Width", number(0))
	h.g.step(0.1)
	h.near("Shown", 0, 6)
	assert.Empty(t, logs.String())

	h.sets("surveyor", "Width", number(-5))
	h.g.step(0.1)
	h.near("Shown", 0, 6)
	assert.Contains(t, logs.String(), "panel not changed")
}

func TestSetMusic(t *testing.T) {
	h := newSurveyor(t)
	logs := logged(t)
	tune := silence(t, "tune.wav", 1)
	h.sets("surveyor", "Tune", textValue(tune))
	h.g.step(0.1)
	h.g.arrange()
	require.NotNil(t, h.g.music)
	assert.Equal(t, scene.Music{File: api.RefTo[api.SoundRef](tune), Volume: 0.5}, *h.g.music)
	h.sets("surveyor", "Tune", textValue("missing.ogg"))
	h.g.step(0.1)
	assert.Equal(t, tune, h.g.music.File.String())
	assert.Contains(t, logs.String(), "music not changed")
}
