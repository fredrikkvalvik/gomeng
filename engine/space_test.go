package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func in3D(x, y, z float64) *scene.Transform3D {
	return &scene.Transform3D{Position: api.Vec3{X: x, Y: y, Z: z}, Scale: api.Vec3{X: 1, Y: 1, Z: 1}}
}

func TestScriptMovesIn3D(t *testing.T) {
	logs := logged(t)
	h := newHand(t, withScript(part(t, "climber", "", in3D(1, 2, 3)), "Climber"))
	step, err := value.Of(api.Vec3{Y: 0.5})
	require.NoError(t, err)
	h.sets("climber", "Step", step)
	h.moves(0, 0)
	h.moves(0, 0)
	e := h.g.Entity("climber")
	place := scene.ComponentsOf[scene.Transform3D](e)[0]
	assert.Equal(t, api.Vec3{X: 1, Y: 3, Z: 3}, place.Position)
	assert.Equal(t, api.Vec3{Y: 90}, place.Rotation)
	assert.Equal(t, scene.NewTransform(), e.Transform, "2D does not count")
	var steps []api.Vec3
	h.seen("climber", "Steps", &steps)
	assert.Equal(t, []api.Vec3{{X: 1, Y: 2.5, Z: 3}, {X: 1, Y: 3, Z: 3}}, steps)
	assert.Equal(t, 1, strings.Count(logs.String(), "turns or scales"), logs.String())
	assert.Equal(t, 1, strings.Count(logs.String(), "moves an entity"))
}

// tell lets an Explorer do something and returns what it heard.
func (h *hand) asks(id, what string) []string {
	h.t.Helper()
	h.sets(id, "Ask", textValue(what))
	h.sets(id, "Crate", textValue("crate"))
	h.sets(id, "Enemy", textValue("enemy"))
	h.g.step(1. / 60)
	return h.heard(id)
}

func explorer(t *testing.T, id string, place *scene.Transform3D, more ...any) scene.EntityData {
	return withScript(part(t, id, "", append([]any{place}, more...)...), "Explorer")
}

func TestMouseIn3D(t *testing.T) {
	// On this screen, a metre is 10 pixels, and the origin is at 100, 50.
	h := newRoom(t,
		explorer(t, "back", in3D(0, 0, -3), boxOfSize(6, "#ffffff"), &scene.Area{}),
		explorer(t, "front", in3D(0, 0, 3), boxOfSize(2, "#ffffff"), &scene.Area{}),
		part(t, "glass", "", in3D(0, 0, 8), boxOfSize(2, "#ffffff")),
		explorer(t, "sign", in3D(5, 0, 0), panel(20, 20), &scene.Area{Size: api.Vec2{X: 10, Y: 10}}),
		placed(withScript(part(t, "badge", "sign", panel(4, 4), &scene.Area{}), "Feeler"), 0.2, 0.2),
	)
	h.moves(105, 45)
	h.moves(105, 45)
	assert.Equal(t, []string{"entered {0.5 -0.5} {0.5 0.5 4}"}, h.heard("front"), "the glass has no Area")
	assert.Empty(t, h.heard("back"))
	h.moves(120, 50)
	h.moves(120, 50)
	assert.Equal(t, []string{"entered {2 0} {2 0 0}"}, h.heard("back"))
	h.moves(152, 52)
	h.moves(152, 52)
	assert.Equal(t, []string{"entered {0.2 0.2}"}, h.heard("badge"), "it is on top of the sign")
	h.presses(147, 50)
	h.releases(147, 50)
	h.moves(0, 0)
	assert.Equal(t, []string{"entered {-0.3 0} {4.7 0 0}", "clicked {-0.3 0} {4.7 0 0}"}, h.heard("sign"))
	h.moves(158, 50)
	h.moves(158, 50)
	assert.Empty(t, h.heard("sign"), "its Area is smaller")

	add(t, h.g, placed(withScript(part(t, "over", "", &scene.Area{Size: api.Vec2{X: 20, Y: 20}}), "Feeler"), 10, 5))
	h.moves(105, 45)
	h.moves(105, 45)
	assert.Empty(t, h.heard("front"), "2D is on top")
	assert.Len(t, h.heard("over"), 1)
	h.g.Entity("over").Transform.Hidden = true
	h.g.Entity("back").Transform.Layer = 1
	h.moves(106, 45)
	h.moves(106, 45)
	assert.Equal(t, []string{"entered {0.6 -0.5} {0.6 0.5 0}"}, h.heard("back"), "a higher layer is drawn over the others")
	assert.Equal(t, "back", h.g.At(api.Vec2{X: 105, Y: 45}, nil).ID())
}

