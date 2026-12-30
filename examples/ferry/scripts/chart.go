package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Chart{Camera: "Chart camera"} })
}

// Chart puts signs on top of a View3D that shows all of the sea from above: where the
// boat is, where somebody waits, and where somebody on the boat wants to go.
type Chart struct {
	Camera string // the name of the one that the View3D uses

	Going []script.Ref[Trip]
	Time  float64
}

func (c *Chart) ScriptName() string { return "Chart" }

func (c *Chart) Handlers() []script.Handler { return []script.Handler{script.On(c.Go)} }

func (c *Chart) Go(ctx script.Context, riders RidersChanged) { c.Going = riders.Trips }

func (c *Chart) Update(ctx script.Context, dt float64) {
	c.Time += dt
	if boat, ok := ctx.Find("Boat"); ok {
		c.mark(ctx, "Boat sign", flat(placeOf(ctx, boat)))
	}
	blink := math.Mod(c.Time, 0.6) < 0.4
	for _, e := range ctx.Group("isle") {
		sign, ok := ctx.Child(e.Name() + " sign")
		if !ok {
			continue
		}
		c.mark(ctx, sign.Name(), flat(placeOf(ctx, e)))
		wanted := false
		for _, rider := range c.Going {
			trip, _ := rider.Get()
			wanted = wanted || trip.To.String() == keyOf(e)
		}
		sign.SetHidden(wanted && !blink)
		if dot, ok := sign.Child("Waits"); ok {
			dot.SetHidden(len(ctx.Group(waitingAt(keyOf(e)))) == 0)
		}
	}
}

// mark puts a sign where a place on the sea is in the picture.
func (c *Chart) mark(ctx script.Context, name string, at script.Vec2) {
	sign, ok := ctx.Child(name)
	view, _ := script.Get[script.View3D](ctx)
	e, there := ctx.Find(c.Camera)
	if !ok || !there {
		return
	}
	camera, _ := script.Get[script.Camera3D](e)
	middle := flat(placeOf(ctx, e))
	scale := view.Size.Y / camera.Height
	place := at.Sub(middle).Mul(scale)
	sign.SetPosition(script.Vec2{X: math.Round(place.X), Y: math.Round(place.Y)})
}
