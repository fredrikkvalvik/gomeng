package engine

import (
	"bytes"
	"encoding/gob"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// meshBox returns a box around the origin that a script could have made.
func meshBox(size float64, color api.Color) *api.Mesh {
	m := &api.Mesh{}
	for i := range 8 {
		at := api.Vec3{X: float64(i&1) - 0.5, Y: float64(i>>1&1) - 0.5, Z: float64(i>>2&1) - 0.5}
		m.Points = append(m.Points, api.MeshPoint{At: at.Mul(size), Color: color})
	}
	for _, side := range [][4]int{{4, 5, 7, 6}, {1, 0, 2, 3}, {5, 1, 3, 7}, {0, 4, 6, 2}, {6, 7, 3, 2}, {0, 1, 5, 4}} {
		m.Triangles = append(m.Triangles, side[0], side[1], side[2], side[0], side[2], side[3])
	}
	m.Flat()
	return m
}

// showsMesh lets an entity with a MeshShape show a mesh, as a script would.
func (h *hand) showsMesh(id api.EntityID, mesh *api.Mesh) *scene.MeshShape {
	shape := scene.ComponentsOf[scene.MeshShape](h.g.Entity(id))[0]
	shape.Show(mesh)
	return shape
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
	h.showsMesh("mesh", meshBox(3, api.Color{R: 1, A: 1}))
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
	h.showsMesh("glass", meshBox(2, api.Color{R: 1, A: 0.5}))
	c := h.pixels()(0, 0)
	assert.InDelta(t, 128, c.R, 2)
	assert.InDelta(t, 128, c.G, 2)
}

func TestPointingAtAMesh(t *testing.T) {
	h := newRoom(t, part(t, "land", "", in3D(20, 0, 0), &scene.MeshShape{}))
	h.showsMesh("land", meshBox(2, api.Color{R: 1, A: 1}))
	above := &scene.Eye{Middle: api.Vec3{X: 20}, Distance: 20, Tilt: 89.999}
	places := h.g.Surface("land", []api.Vec2{{X: 100, Y: 50}, {X: 100, Y: 95}}, above)
	require.Len(t, places, 2)
	assert.InDelta(t, 1, places[0].Y, 1e-3)
	assert.InDelta(t, 0, places[1].Y, 1e-3, "beside it is its ground")
}

func TestBothSidesOfAMesh(t *testing.T) {
	h := newRoom(t, part(t, "sail", "", in3D(0, 0, 0), &scene.MeshShape{}))
	away := &api.Mesh{Points: []api.MeshPoint{{At: api.Vec3{X: -2, Y: -2}}, {At: api.Vec3{Y: 3}}, {At: api.Vec3{X: 2, Y: -2}}}, Triangles: []int{0, 1, 2}}
	sail := h.showsMesh("sail", away)
	assert.Equal(t, black, h.pixels()(0, 0))
	sail.BothSides = true
	assert.Equal(t, color.RGBA{255, 255, 255, 255}, h.pixels()(0, 0), "it has no colors, so it is white")
}

func TestAnImageOnAMesh(t *testing.T) {
	h := newRoom(t, part(t, "card", "", in3D(0, 0, 0), &scene.MeshShape{}))
	picture := image.NewNRGBA(image.Rect(0, 0, 2, 1)) // red, and a hole
	picture.Set(0, 0, red)
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, picture))
	h.g.source = fstest.MapFS{"assets/card.png": {Data: file.Bytes()}}
	from := func(x, y float64) api.MeshPoint {
		return api.MeshPoint{At: api.Vec3{X: 4*x - 4, Y: 2 - 4*y}, From: api.Vec2{X: x, Y: y}}
	}
	card := h.showsMesh("card", &api.Mesh{Points: []api.MeshPoint{from(0, 0), from(0, 1), from(2, 1), from(2, 0)}, Triangles: []int{0, 1, 2, 0, 2, 3}})
	card.Image = api.RefTo[api.ImageRef]("assets/card.png")
	require.NoError(t, h.g.fetch(h.g.Entity("card").Components[1]))
	h.g.settings.Filter = api.Crisp
	at := h.pixels()
	assert.Equal(t, red, at(-3, 0))
	assert.Equal(t, black, at(-1, 0), "the hole")
	assert.Equal(t, red, at(1, 0), "it repeats")
	assert.Equal(t, black, at(3, 0))

	for _, p := range card.Drawn().Points {
		require.Equal(t, api.Color{R: 1, G: 1, B: 1, A: 1}, p.Color)
	}
}

