package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Crew{Pause: 0.6} })
}

// Crew lets people on and off the boat, one after the other.
type Crew struct {
	Pause  float64             // the time from one person who gets on or off to the next, in seconds
	Folk   script.TemplateRef  // somebody who gets off
	Seats  []script.EntityRef  // the seats, as many as the boat can take
	Bodies []script.EntityRef  // the figures on the seats, one for each
	Sit    script.AnimationRef // what a figure on a seat looks like

	Riders  []script.Ref[Trip]
	Waiters []Waiter
	Busy    bool
}

func (c *Crew) ScriptName() string { return "Crew" }

func (c *Crew) Start(ctx script.Context) { c.changed(ctx) }

func (c *Crew) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Wait), script.On(c.Moor), script.On(c.Board), script.On(c.Next)}
}

func (c *Crew) Next(ctx script.Context, due NextDue) { c.Busy = false }

func (c *Crew) Wait(ctx script.Context, now WaitersChanged) { c.Waiters = now.Waiters }

func (c *Crew) Moor(ctx script.Context, moored Moored) {
	if c.Busy {
		return
	}
	for i, rider := range c.Riders {
		trip, _ := rider.Get()
		if trip.To != moored.Port.Isle {
			continue
		}
		var left []script.Ref[Trip]
		left = append(left, c.Riders[:i]...)
		c.Riders = append(left, c.Riders[i+1:]...)
		id := ctx.Spawn3D(c.Folk, placeOf(ctx, ctx).Add(script.Vec3{Y: 0.5}))
		ctx.Send(id, GoAshore{Trip: rider, Port: moored.Port})
		c.changed(ctx)
		c.wait(ctx)
		return
	}
	if len(c.Riders) >= len(c.Seats) {
		return
	}
	for _, waiter := range c.Waiters {
		if waiter.At == moored.Port.Isle {
			ctx.Send(waiter.Who, GoOnBoard{})
			c.wait(ctx)
			return
		}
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
	for i, ref := range c.Seats {
		if seat, ok := ctx.Entity(ref); ok {
			seat.SetHidden(i >= len(c.Riders))
		}
	}
	for i, ref := range c.Bodies {
		if body, ok := ctx.Entity(ref); ok && i < len(c.Riders) {
			trip, _ := c.Riders[i].Get()
			dress(body, trip.Look, c.Sit)
		}
	}
}
