package engine

import (
	"flag"
	"image"
	"image/color"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}
	code := 1
	if err := window.Beside(func() { code = m.Run() }); err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func boxOfSize(size float64, color string) *scene.Shape {
	return &scene.Shape{Form: api.FormBox, Size: api.Vec3{X: size, Y: size, Z: size}, Color: color}
}

// newRoom is a game with a 3D camera that sees 10 metres from top to bottom, around the
// origin, and light that changes no color. A pixel of an image is a tenth of a metre.
func newRoom(t *testing.T, entities ...scene.EntityData) *hand {
	h := newHand(t, append([]scene.EntityData{
		part(t, "eye", "", in3D(0, 0, 20), &scene.Camera3D{Height: 10, Far: 50, Screen: true}),
		part(t, "around", "", &scene.Surroundings{Sky: "#000000", Light: "#ffffff"}),
	}, entities...)...)
	before := h.g.settings // it is the same game in every test
	t.Cleanup(func() { h.g.settings = before })
	h.g.settings.Width, h.g.settings.Height, h.g.settings.UnitPixels = 200, 100, 10
	return h
}

// pixels draws the game and returns the color at a place in the world, which is flat for
// its camera.
func (h *hand) pixels() func(x, y float64) color.RGBA {
	h.t.Helper()
	skipIfShort(h.t)
	picture := image.NewRGBA(image.Rect(0, 0, 200, 100))
	require.True(h.t, window.Do(func() {
		target := graphics.NewTarget(picture.Rect.Size())
		defer target.Free()
		h.g.render(target, picture.Rect)
		target.Read(picture.Pix)
	}))
	return func(x, y float64) color.RGBA { return picture.RGBAAt(int(100+10*x), int(50-10*y)) }
}

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 255, 0, 255}
	black = color.RGBA{0, 0, 0, 255}
)

func TestPictureOf3D(t *testing.T) {
	h := newRoom(t,
		part(t, "box", "", in3D(-5, 0, 0), boxOfSize(2, "#ff0000")),
		part(t, "inner", "box", in3D(0, 2, 0), boxOfSize(1, "#00ff00")),
		part(t, "man", "", in3D(0, 0, 0)),
		placed(part(t, "body", "man", &scene.Panel{Size: api.Vec2{X: 20, Y: 20}, Color: "#ff0000"}), 1, -2),
		part(t, "flag", "body", &scene.Panel{Size: api.Vec2{X: 6, Y: 6}, Color: "#00ff00"}),
		placed(part(t, "label", "", &scene.Panel{Size: api.Vec2{X: 20, Y: 20}, Color: "#00ff00"}), 18, 1),
	)
	at := h.pixels()
	assert.Equal(t, red, at(-5, 0))
	assert.Equal(t, green, at(-5, 2), "it moves with the other")
	assert.Equal(t, black, at(0, 0), "there is only the sky")
	assert.Equal(t, red, at(1.7, 2), "a place in 2D is one to the right and two up")
	assert.Equal(t, green, at(1, 2), "what is flat keeps its order")
	assert.Equal(t, green, at(8, 4), "that is on the screen")

	scene.ComponentsOf[scene.Transform3D](h.g.Entity("box"))[0].Position = api.Vec3{X: 1, Y: 2, Z: 5}
	h.g.Entity("label").Transform.Tint = "#ff0000"
	assert.Equal(t, red, h.pixels()(1, 2), "the box is in front now")
	assert.Equal(t, black, h.pixels()(8, 4), "red light on green")

	h.g.Entity("box").Transform.Tint = "#000000"
	assert.Equal(t, black, h.pixels()(1, 2))
	h.g.Entity("box").Transform.Hidden = true
	assert.Equal(t, green, h.pixels()(1, 2))
	assert.Equal(t, black, h.pixels()(1, 4), "what moves with something hidden is hidden")
	h.g.Entity("eye").Transform.Hidden = true
	assert.Zero(t, h.pixels()(1, 2).G, "nothing sees the 3D world")
	assert.NotZero(t, h.pixels()(8, 4).A)
}

func TestTurnedPictures(t *testing.T) {
	h := newRoom(t, part(t, "card", "", in3D(0, 0, 0), &scene.Panel{Size: api.Vec2{X: 40, Y: 40}, Color: "#ff0000"}))
	card := scene.ComponentsOf[scene.Transform3D](h.g.Entity("card"))[0]
	assert.Equal(t, red, h.pixels()(1.5, 1.5))
	card.Rotation.Y = 80
	assert.Equal(t, black, h.pixels()(1.5, 1.5), "it is seen from its side")
	assert.Equal(t, red, h.pixels()(0, 1.5))
	require.NoError(t, h.g.Apply(scene.AddComponent{Entity: "card", Index: 2, Component: scene.ComponentData{Type: "Facing"}}))
	assert.Equal(t, red, h.pixels()(1.5, 1.5), "a new Facing is upright")
	scene.ComponentsOf[scene.Facing](h.g.Entity("card"))[0].Turn = api.TurnGround
	assert.Equal(t, black, h.pixels()(1.5, 1.5))
}

