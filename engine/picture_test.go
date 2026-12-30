package engine

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// shown returns what the editor gets of a game, in a size of its own.
func (h *hand) shown(size image.Point, look scene.Look, eye *scene.Eye) *image.RGBA {
	h.t.Helper()
	skipIfShort(h.t)
	img := image.NewRGBA(image.Rectangle{Max: size})
	require.True(h.t, window.Do(func() {
		p := picture{black: true}
		p.draw(h.g, size, look.Corner(size), look.Scale, h.g.lensOf(eye))
		p.target.Read(img.Pix)
		p.target.Free()
		if p.canvas != nil {
			p.canvas.Free()
		}
	}))
	return img
}

// A panel of 20 by 20 must be where the look says,
// at every scale, on the screen and beside it.
func TestPicturesOfAnyPart(t *testing.T) {
	skipIfShort(t)
	green, black := color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 0, 255}
	size := image.Pt(301, 157)
	h := newRoom(t, part(t, "panel", "", &scene.Panel{Size: api.Vec2{X: 20, Y: 20}, Color: "#00ff00"}))
	for name, small := range map[string]bool{"in the size of the picture": false, "on a small screen": true} {
		t.Run(name, func(t *testing.T) {
			h.g.settings.SmallScreen = small
			for _, scale := range []float64{0.5, 1, 1.37, 4, 25} {
				for _, middle := range []api.Vec2{{X: 100, Y: 50}, {X: 93.3, Y: 41.8}, {X: 260, Y: -30}} {
					h.g.Entity("panel").Transform.Position = api.Vec2{X: middle.X / 10, Y: middle.Y / 10}
					// The panel begins 10 pixels to the left of the middle.
					look := scene.Look{Middle: middle, Scale: scale}
					corner := look.Corner(size)
					img := h.shown(size, look, nil)
					x := func(right float64) int { return int((middle.X + right - corner.X) * scale) }
					y := int((middle.Y - corner.Y) * scale)
					assert.Equal(t, green, img.RGBAAt(x(0), y), "%v %v", scale, middle)
					if left := x(-8); left > 0 {
						assert.Equal(t, green, img.RGBAAt(left, y), "%v %v", scale, middle)
					}
					if left := x(-13); left >= 0 {
						assert.Equal(t, black, img.RGBAAt(left, y), "%v %v", scale, middle)
					}
				}
			}
		})
	}
}

// The eye sees more beside the screen, and the middle stays where it is.
func TestTheEyeFillsThePicture(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(0, 0, 0), boxOfSize(2, "#ff0000")), part(t, "side", "", in3D(12, 0, 0), boxOfSize(2, "#0000ff")))
	eye, size := &scene.Eye{Distance: 10}, image.Pt(800, 100)
	img := h.shown(size, scene.WholeScreen(h.g.screen(), size, false), eye)
	assert.Equal(t, red, img.RGBAAt(400, 50))
	o := h.g.Outline(h.g.Entity("side"), eye)
	require.Greater(t, o.At.X, 200., "it is beside the game's screen")
	assert.Equal(t, uint8(255), img.RGBAAt(300+int(o.At.X), 50).B)
	assert.Equal(t, "side", h.g.At(o.At, eye).ID(), "and can be clicked there")
}

func TestExtent(t *testing.T) {
	hidden := placed(part(t, "hidden", "", &scene.Panel{Size: api.Vec2{X: 20, Y: 20}, Color: "#00ff00"}), 99, 99)
	hidden.Transform.Hidden = true
	h := newRoom(t, hidden,
		placed(part(t, "panel", "", &scene.Panel{Size: api.Vec2{X: 20, Y: 20}, Color: "#00ff00"}), 30, 5),
		part(t, "box", "", in3D(20, 1, 0), boxOfSize(2, "#ff0000")),
		part(t, "other", "", in3D(-5, 1, 0), boxOfSize(2, "#ff0000")),
	)
	extent := h.g.Extent()
	assert.Equal(t, scene.Rect{Max: api.Vec2{X: 310, Y: 100}}, extent.Screen, "with the screen of 200 by 100")
	require.NotNil(t, extent.World)
	assert.InDelta(t, -6, extent.World.Min.X, 1e-9)
	assert.InDelta(t, 21, extent.World.Max.X, 1e-9)
}