func TestDragIn3D(t *testing.T) {
	h := newRoom(t,
		explorer(t, "field", in3D(-5, 0, 0), boxOfSize(2, "#ffffff"), &scene.Area{}),
		explorer(t, "stone", in3D(0, 0, 0), boxOfSize(2, "#ffffff"), &scene.Area{}),
	)
	// From the side: as far away as it was taken.
	h.presses(100, 50)
	h.moves(110, 40)
	h.moves(50, 50)
	h.releases(50, 50)
	h.moves(50, 50)
	assert.Equal(t, []string{
		"entered {0 0} {0 0 1}", "started {0 0 1}", "dragged {1 1 1} by {1 -1} over ", "dragged {-5 0 1} by {-6 1} over field", "ended {-5 0 1} over field",
	}, h.heard("stone"))
	assert.Equal(t, []string{"got stone at {-5 0 1}", "entered {0 0} {-5 0 1}"}, h.heard("field"))

	// From above, with perspective: on the height at which it was taken, up to the sky.
	eye := h.g.Entity("eye")
	place, camera := scene.ComponentsOf[scene.Transform3D](eye)[0], scene.ComponentsOf[scene.Camera3D](eye)[0]
	place.Position = api.Vec3{Y: 10, Z: 10}
	place.LookAt(api.Vec3{})
	camera.Angle, camera.Far = 90, 100
	h.presses(100, 50)
	h.moves(100, 0) // level with the ground
	h.moves(100, 100)
	h.g.Entity("eye").Transform.Hidden = true
	h.releases(100, 90)
	h.moves(100, 90)
	heard := h.heard("stone")
	require.Len(t, heard, 6, "%v", heard)
	assert.Contains(t, heard[2], "dragged {0 1 1}", "it is still where it was")
	assert.Contains(t, heard[3], "dragged {0 1 10}")
	assert.Equal(t, "ended {0 1 9} over ", heard[5], "the end arrives without a camera too")
}

func TestMouseThroughAView3D(t *testing.T) {
	h := newRoom(t,
		explorer(t, "box", in3D(30, 0, 0), boxOfSize(2, "#ffffff"), &scene.Area{}),
		part(t, "side", "", in3D(30, 0, 20), &scene.Camera3D{Height: 4, Far: 50}),
		placed(part(t, "view", "", &scene.View3D{Size: api.Vec2{X: 40, Y: 40}, Pixels: 4}), 17, 3),
	)
	h.presses(175, 30)
	h.moves(175, 35)
	h.releases(60, 30) // beside the picture
	h.moves(60, 30)
	assert.Equal(t, []string{
		"entered {0.5 0} {30.5 0 1}", "started {30.5 0 1}", "dragged {30.5 -0.5 1} by {0 0.5} over ",
		"dragged {19 0 1} by {-11.5 -0.5} over ", "ended {19 0 1} over ",
	}, h.heard("box"))
}

