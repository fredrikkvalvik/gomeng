package engine

import (
	"bytes"
	"image"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// easel is a system that lets lists of pictures be seen.
type easel struct {
	flat  []script.Picture
	in3D  []script.Picture3D
	fails bool
}

func (e *easel) Pictures() []script.Picture {
	if e.fails {
		panic("no paint")
	}
	return e.flat
}

func (e *easel) Pictures3D() []script.Picture3D { return e.in3D }

// easel adds one to the systems of the game.
func (h *hand) easel() *easel {
	h.t.Helper()
	made := &easel{}
	all, err := newSystems([]api.Loader{script.NewLoader(func() *easel { return made })})
	require.NoError(h.t, err)
	h.g.systems = append(slices.Clone(h.g.systems), all...)
	return made
}

// redSquare is a red square with a side of 20 units.
func redSquare() script.Picture {
	return script.Picture{Size: api.Vec2{X: 20, Y: 20}, Tint: api.Color{R: 1, A: 1}}
}

// redSquare3D is a red square with a side of 2 metres.
func redSquare3D() script.Picture3D {
	return script.Picture3D{Size: api.Vec2{X: 2, Y: 2}, Tint: api.Color{R: 1, A: 1}}
}

// A picture is where a Sprite on a new child would be.
func TestPictureUnderAnEntity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tall.png")
	paintFile(t, path, image.Pt(4, 10))
	sprite := scene.Sprite{Image: api.RefTo[api.ImageRef](path)}
	child := func(id, under api.EntityID) scene.EntityData {
		data := placed(part(t, id, under, &scene.Sprite{Image: sprite.Image}), 7, 3)
		data.Transform.Rotation = 30
		return data
	}
	turned := placed(part(t, "turned", ""), 50, 40)
	turned.Transform.Rotation, turned.Transform.Scale, turned.Transform.Layer = 90, api.Vec2{X: 2, Y: 1}, 3
	h := newHand(t, turned, child("on turned", "turned"),
		part(t, "grid", "turned", isometric()), child("on grid", "grid"),
		placed(part(t, "hud", "", &scene.Fixed{}), 10, 10), child("on hud", "hud"),
		child("free", ""),
	)
	before := h.g.settings
	t.Cleanup(func() { h.g.settings = before })
	h.g.settings.UnitPixels = 4
	e := h.easel()
	for under, id := range map[api.EntityID]api.EntityID{"turned": "on turned", "grid": "on grid", "hud": "on hud", "": "free"} {
		e.flat = []script.Picture{{Under: entityRef(under), Position: api.Vec2{X: 7, Y: 3}, Rotation: 30, Sprite: sprite, Tint: script.White()}}
		h.g.step(0.1)
		seen, lens := h.g.drawnPictures(), h.g.lens()
		require.Len(t, seen, 1)
		same, picture := lens.look(h.g.Entity(id)), lens.look(seen[0].entity).Mul(h.g.inLook(seen[0]))
		for _, corner := range cornersOf(seen[0].picture.visual.area()) {
			want, got := same.Apply(corner), picture.Apply(corner)
			assert.InDelta(t, 0, want.Distance(got), 1e-9, id)
		}
		assert.Equal(t, h.g.Areas(h.g.Entity(id)), []scene.Rect{seen[0].picture.visual.area()}, id)
	}

	e.flat[0].Under = entityRef("turned")
	h.g.step(0.1)
	h.g.Entity("turned").Transform.Hidden = true
	assert.Empty(t, h.g.drawnPictures(), "it is hidden with the entity")
	h.g.Entity("turned").Transform.Hidden = false
	assert.Len(t, h.g.drawnPictures(), 1)
	h.g.destroy("turned")
	assert.Empty(t, h.g.drawnPictures(), "the entity is gone")
	isEntity(t, "free", h.g.At(h.g.Look(h.g.Entity("free")).Apply(api.Vec2{}), nil).ID(), "the mouse knows no pictures")
}

