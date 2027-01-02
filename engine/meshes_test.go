package engine

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// showsBox lets an entity with a MeshShape show a box around it, as a script would.
func (h *hand) showsBox(id api.EntityID, size float64, color api.Color) {
	m := api.NewMesh()
	m.Box(api.Vec3{}, api.Vec3{X: size, Y: size, Z: size}, color)
	*scene.ComponentsOf[scene.MeshShape](h.g.Entity(id))[0] = m.Shape()
}

func TestAMeshLooksLikeAShape(t *testing.T) {
	sun, tilted := in3D(0, 0, 0), in3D(0, 0, 0)
	sun.Rotation, tilted.Rotation = api.Vec3{X: -50, Y: 20}, api.Vec3{X: 20, Y: 30}
	h := newRoom(t,
		part(t, "sun", "", sun, &scene.Light{Color: "#ffffff", Strength: 0.7, Shadows: true, Reach: 40}),
		part(t, "wall", "", in3D(0, 0, -3), &scene.Shape{Form: api.FormBox, Size: api.Vec3{X: 20, Y: 10, Z: 1}, Color: "#ffffff"}),
		part(t, "shape", "", tilted, boxOfSize(3, "#ff0000")),
		part(t, "mesh", "", tilted, &scene.MeshShape{}),
	)
	scene.ComponentsOf[scene.Surroundings](h.g.Entity("around"))[0].Light = "#404040"
	shape := h.pixels()
	h.g.Entity("shape").Transform.Hidden = true
	nothing := h.pixels()
	h.showsBox("mesh", 3, api.Color{R: 1, A: 1})
	mesh := h.pixels()
	onBox, inShadow := 0, 0
	for x := -9.75; x < 10; x += 0.5 {
		for y := -4.75; y < 5; y += 0.5 {
			assert.Equal(t, shape(x, y), mesh(x, y), "at %v, %v", x, y)
			if was, is := nothing(x, y), mesh(x, y); is.G == 0 {
				onBox++
			} else if is.G < was.G {
				inShadow++
			}
		}
	}
	assert.Greater(t, onBox, 20)
	assert.Greater(t, inShadow, 20)
}

func TestAMeshCanBeSeenThrough(t *testing.T) {
	h := newRoom(t,
		part(t, "glass", "", in3D(0, 0, 3), &scene.MeshShape{}),
		part(t, "box", "", in3D(0, 0, 0), boxOfSize(2, "#00ff00")),
	)
	h.showsBox("glass", 2, api.Color{R: 1, A: 0.5})
	c := h.pixels()(0, 0)
	assert.InDelta(t, 128, c.R, 2)
	assert.InDelta(t, 128, c.G, 2)
}

func TestPointingAtAMesh(t *testing.T) {
	h := newRoom(t, part(t, "land", "", in3D(20, 0, 0), &scene.MeshShape{}))
	h.showsBox("land", 2, api.Color{R: 1, A: 1})
	above := &scene.Eye{Middle: api.Vec3{X: 20}, Distance: 20, Tilt: 89.999}
	places := h.g.Surface("land", []api.Vec2{{X: 100, Y: 50}, {X: 100, Y: 95}}, above)
	require.Len(t, places, 2)
	assert.InDelta(t, 1, places[0].Y, 1e-3)
	assert.InDelta(t, 0, places[1].Y, 1e-3, "beside it is its ground")
}

func TestAScriptMakesAMesh(t *testing.T) {
	logs := logged(t)
	h := newHand(t, withScript(part(t, "house", "", in3D(0, 0, 0), &scene.MeshShape{}), "Mason"))
	shown := func() *api.Mesh { return scene.ComponentsOf[scene.MeshShape](h.g.Entity("house"))[0].Mesh() }
	h.g.step(1. / 60)
	assert.Nil(t, shown())

	h.sets("house", "Size", api.Value{Kind: api.KindFloat, Float: 2})
	h.g.step(1. / 60)
	first := shown()
	require.NotNil(t, first, logs.String())
	assert.Equal(t, 2., h.g.bodyHeight("house"))
	h.g.step(1. / 60)
	assert.Same(t, first, shown(), "nothing has changed")

	h.sets("house", "Size", api.Value{Kind: api.KindFloat, Float: 3})
	h.g.step(1. / 60)
	assert.Equal(t, 3., h.g.bodyHeight("house"))
	assert.Empty(t, logs.String())
}

func TestAScriptMakesAGrid(t *testing.T) {
	logs := logged(t)
	h := newHand(t, withScript(part(t, "hill", "", in3D(0, 0, 0), &scene.MeshShape{}), "Mason"))
	h.sets("hill", "Slope", api.Value{Kind: api.KindBool, Bool: true})
	h.sets("hill", "Size", api.Value{Kind: api.KindFloat, Float: 5})
	h.g.step(1. / 60)
	assert.Equal(t, 5., h.g.bodyHeight("hill"), "from 4 down to what is beside it, at -1")
	assert.Empty(t, logs.String())

	h.sets("hill", "Fails", api.Value{Kind: api.KindBool, Bool: true})
	h.sets("hill", "Size", api.Value{Kind: api.KindFloat, Float: 6})
	h.g.step(1. / 60)
	assert.Contains(t, logs.String(), "no idea")
	assert.Equal(t, 5., h.g.bodyHeight("hill"), "it still shows the old one")
}

// bodyHeight returns how high what is seen of an entity is.
func (g *game) bodyHeight(id api.EntityID) float64 {
	b, _ := g.bodyOf(g.Entity(id))
	box := b.things[0].Around
	return box.Max.Y - box.Min.Y
}

func TestOldMeshesGoAway(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(0, 0, 0), &scene.MeshShape{}))
	for range 10 {
		h.showsBox("box", 1, api.Color{A: 1})
		h.g.bodyOf(h.g.Entity("box"))
		runtime.GC()
	}
	assert.LessOrEqual(t, len(h.g.meshes), 3)
}
