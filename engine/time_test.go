package engine

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func (h *hand) sets(id, name string, v api.Value) {
	h.t.Helper()
	require.NoError(h.t, h.g.Apply(scene.SetField{Entity: id, Component: 0, Field: name, Value: v}))
}

func number(f float64) api.Value { return api.Value{Kind: api.KindFloat, Float: f} }

func TestSpeed(t *testing.T) {
	h := newHand(t, touchable("game", "Clock", 50, 50), touchable("menu", "Clock", 100, 50), part(t, "above", "", &scene.Realtime{}))
	require.NoError(t, h.g.Entity("menu").SetParent(h.g.Entity("above")))
	updates := func(id string) int64 { return field(t, h.g, h.g.Entity(id), "Updates").Int }
	setTo := func(speed float64) {
		h.sets("menu", "Speed", number(speed))
		h.presses(100, 50)
		h.releases(100, 50)
		h.sets("game", "Updates", api.Value{Kind: api.KindInt})
		h.sets("menu", "Updates", api.Value{Kind: api.KindInt})
	}
	passes := func(steps int) {
		for range steps {
			h.g.step(0.1)
		}
	}

	setTo(0)
	passes(4)
	assert.EqualValues(t, 0, updates("game"))
	assert.EqualValues(t, 4, updates("menu"), "its parent is Realtime")

	setTo(2) // the click works in a pause
	h.sets("game", "Longest", number(0))
	passes(4)
	assert.EqualValues(t, 8, updates("game"))
	assert.EqualValues(t, 4, updates("menu"))
	assert.InDelta(t, 0.1, field(t, h.g, h.g.Entity("game"), "Longest").Float, 1e-9, "more updates, not longer ones")

	setTo(0.5)
	h.sets("game", "Longest", number(0))
	passes(4)
	assert.EqualValues(t, 4, updates("game"))
	assert.InDelta(t, 0.05, field(t, h.g, h.g.Entity("game"), "Longest").Float, 1e-9)

	setTo(1e9)
	assert.EqualValues(t, mostSpeed, h.g.speed)
	require.NoError(t, h.g.switchScene("other"))
	assert.Equal(t, 1.0, h.g.speed)
}

func TestTint(t *testing.T) {
	h := newHand(t, touchable("a", "Clock", 50, 50), part(t, "child", "a", panel(10, 10)))
	h.sets("a", "Fade", api.Value{Kind: api.KindBool, Bool: true})
	h.g.step(0.5)
	e, _ := h.g.forScripts(h.g.Entity("a"))
	assert.InDelta(t, 0.5, e.Tint().A, 0.01)
	h.g.Entity("child").Transform.Tint = "#ff0000"
	tint := tintOf(h.g.Entity("child"))
	assert.InDelta(t, 0.5, tint.A(), 0.01, "the parent's counts")
	assert.InDelta(t, 0.5, tint.R(), 0.01, "as Ebitengine wants it: multiplied with A")
	assert.Zero(t, tint.G())
	e.SetTint(api.Color{R: 1, G: 1, B: 1, A: 1})
	assert.Empty(t, h.g.Entity("a").Transform.Tint, "white needs no place in the file")
	assert.Equal(t, ebiten.ColorScale{}, tintOf(h.g.Entity("a")))

	err := h.g.Apply(scene.SetField{Entity: "a", Component: scene.TransformIndex, Field: "Tint", Value: textValue("red")})
	assert.ErrorContains(t, err, "tint: a color must look like")
}

// What a script has started must have an end before the state is taken.
func TestSaveSettles(t *testing.T) {
	h := newHand(t, touchable("a", "Clock", 50, 50))
	h.sets("a", "Fade", api.Value{Kind: api.KindBool, Bool: true})
	h.g.step(0.5)
	h.g.speed = 0
	h.g.sounds.setVolume(0.5, 0)
	state, err := h.g.Save()
	require.NoError(t, err)
	require.NoError(t, h.g.Load(state))
	assert.Equal(t, "#ffffff00", h.g.Entity("a").Transform.Tint)
	assert.Zero(t, h.g.speed)
	assert.Equal(t, 0.5, h.g.sounds.soundVolume)
	assert.Zero(t, h.g.sounds.musicVolume)

	state.Settings = nil
	require.NoError(t, h.g.Load(state))
	assert.Equal(t, 1.0, h.g.speed)
}