func TestOrderOfPictures(t *testing.T) {
	high := part(t, "high", "")
	high.Transform.Layer = 1
	h := newHand(t,
		part(t, "ground", "", &scene.DepthSort{}),
		placed(part(t, "near", "ground"), 0, 10), placed(part(t, "far", "ground"), 0, 2),
		high, part(t, "last", ""),
	)
	e := h.easel()
	add := func(name string, under api.EntityID, y float64, layer int) {
		p := redSquare()
		p.Sprite.Frame = len(e.flat) // to know them apart
		p.Under, p.Position.Y, p.Layer = entityRef(under), y, layer
		e.flat = append(e.flat, p)
	}
	names := []string{"free", "above", "between", "on near", "behind", "below"}
	add("free", "", 0, 0)
	add("above", "", 0, 1)
	add("between", "ground", 6, 0)
	add("on near", "near", -9, 0)
	add("behind", "last", 0, 0)
	add("below", "", 0, -1)
	e.flat[2].Offset.Y = 100 // only the Position counts
	h.g.step(0.1)
	var all []string
	for _, p := range h.g.order(h.g.lens(), h.g.drawnPictures()...) {
		if p.picture != nil {
			all = append(all, names[p.picture.Sprite.Frame])
		} else if slices.Contains([]string{"ground", "near", "far", "high", "last"}, p.entity.Name) {
			all = append(all, p.entity.Name)
		}
	}
	assert.Equal(t, []string{"below", "ground", "far", "between", "near", "on near", "last", "free", "behind", "high", "above"}, all)
}

func TestPicturesThatCannotBeSeen(t *testing.T) {
	logs := logged(t)
	h := newHand(t, part(t, "flat", ""))
	e := h.easel()
	missing, endless, clear := redSquare(), redSquare(), redSquare()
	missing.Sprite.Image = api.RefTo[api.ImageRef]("missing.png")
	endless.Position.X = math.Inf(1)
	clear.Tint.A = 0
	e.flat = []script.Picture{missing, endless, clear, redSquare()}
	e.in3D = []script.Picture3D{redSquare3D()}
	e.in3D[0].Under = entityRef("flat")
	for range 3 {
		h.g.step(0.1)
		assert.Len(t, h.g.drawnPictures(), 1)
		h.g.solid()
	}
	for _, problem := range []string{"missing.png", "not a number", "which is 2D"} {
		assert.Equal(t, 1, bytes.Count(logs.Bytes(), []byte(problem)), problem)
	}
	assert.Empty(t, h.g.ScriptProblem())

	h.g.speed = 0
	h.g.step(0.1)
	assert.Len(t, h.g.drawnPictures(), 1, "they stay in a pause")
	e.fails = true
	h.g.step(0.1)
	assert.Empty(t, h.g.drawnPictures())
	assert.Contains(t, h.g.ScriptProblem(), "no paint")
}

func TestLoadingClearsPictures(t *testing.T) {
	h := newHand(t)
	h.easel().flat = []script.Picture{redSquare()}
	h.g.step(0.1)
	state, err := h.g.Save()
	require.NoError(t, err)
	assert.Len(t, h.g.drawnPictures(), 1)
	require.NoError(t, h.g.Load(state))
	assert.Empty(t, h.g.drawnPictures())
}

func TestExtentOfPictures(t *testing.T) {
	h := newRoom(t, part(t, "card", "", in3D(-20, 0, 0)))
	e := h.easel()
	e.flat = []script.Picture{redSquare(), redSquare()}
	e.flat[0].Position.X = 40
	e.flat[1].Under = entityRef("card")
	h.g.step(0.1)
	extent := h.g.Extent()
	assert.Equal(t, 500., extent.Screen.Max.X, "40 units and half of 20, with 10 pixels each")
	assert.Equal(t, api.Vec3{X: -30, Y: -10}, extent.World.Min, "on the plane of the card")
	e.in3D = []script.Picture3D{redSquare3D()}
	e.in3D[0].Position.Y = 30
	h.g.step(0.1)
	assert.InDelta(t, 30+math.Sqrt2, h.g.Extent().World.Max.Y, 1e-9)
}

