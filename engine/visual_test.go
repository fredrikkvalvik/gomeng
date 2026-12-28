package engine

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestAt(t *testing.T) {
	g := &game{config: Config{Width: 640, Height: 480}, current: &world{scene: scene.New()}, images: images{"wide.png": ebiten.NewImage(40, 20)}}
	add := func(name string, x float64, parent *scene.Entity) *scene.Entity {
		e := g.current.scene.Add(name)
		e.Transform.Position.X = x
		e.Components = []*scene.Component{{Type: "Sprite", Data: &scene.Sprite{Image: "wide.png"}}}
		if parent != nil {
			require.NoError(t, e.SetParent(parent))
		}
		return e
	}
	below := add("Below", 100, nil)
	above := add("Above", 130, nil)
	turned := add("Turned", 300, nil)
	turned.Transform.Rotation = 90
	child := add("Child", 100, turned) // 100 to the right is now 100 down
	add("Flat", 500, nil).Transform.Scale.X = 0
	g.current.scene.Add("Empty").Transform.Position.X = 700
	add("Not chosen yet", 800, nil).Components[0].Data = &scene.Sprite{}

	for _, test := range []struct {
		x, y float64
		want *scene.Entity
	}{
		{85, 0, below},
		{115, 0, above}, // both are here
		{100, 11, nil},
		{300, 15, turned},
		{315, 0, nil},
		{300, 115, child},
		{500, 0, nil},
		{700, 0, nil},
		{800, 0, nil},
	} {
		assert.Same(t, test.want, g.At(api.Vec2{X: test.x, Y: test.y}), "at %v, %v", test.x, test.y)
	}
	assert.Equal(t, []scene.Rect{{Min: api.Vec2{X: -20, Y: -10}, Max: api.Vec2{X: 20, Y: 10}}}, g.Areas(below))
}

func TestLayers(t *testing.T) {
	g := &game{current: &world{scene: scene.New()}, global: &world{scene: scene.New()}}
	add := func(w *world, name string, layer int) *scene.Entity {
		e := w.scene.Add(name)
		e.Transform.Layer = layer
		return e
	}
	add(g.global, "global", 0)
	add(g.global, "score", 5)
	high := add(g.current, "high", 2)
	add(g.current, "first", 0)
	below := add(g.current, "below its parent", -1)
	require.NoError(t, below.SetParent(high))
	add(g.current, "low", -1)
	add(g.current, "last", 0)
	assert.Equal(t, []string{"low", "global", "first", "last", "below its parent", "high", "score"}, namesOf(g.entities()))
}

func TestCamera(t *testing.T) {
	g := &game{config: Config{Width: 200, Height: 100}, current: &world{scene: scene.New()}, global: &world{scene: scene.New()}}
	e := g.current.scene.Add("Thing")
	at := func(p api.Vec2) api.Vec2 { return g.View(e).Apply(p) }
	assert.Equal(t, api.Vec2{X: 7, Y: 8}, at(api.Vec2{X: 7, Y: 8}), "without a camera")

	camera := func(w *world, x, zoom float64) {
		c := w.scene.Add("Camera")
		c.Transform.Position.X = x
		c.Components = []*scene.Component{{Type: "Camera", Data: &scene.Camera{Zoom: zoom}}}
	}
	camera(g.global, 10, 1)
	assert.Equal(t, api.Vec2{X: 100, Y: 50}, at(api.Vec2{X: 10}))
	camera(g.current, 20, 2)
	assert.Equal(t, api.Vec2{X: 102, Y: 50}, at(api.Vec2{X: 21}), "the current scene has its own")

	parent := g.current.scene.Add("Parent")
	parent.Components = []*scene.Component{{Type: "Fixed", Data: &scene.Fixed{}}}
	require.NoError(t, e.SetParent(parent))
	assert.Equal(t, api.Vec2{X: 21}, at(api.Vec2{X: 21}))
}

