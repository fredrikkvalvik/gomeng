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
	require.NotNil(t, o.Frame)
	assert.Equal(t, api.Vec3{X: 20, Y: 1}, o.Frame.Transform.Position)
	assert.InDelta(t, 12.07, o.Frame.Pixels(), 0.01, "100 pixels are 8.28 metres at its distance")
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

// What can be dragged in the editor goes by these.
func TestWhatAnEntityIn3DCovers(t *testing.T) {
	picture := func(turn api.Turn) scene.EntityData {
		return part(t, string(turn), "", in3D(0, 0, 0), &scene.Facing{Turn: turn}, &scene.Panel{Size: api.Vec2{X: 4, Y: 2}, Color: "#ff0000"})
	}
	child := placed(part(t, "child", "entity", &scene.Panel{Size: api.Vec2{X: 2, Y: 2}, Color: "#ff0000"}), 3, 1)
	h := newRoom(t, part(t, "box", "", in3D(20, 1, 0), boxOfSize(2, "#ff0000")), picture(api.TurnEntity), picture(api.TurnGround), picture(api.TurnUpright), child)
	eye := &scene.Eye{Turn: 90, Tilt: 30, Distance: 10}
	outline := func(id string) *scene.Outline {
		o := h.g.Outline(h.g.Entity(id), eye)
		require.NotNil(t, o)
		return o
	}
	assert.Equal(t, &scene.Box{Min: api.Vec3{X: -1, Y: -1, Z: -1}, Max: api.Vec3{X: 1, Y: 1, Z: 1}}, outline("box").Frame.Covers)
	unit := h.g.unit(h.g.Entity("entity"))
	x, y := 2/unit, 1/unit
	assert.Equal(t, &scene.Box{Min: api.Vec3{X: -x, Y: -y}, Max: api.Vec3{X: x, Y: y}}, outline("entity").Frame.Covers)
	assert.Equal(t, &scene.Box{Min: api.Vec3{X: -x, Z: -y}, Max: api.Vec3{X: x, Z: y}}, outline("ground").Frame.Covers)
	upright := outline("upright")
	corner, ok := upright.Frame.Own.See(api.Vec3{X: x, Y: y})
	require.True(t, ok)
	want, _ := upright.Plane.Apply(api.Vec2{X: 2, Y: -1})
	assert.InDelta(t, want.X, corner.X, 1e-6, "turned to the camera, as it is drawn")
	assert.InDelta(t, want.Y, corner.Y, 1e-6)

	flat := outline("child")
	assert.Nil(t, flat.Frame)
	at, ok := flat.Beside.Apply(api.Vec2{X: 3, Y: 1})
	require.True(t, ok)
	assert.InDelta(t, flat.At.X, at.X, 1e-6, "its position is where it is seen")
	assert.InDelta(t, flat.At.Y, at.Y, 1e-6)
}

// The editor finds the place in the world under the pointer with this.
func TestFromTheWorldToTheScreen(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(20, 1, 0), boxOfSize(2, "#ff0000")))
	eye := &scene.Eye{Middle: api.Vec3{X: 20}, Turn: 30, Tilt: 40, Distance: 10}
	sees := h.g.worldTo(h.g.lensOf(eye))
	require.NotNil(t, sees)
	at, ok := sees.See(eye.Middle)
	require.True(t, ok)
	assert.InDelta(t, 100, at.X, 1e-6)
	assert.InDelta(t, 50, at.Y, 1e-6)

	want := api.Vec3{X: 21, Y: 0.5, Z: -2}
	at, ok = sees.See(want)
	require.True(t, ok)
	_, place, ok := sees.On(scene.Ground(0.5), at)
	require.True(t, ok)
	assert.InDelta(t, 0, place.Sub(want).Length(), 1e-6)

	level := &scene.Eye{Distance: 10}
	_, _, ok = h.g.worldTo(h.g.lensOf(level)).On(scene.Ground(-1), api.Vec2{X: 100, Y: 10})
	assert.False(t, ok, "the sky is not on the ground")
	assert.NotNil(t, h.g.worldTo(h.g.lens()), "the camera of the game fills the screen")
	h.g.Entity("eye").Transform.Hidden = true
	assert.Nil(t, h.g.worldTo(h.g.lens()), "nothing looks at the world")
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