func TestPicturesOfSystems(t *testing.T) {
	h := newHand(t, placed(part(t, "panel", "", &scene.Panel{Size: api.Vec2{X: 40, Y: 40}, Color: "#00ff00"}), 100, 50))
	before := h.g.settings
	t.Cleanup(func() { h.g.settings = before })
	h.g.settings.Width, h.g.settings.Height = 200, 100
	e := h.easel()
	e.flat = []script.Picture{redSquare()}
	picture := &e.flat[0]
	picture.Position = api.Vec2{X: 100, Y: 50}
	seen := func() func(x, y float64) [3]uint8 {
		h.g.step(0.1)
		at := h.pixels()
		return func(x, y float64) [3]uint8 { c := at(x, y); return [3]uint8{c.R, c.G, c.B} }
	}
	red, green, yellow := [3]uint8{255, 0, 0}, [3]uint8{0, 255, 0}, [3]uint8{255, 255, 0}
	at := seen()
	assert.Equal(t, red, at(0, 0))
	assert.Equal(t, green, at(1.5, 0))
	picture.Glow = true
	assert.Equal(t, yellow, seen()(0, 0), "red light on green")
	picture.Tint.A = 0.5
	assert.InDelta(t, 128, seen()(0, 0)[0], 1)
	picture.Glow, picture.Tint.A = false, 1
	picture.Offset.X = 40
	at = seen()
	assert.Equal(t, green, at(0, 0))
	assert.Equal(t, red, at(4, 0))
	picture.Under = entityRef("panel")
	picture.Position = api.Vec2{}
	h.g.Entity("panel").Transform.Tint = "#00ff00"
	assert.Equal(t, [3]uint8{}, seen()(4, 0), "it has the tint of the entity too")
}

func TestPicturesOfSystemsIn3D(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(0, 0, 0), boxOfSize(2, "#00ff00")), part(t, "turned", "", in3D(5, 0, 0)))
	scene.ComponentsOf[scene.Transform3D](h.g.Entity("turned"))[0].Rotation.Y = 90
	e := h.easel()
	e.in3D = []script.Picture3D{redSquare3D()}
	picture := &e.in3D[0]
	picture.Position = api.Vec3{X: 0.5, Z: 5}
	seen := func() func(x, y float64) [3]uint8 {
		h.g.step(0.1)
		at := h.pixels()
		return func(x, y float64) [3]uint8 { c := at(x, y); return [3]uint8{c.R, c.G, c.B} }
	}
	red, green, yellow, black := [3]uint8{255, 0, 0}, [3]uint8{0, 255, 0}, [3]uint8{255, 255, 0}, [3]uint8{}
	at := seen()
	assert.Equal(t, red, at(0.5, 0))
	assert.Equal(t, green, at(-0.7, 0))
	picture.Glow = true
	at = seen()
	assert.Equal(t, yellow, at(0.5, 0))
	assert.Equal(t, red, at(1.3, 0), "light in front of the sky")
	picture.Position.Z = -5
	at = seen()
	assert.Equal(t, green, at(0.5, 0), "the box hides it")
	assert.Equal(t, red, at(1.3, 0))
	picture.Layer = 1
	assert.Equal(t, yellow, seen()(0.5, 0), "a higher layer is in front of everything")

	picture.Layer, picture.Under, picture.Position = 0, entityRef("turned"), api.Vec3{Z: -1}
	assert.Equal(t, red, seen()(4, 0), "it moves with the entity, and is turned to the camera")

	picture.Size, picture.Along = api.Vec2{X: 4, Y: 0.4}, api.Vec3{Y: 2, Z: 9}
	at = seen()
	assert.Equal(t, red, at(4, 1.7), "it points up")
	assert.Equal(t, black, at(5.7, 0))
	picture.Rotation, picture.Offset = 90, api.Vec2{Y: -3}
	at = seen()
	assert.Equal(t, black, at(4, 1.7))
	assert.Equal(t, red, at(5.7, 3))
}

func TestAPictureOfAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "white.png")
	h := newRoom(t)
	e := h.easel()
	p := script.Picture{Position: api.Vec2{X: 10, Y: 5}, Sprite: scene.Sprite{Image: api.RefTo[api.ImageRef](path)}, Tint: script.White()}
	e.flat = []script.Picture{p}
	h.g.step(0.1)
	assert.Empty(t, h.g.drawnPictures(), "the file is not there")
	paintFile(t, path, image.Pt(30, 20))
	h.g.step(0.1)
	assert.Empty(t, h.g.drawnPictures(), "it is not read again")
	h.g.lookAgain()
	assert.Len(t, h.g.drawnPictures(), 1, "until files have changed")
	assert.Equal(t, scene.Rect{Min: api.Vec2{X: 85, Y: 40}, Max: api.Vec2{X: 115, Y: 60}}, h.g.visible()[len(h.g.visible())-1], "with its own size")
	require.NoError(t, os.Remove(path))
}
