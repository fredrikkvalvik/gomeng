package engine

import (
	"image"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// views has what the View3Ds of a game are drawn on before they get to their place.
type views struct {
	targets  map[*scene.Component]*viewTarget
	drawing  bool // one is being drawn now
	pictures int  // how many the game has drawn
}

type viewTarget struct {
	*graphics.Target
	used int // the number of the picture that it was last drawn for
}

// viewCamera returns the camera of a View3D, or false if there is none.
func (g *game) viewCamera(v *scene.View3D) (space.Camera, bool) {
	e := g.find(func(e *scene.Entity) bool {
		cameras := scene.ComponentsOf[scene.Camera3D](e)
		return len(cameras) > 0 && !e.IsHidden() && (!v.Camera.IsSet() && !cameras[0].Screen || v.Camera.IsSet() && e.ID() == v.Camera.String())
	})
	if e == nil {
		return space.Camera{}, false
	}
	return cameraOf(e, v.Size.X/v.Size.Y), true
}

// viewVisual is the picture of a View3D.
type viewVisual struct {
	game *game
	of   *scene.Component
	view *scene.View3D
}

func (v viewVisual) area() scene.Rect { return around(v.view.Size) }

// largestView is how many pixels a picture has at most in each direction. The Pixels of a
// View3D have the same limit.
const largestView = 4096

func (v viewVisual) draw(target *graphics.Target, place scene.Matrix, tint graphics.Tint) {
	g := v.game
	camera, ok := g.viewCamera(v.view)
	if g.views.drawing { // it would see itself, and then again
		return
	}
	if !ok {
		problem := "a View3D shows nothing, because there is no Camera3D that is not for the screen"
		if v.view.Camera.IsSet() {
			problem = "a View3D shows nothing, because its Camera is not there or has no Camera3D"
		}
		if !g.warned[problem] {
			g.warned[problem] = true
			g.logger().Warn(problem)
		}
		return
	}
	pixels := func(length, x, y float64) int {
		return min(max(int(math.Round(length*math.Hypot(x, y))), 1), largestView)
	}
	size := image.Pt(pixels(v.view.Size.X, place.A, place.C), pixels(v.view.Size.Y, place.B, place.D))
	if rows := v.view.Pixels; rows > 0 {
		size = image.Pt(pixels(float64(rows), camera.Ratio, 0), pixels(float64(rows), 1, 0))
	}
	on := g.views.target(v.of, size)
	g.views.drawing = true
	on.Fill(image.Transparent)
	world := g.world3D(camera, g.order(g.lens(), g.drawnPictures()...), float64(size.Y))
	if v.view.NoSky {
		world.Sky = graphics.Tint{}
	}
	g.show3D(on.Target, world, v.view.Pixels > 0 || g.settings.SmallScreen)
	g.views.drawing = false

	picture := on.Image()
	stretch := api.Vec2{X: v.view.Size.X / float64(size.X), Y: v.view.Size.Y / float64(size.Y)}
	corner := from(v.area().Min, place).Mul(scene.Matrix{A: stretch.X, D: stretch.Y})
	draw.Image(target, picture, corner, tint, g.style(api.Crisp), draw.Whole(picture)...)
}

// target returns the one for a View3D, which has a size.
func (v *views) target(c *scene.Component, size image.Point) *viewTarget {
	if v.targets == nil {
		v.targets = map[*scene.Component]*viewTarget{}
	}
	t := v.targets[c]
	if t == nil || t.Bounds().Size() != size {
		if t != nil {
			t.Free()
		}
		t = &viewTarget{Target: graphics.NewTarget(size)}
		v.targets[c] = t
	}
	t.used = v.pictures
	return t
}

// forget gives back the targets of those that were not drawn for a while. It is called
// for every picture.
func (v *views) forget() {
	const patience = 60 // pictures
	v.pictures++
	for c, t := range v.targets {
		if v.pictures-t.used > patience {
			t.Free()
			delete(v.targets, c)
		}
	}
}