func TestScriptsLookAround(t *testing.T) {
	h := newRoom(t,
		explorer(t, "eyes", in3D(1, 2, 0), &scene.Shape{Form: api.FormBox, Size: api.Vec3{X: 1, Y: 2, Z: 4}, Color: "#ffffff"}),
		part(t, "wall", "", in3D(1, 2, -5), panel(20, 20)),
		part(t, "ghost", "", in3D(1, 2, 5), panel(20, 20)),
	)
	h.g.Entity("ghost").Transform.Hidden = true
	scene.ComponentsOf[scene.Transform3D](h.g.Entity("eyes"))[0].Scale.X = 3
	h.moves(110, 30)
	assert.Equal(t, []string{
		"mouse {0 0} {0 0 -1}", "screen {110 30} true", "ray {1 2 70} true",
		"hit eyes {1 2 2} 68", "hit wall {1 2 -5} 75", "down 1", "there eyes", "there wall",
		"covers {-0.5 1 -2} {2.5 3 2}",
	}, h.asks("eyes", "look"))
	h.g.Entity("eye").Transform.Hidden = true
	assert.Equal(t, []string{
		"mouse {0 0} {0 0 0}", "screen {0 0} false", "ray {0 0 0} false", "down 1", "covers {-0.5 1 -2} {2.5 3 2}",
	}, h.asks("eyes", "look"))
}

func TestSpawnIn3D(t *testing.T) {
	logs := logged(t)
	h := newRoom(t, explorer(t, "maker", in3D(5, 0, 0)))
	assert.Equal(t, []string{"made true", "under true", "wrong  "}, h.asks("maker", "spawn"))
	assert.Contains(t, logs.String(), "the template crate is 3D")
	assert.Contains(t, logs.String(), "the template enemy has no Transform3D")
	var places []api.Vec3
	for _, e := range h.g.entities() {
		if e.Name == "Crate" {
			places = append(places, e.World3D().Origin())
			assert.Equal(t, 2., scene.ComponentsOf[scene.Transform3D](e)[0].Scale.X, "the rest is that of the template")
		}
	}
	assert.Equal(t, []api.Vec3{{X: 1, Y: 2, Z: 3}, {X: 6}}, places)
}

func TestConvertIn3D(t *testing.T) {
	h := newRoom(t,
		part(t, "card", "", in3D(2, 1, 0)),
		placed(part(t, "spot", "card"), 1, 1),
		placed(part(t, "mark", "spot"), 0.5, 0),
		part(t, "hud", "", &scene.Fixed{}),
		part(t, "inner", "card", in3D(1, 0, 0)),
	)
	same := func(want api.Vec2, position api.Vec2, from, to string) {
		t.Helper()
		got, ok := h.g.convert(position, h.g.Entity(from), h.g.Entity(to))
		assert.True(t, ok)
		assert.InDelta(t, want.X, got.X, 1e-9)
		assert.InDelta(t, want.Y, got.Y, 1e-9)
	}
	same(api.Vec2{X: 1.5, Y: 1}, api.Vec2{X: 0.5}, "mark", "spot")
	same(api.Vec2{X: 135, Y: 50}, api.Vec2{X: 0.5}, "mark", "hud")
	same(api.Vec2{X: 0.5}, api.Vec2{X: 135, Y: 50}, "hud", "mark")
	same(api.Vec2{X: 0.5}, api.Vec2{X: 1.5}, "card", "inner")
	card := scene.ComponentsOf[scene.Transform3D](h.g.Entity("card"))[0]
	card.Rotation.Y = 90
	_, ok := h.g.convert(api.Vec2{}, h.g.Entity("hud"), h.g.Entity("spot"))
	assert.False(t, ok, "it is seen from its side")
	got, ok := h.g.convert3D(api.Vec3{X: 1}, "inner", "")
	assert.True(t, ok)
	assert.InDelta(t, 0, got.Sub(api.Vec3{X: 2, Y: 1, Z: -1}).Length(), 1e-9)
	got, ok = h.g.convert3D(got, "", "inner")
	assert.True(t, ok)
	assert.InDelta(t, 0, got.Sub(api.Vec3{X: 1}).Length(), 1e-9)
	_, ok = h.g.convert3D(got, "", "nobody")
	assert.False(t, ok)
}
