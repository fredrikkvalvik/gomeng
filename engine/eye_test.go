package engine

import (
	"image"
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// from returns the picture that the editor gets, in the size of the game's screen.
func (h *hand) from(eye *scene.Eye, pan api.Vec2) *image.RGBA {
	h.t.Helper()
	skipIfShort(h.t)
	picture := image.NewRGBA(image.Rectangle{Max: h.g.screen()})
	require.True(h.t, window.Do(func() {
		target := graphics.NewTarget(picture.Rect.Size())
		defer target.Free()
		h.g.render(target, picture.Rect, pan, h.g.lensOf(eye))
		target.Read(picture.Pix)
	}))
	return picture
}

func TestTheEditorsEye(t *testing.T) {
	h := newRoom(t,
		part(t, "box", "", in3D(20, 1, 0), boxOfSize(2, "#ff0000")),
		placed(part(t, "hud", "", &scene.Panel{Size: api.Vec2{X: 40, Y: 40}, Color: "#00ff00"}), 10, 5),
	)
	eye := &scene.Eye{Middle: api.Vec3{X: 20, Y: 1}, Distance: 10}
	middle := api.Vec2{X: 100, Y: 50}
	assert.Equal(t, red, h.from(eye, api.Vec2{}).RGBAAt(100, 50), "the camera of the game does not see it, and 2D is not shown")
	assert.Equal(t, "box", h.g.At(middle, eye).ID())
	assert.Equal(t, "hud", h.g.At(middle, nil).ID())
	assert.Nil(t, h.g.At(api.Vec2{X: 5, Y: 5}, eye))

	o := h.g.Outline(h.g.Entity("box"), eye)
	assert.Len(t, o.Lines, 12)
	assert.True(t, o.Seen)
	assert.InDelta(t, 0, o.Middle.Sub(eye.Middle).Length(), 1e-9)
	assert.InDelta(t, 1.732, o.Size, 1e-3)
	assert.InDelta(t, 100, o.At.X, 1e-9)
	for _, l := range o.Lines {
		for _, p := range l {
			// The front is 9 metres away, where 100 pixels are 7.46 metres.
			assert.InDelta(t, 100, p.X, 13.5)
			assert.InDelta(t, 50, p.Y, 13.5)
		}
	}
	assert.Nil(t, h.g.Outline(h.g.Entity("hud"), eye))
	assert.Len(t, h.g.Outline(h.g.Entity("eye"), &scene.Eye{Turn: 30, Distance: 60}).Lines, 8, "a camera shows what it sees")

	h.g.Entity("eye").Transform.Hidden = true
	assert.Equal(t, red, h.from(eye, api.Vec2{}).RGBAAt(100, 50), "it needs no camera in the scene")
	eye.Tilt, eye.Middle = 90, api.Vec3{}
	seen := map[color.RGBA]bool{}
	picture := h.from(eye, api.Vec2{})
	for x := range 200 {
		seen[picture.RGBAAt(x, 40)] = true
	}
	assert.Greater(t, len(seen), 2, "there is a grid on the ground")
}

func TestPannedPictureOf3D(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(0, 0, 0), boxOfSize(2, "#ff0000")))
	assert.Equal(t, red, h.from(nil, api.Vec2{}).RGBAAt(100, 50))
	panned := h.from(nil, api.Vec2{X: 40, Y: 20})
	assert.Equal(t, black, panned.RGBAAt(100, 50))
	assert.Equal(t, red, panned.RGBAAt(60, 30))
	assert.Equal(t, red, panned.RGBAAt(51, 21))
	assert.Equal(t, black, panned.RGBAAt(48, 30))
}