func TestAScriptMakesAMesh(t *testing.T) {
	logs := logged(t)
	h := newHand(t, withScript(part(t, "hill", "", in3D(0, 0, 0), &scene.MeshShape{}), "Mason"))
	shown := func() *api.Mesh { return scene.ComponentsOf[scene.MeshShape](h.g.Entity("hill"))[0].Drawn() }
	h.g.step(1. / 60)
	assert.Nil(t, shown())

	h.sets("hill", "Squares", api.Value{Kind: api.KindInt, Int: 4})
	h.g.step(1. / 60)
	first := shown()
	require.NotNil(t, first, logs.String())
	assert.Len(t, first.Points, 25)
	assert.Len(t, first.Triangles, 3*2*16)
	assert.Equal(t, 0., h.g.bodyHeight("hill"))
	h.g.step(1. / 60)
	assert.Same(t, first, shown(), "nothing has changed")

	h.sets("hill", "Peak", api.Value{Kind: api.KindFloat, Float: 3})
	h.g.step(1. / 60)
	assert.Equal(t, 3., h.g.bodyHeight("hill"), "it moves a point of the mesh that it has")
	assert.NotEqual(t, api.Vec3{Y: 1}, shown().Points[6].Normal)
	assert.Equal(t, api.Vec3{Y: 1}, first.Points[6].Normal)
	assert.Empty(t, logs.String())

	h.sets("hill", "Wrong", api.Value{Kind: api.KindBool, Bool: true})
	h.sets("hill", "Peak", api.Value{Kind: api.KindFloat, Float: 4})
	h.g.step(1. / 60)
	assert.Contains(t, logs.String(), "has the point 99, but there are 25 points")
	assert.Equal(t, 3., h.g.bodyHeight("hill"), "it still shows the old one")
}

// The editor builds the game again when compiled code changes, and sends what runs to the new one.
func TestMeshesGoOnInANewGame(t *testing.T) {
	h := newHand(t,
		withScript(part(t, "hill", "", in3D(0, 0, 0), &scene.MeshShape{BothSides: true}), "Mason"),
		part(t, "box", "", in3D(0, 0, 0), &scene.MeshShape{}),
		part(t, "other", "", in3D(0, 0, 0), &scene.MeshShape{}),
		part(t, "empty", "", in3D(0, 0, 0), &scene.MeshShape{}),
	)
	h.sets("hill", "Squares", api.Value{Kind: api.KindInt, Int: 4})
	h.g.step(1. / 60)
	h.showsMesh("other", meshBox(1, api.Color{R: 1, A: 0.5}))
	shape := func(id api.EntityID) *scene.MeshShape { return scene.ComponentsOf[scene.MeshShape](h.g.Entity(id))[0] }
	*shape("box") = *shape("other")
	hill, box := shape("hill").Mesh(), shape("box").Mesh()

	saved, err := h.g.Save()
	require.NoError(t, err)
	assert.Len(t, saved.Current.Meshes, 2, "two entities share one")
	var sent bytes.Buffer
	require.NoError(t, gob.NewEncoder(&sent).Encode(saved))
	var got scene.GameState
	require.NoError(t, gob.NewDecoder(&sent).Decode(&got))
	require.NoError(t, h.g.Load(got))
	h.g.step(1. / 60)
	assert.Equal(t, hill, shape("hill").Mesh())
	assert.True(t, shape("hill").BothSides)
	assert.Equal(t, box, shape("box").Mesh())
	assert.Same(t, shape("box").Drawn(), shape("other").Drawn())
	assert.Nil(t, shape("empty").Mesh())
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
		h.showsMesh("box", meshBox(1, api.Color{A: 1}))
		h.g.bodyOf(h.g.Entity("box"))
		runtime.GC()
	}
	assert.LessOrEqual(t, len(h.g.meshes), 3)
}