func TestShading(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(0, 0, 0), boxOfSize(4, "#ff0000")))
	scene.ComponentsOf[scene.Surroundings](h.g.Entity("around"))[0].Light = "#808080"
	assert.InDelta(t, 128, h.pixels()(0, 0).R, 2, "half of the light, as the eye sees it")
	require.NoError(t, h.g.Apply(scene.AddComponent{Entity: "box", Index: 2, Component: scene.ComponentData{Type: "Shading"}}))
	scene.ComponentsOf[scene.Shading](h.g.Entity("box"))[0].Lit = false
	assert.Equal(t, red, h.pixels()(0, 0))
}

func TestSizesOfLettersIn3D(t *testing.T) {
	h := newRoom(t, part(t, "sign", "", in3D(0, 0, 0), &scene.Text{Text: "Words", Size: 10, Align: scene.AlignLeft}))
	camera, _ := h.g.eye()
	sizes := map[float64]bool{}
	for i := range 400 {
		camera.Angle = 45
		camera.Place = scene.MoveTo(api.Vec3{Z: 1 + float64(i)/2})
		sizes[h.g.fine(h.g.Entity("sign"), camera, 1000)] = true
	}
	assert.Equal(t, map[float64]bool{10: true, 20: true, 40: true, 80: true}, sizes)
}

func TestStackLeaves3DAlone(t *testing.T) {
	h := newHand(t,
		part(t, "shelf", "", in3D(0, 0, 0), &scene.Stack{Direction: scene.DirectionRow, Gap: 2, Align: scene.AlignCenter}),
		part(t, "a", "shelf", panel(10, 10)), part(t, "ball", "shelf", in3D(1, 0, 0), panel(50, 50)), part(t, "b", "shelf", panel(10, 10)))
	assert.Equal(t, []api.Vec2{{X: -6}, {}, {X: 6}}, h.places("a", "ball", "b"))
}

func TestView3D(t *testing.T) {
	view := &scene.View3D{Size: api.Vec2{X: 40, Y: 40}, Pixels: 4}
	h := newRoom(t,
		part(t, "side", "", in3D(0, 0, 20), &scene.Camera3D{Height: 4, Far: 50}),
		part(t, "box", "", in3D(0, 0, 0), boxOfSize(2, "#ff0000")),
		placed(part(t, "view", "", view), 17, 3),
		placed(part(t, "over", "", &scene.Panel{Size: api.Vec2{X: 4, Y: 4}, Color: "#00ff00"}), 15, 1),
	)
	view = scene.ComponentsOf[scene.View3D](h.g.Entity("view"))[0]
	at := h.pixels() // the view is around 7, 2, and shows 4 metres in as many
	assert.Equal(t, red, at(0, 0))
	assert.Equal(t, red, at(7, 2))
	assert.Equal(t, red, at(7.9, 2.9))
	assert.Equal(t, black, at(8.1, 2), "the sky")
	h.g.Entity("view").Transform.Tint = "#00ff00"
	assert.Equal(t, black, h.pixels()(7, 2))
	h.g.Entity("view").Transform.Tint = ""

	h.g.Entity("eye").Transform.Hidden = true // so that nothing 3D is behind it
	scene.ComponentsOf[scene.Surroundings](h.g.Entity("around"))[0].Sky = "#00ff00"
	assert.Equal(t, green, h.pixels()(8.5, 2))
	view.NoSky = true
	assert.Zero(t, h.pixels()(8.5, 2).G, "what is behind shows")
	assert.Equal(t, red, h.pixels()(7, 2))
	view.NoSky = false

	view.Camera = entityRef("eye")
	assert.Zero(t, h.pixels()(7, 2).A, "a hidden camera sees nothing")
	h.g.Entity("eye").Transform.Hidden = false
	view.Pixels = 20
	assert.Equal(t, red, h.pixels()(7, 2))
	assert.Equal(t, green, h.pixels()(7.6, 2), "it sees more than the other")

	view.Camera, view.Size = entityRef("side"), api.Vec2{X: 10000, Y: 1} // wider than a picture can be
	view.Pixels = 10
	assert.Equal(t, green, h.pixels()(8.5, 3))
	view.Camera, view.Size = entityRef("eye"), api.Vec2{X: 40, Y: 40}

	// As a screen in the 3D world, which does not see itself.
	add(t, h.g, part(t, "wall", "", in3D(-5, 0, 0), &scene.View3D{Camera: entityRef("side"), Size: api.Vec2{X: 40, Y: 40}}))
	assert.Equal(t, red, h.pixels()(-5, 0))
	assert.Equal(t, green, h.pixels()(-3.5, 0))

	assert.Error(t, h.g.Apply(scene.SetField{Entity: "view", Component: 0, Field: "Pixels", Value: number(-1)}))
}