func TestText(t *testing.T) {
	f := newFonts(anywhere{}, false)
	words := &scene.Text{Text: "Hello", Size: 20, Color: "#ffcc0080", Align: scene.AlignLeft}
	require.NoError(t, f.check(words))
	left := f.visual(words, 1).area()
	assert.Zero(t, left.Min.X)
	assert.Greater(t, left.Max.X, 30.0)
	assert.Equal(t, -left.Min.Y, left.Max.Y)
	words.Align = scene.AlignRight
	assert.Equal(t, -left.Max.X, f.visual(words, 1).area().Min.X)
	words.Align, words.Text = scene.AlignCenter, "Hello\nHello"
	lines := f.visual(words, 1).area()
	assert.InDelta(t, left.Max.X/2, lines.Max.X, 1e-9)
	assert.InDelta(t, 25, (lines.Max.Y-left.Max.Y)*2, 1e-9, "a line more")
	words.Text = ""
	assert.Nil(t, f.visual(words, 1))

	for wrong, broken := range map[string]scene.Text{
		"#ffcc00":     {Size: 20, Color: "red", Align: scene.AlignLeft},
		"left":        {Size: 20, Color: "#ffffff", Align: "middle"},
		"less than 0": {Size: -1, Color: "#ffffff", Align: scene.AlignLeft},
		"load font":   {Size: 20, Color: "#ffffff", Align: scene.AlignLeft, Font: "missing.ttf"},
	} {
		assert.ErrorContains(t, f.check(&broken), wrong)
	}
}

func TestTheScreenFitsInTheWindow(t *testing.T) {
	g := &game{config: Config{Width: 640, Height: 480}}
	assert.Equal(t, image.Rect(0, 0, 1280, 960), g.shownIn(image.Pt(1280, 960)))
	assert.Equal(t, image.Rect(320, 0, 1600, 960), g.shownIn(image.Pt(1920, 960)))
}

func TestWholeSteps(t *testing.T) {
	g := &game{config: Config{Width: 320, Height: 180, WholeSteps: true}}
	assert.Equal(t, image.Rect(0, 0, 1920, 1080), g.shownIn(image.Pt(1920, 1080)))
	assert.Equal(t, image.Rect(70, 40, 1350, 760), g.shownIn(image.Pt(1420, 800)), "4 times, not 4.4")
	assert.Equal(t, image.Pt(160, 90), g.shownIn(image.Pt(160, 100)).Size(), "too small a window still shows all of it")

	size := func(display image.Point) image.Point { return image.Pt(g.windowSize(display)) }
	assert.Equal(t, image.Pt(1280, 720), size(image.Pt(1728, 1117)))
	assert.Equal(t, image.Pt(320, 180), size(image.Pt(400, 200)))
	g.config.WholeSteps = false
	assert.Equal(t, image.Rect(0, 1, 1420, 800), g.shownIn(image.Pt(1420, 801)))
	assert.Equal(t, image.Pt(1280, 720), size(image.Pt(1728, 1117)))
}

func TestPixelFont(t *testing.T) {
	f := newFonts(anywhere{}, true)
	words := &scene.Text{Text: "Gold", Font: scene.PixelFont, Color: "#ffffff", Align: scene.AlignLeft}
	for size, want := range map[float64]api.Vec2{
		8: {X: 20, Y: 8}, 10: {X: 24, Y: 10}, 7: {X: 20, Y: 8}, 16: {X: 40, Y: 16}, 24: {X: 60, Y: 24}, 2: {X: 20, Y: 8},
	} {
		words.Size = size
		require.NoError(t, f.check(words))
		area := f.visual(words, 1).area()
		assert.Equal(t, want, api.Vec2{X: area.Max.X - area.Min.X, Y: area.Max.Y - area.Min.Y}, "size %v", size)
	}

	f = newFonts(anywhere{}, false)
	words.Size = 12
	require.NoError(t, f.check(words))
	area := f.visual(words, 1).area()
	assert.InDelta(t, 12, area.Max.Y-area.Min.Y, 1e-9, "without a small screen, it has the size that was asked for")
}
