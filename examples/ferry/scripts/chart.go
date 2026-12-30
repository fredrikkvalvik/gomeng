package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Chart{} })
}

// Chart puts signs on top of a View3D that shows all of the sea from above: where the
// boat is, where somebody waits, and where somebody on the boat wants to go.
type Chart struct {
	Camera script.EntityRef // the one that the View3D uses
	Boat   script.EntityRef // the sign of the boat

	Ports   []Port // from SeaKnown
	Waiters []Waiter
	Going   []script.Ref[Trip]
	Time    float64
}

func (c *Chart) ScriptName() string { return "Chart" }

func (c *Chart) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Know), script.On(c.Wait), script.On(c.Go)}
}

func (c *Chart) Know(ctx script.Context, sea SeaKnown) { c.Ports = sea.Ports }

func (c *Chart) Wait(ctx script.Context, now WaitersChanged) { c.Waiters = now.Waiters }

func (c *Chart) Go(ctx script.Context, riders RidersChanged) { c.Going = riders.Trips }

func (c *Chart) Update(ctx script.Context, dt float64) {
	c.Time += dt
	if boat, ok := script.Find[Boat](ctx); ok {
		c.mark(ctx, c.Boat, flat(placeOf(ctx, boat)))
	}
	blink := math.Mod(c.Time, 0.6) < 0.4
	for _, port := range c.Ports {
		c.mark(ctx, port.Sign, onSea(ctx, port.Place))
		wanted := false
		for _, rider := range c.Going {
			trip, _ := rider.Get()
			wanted = wanted || trip.To == port.Isle
		}
		if sign, ok := ctx.Entity(port.Sign); ok {
			sign.SetHidden(wanted && !blink)
		}
		if dot, ok := ctx.Entity(port.Waits); ok {
			dot.SetHidden(waitingAt(c.Waiters, port.Isle) == 0)
		}
	}
}

// mark puts a sign where a place on the sea is in the picture.
func (c *Chart) mark(ctx script.Context, ref script.EntityRef, at script.Vec2) {
	sign, ok := ctx.Entity(ref)
	view, _ := script.Get[script.View3D](ctx)
	e, there := ctx.Entity(c.Camera)
	if !ok || !there {
		return
	}
	camera, _ := script.Get[script.Camera3D](e)
	middle := flat(placeOf(ctx, e))
	scale := view.Size.Y / camera.Height
	place := at.Sub(middle).Mul(scale)
	sign.SetPosition(script.Vec2{X: math.Round(place.X), Y: math.Round(place.Y)})
}
