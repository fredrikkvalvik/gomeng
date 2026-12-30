package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Crew{Pause: 0.6} })
}

// seats is how many people the boat can take. The Hull has a child for each.
const seats = 3

// Crew lets people on and off the boat, one after the other.
type Crew struct {
	Pause float64 // seconds from one to the next
	Folk  script.TemplateRef

	Riders []script.Ref[Trip]
	Busy   bool
}

func (c *Crew) ScriptName() string { return "Crew" }

func (c *Crew) Start(ctx script.Context) { c.changed(ctx) }

func (c *Crew) Update(ctx script.Context, dt float64) {}

func (c *Crew) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Moor), script.On(c.Board), script.On(c.Next)}
}

func (c *Crew) Next(ctx script.Context, due NextDue) { c.Busy = false }

func (c *Crew) Moor(ctx script.Context, moored Moored) {
	if c.Busy {
		return
	}
	for i, rider := range c.Riders {
		trip, _ := rider.Get()
		if trip.To.String() != moored.Isle {
			continue
		}
		var left []script.Ref[Trip]
		left = append(left, c.Riders[:i]...)
		c.Riders = append(left, c.Riders[i+1:]...)
		id := ctx.Spawn3D(c.Folk, placeOf(ctx, ctx).Add(script.Vec3{Y: 0.5}))
		ctx.Send(id, GoAshore{Trip: rider})
		c.changed(ctx)
		c.wait(ctx)
		return
	}
	if len(c.Riders) == seats {
		return
	}
	for _, folk := range ctx.Group(waitingAt(moored.Isle)) {
		ctx.Send(folk.Ref(), GoOnBoard{})
		c.wait(ctx)
		return
	}
}

func (c *Crew) wait(ctx script.Context) {
	c.Busy = true
	ctx.After(c.Pause, NextDue{})
}

func (c *Crew) Board(ctx script.Context, boarded Boarded) {
	riders := append([]script.Ref[Trip]{}, c.Riders...)
	c.Riders = append(riders, boarded.Trip)
	c.changed(ctx)
}

// changed shows who sits in the boat.
func (c *Crew) changed(ctx script.Context) {
	ctx.Announce(RidersChanged{Trips: c.Riders})
	hull, ok := ctx.Child("Hull")
	if !ok {
		return
	}
	for i := range seats {
		seat, ok := hull.Child(fmt.Sprint("Seat ", i+1))
		if !ok {
			continue
		}
		seat.SetHidden(i >= len(c.Riders))
		if body, ok := seat.Child("Body"); ok && i < len(c.Riders) {
			trip, _ := c.Riders[i].Get()
			dress(body, trip.Look, "sit")
		}
	}
}
