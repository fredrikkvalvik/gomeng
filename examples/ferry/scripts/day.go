package scripts

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Day{Seconds: 270, Most: 5} })
}

// Day is the game from sunrise to sunset: who comes when, and how it ends.
type Day struct {
	Seconds float64 // until the sun sets
	Most    int     // how many can wait at the same time
	Folk    script.TemplateRef
	Horn    script.SoundRef // when somebody comes

	Time   float64
	Came   []script.Ref[Trip]
	Riding int
	Landed int
	Over   bool
}

func (d *Day) ScriptName() string { return "Day" }

func (d *Day) Handlers() []script.Handler {
	return []script.Handler{script.On(d.Land), script.On(d.Sink), script.On(d.Ride)}
}

func (d *Day) Update(ctx script.Context, dt float64) {
	if !d.Over {
		d.Time += dt
		d.call(ctx)
		if d.Time >= d.Seconds {
			d.end(ctx, DayOver{})
		}
	}
	ctx.Announce(DayChanged{Part: min(d.Time/d.Seconds, 1), Landed: d.Landed, All: len(script.AllData[Trip]())})
}

// call lets the next one come when it is time, or when there is nobody else to fetch.
func (d *Day) call(ctx script.Context) {
	here := len(ctx.Group(waiting))
	for _, key := range script.AllData[Trip]() {
		if slices.Contains(d.Came, key) {
			continue
		}
		trip, _ := key.Get()
		if here >= d.Most || trip.Comes > d.Time && here+d.Riding > 0 {
			return
		}
		came := append([]script.Ref[Trip]{}, d.Came...)
		d.Came = append(came, key)
		ctx.Send(ctx.Spawn3D(d.Folk, script.Vec3{}), Come{Trip: key})
		if d.Time > 1 {
			ctx.Play(d.Horn)
		}
		return // the next one can come in the next update
	}
}

func (d *Day) Ride(ctx script.Context, riders RidersChanged) { d.Riding = len(riders.Trips) }

func (d *Day) Land(ctx script.Context, landed Landed) {
	d.Landed++
	if d.Landed == len(script.AllData[Trip]()) {
		d.end(ctx, DayOver{Won: true})
	}
}

func (d *Day) Sink(ctx script.Context, sunk Sunk) { d.end(ctx, DayOver{Sunk: true}) }

func (d *Day) end(ctx script.Context, over DayOver) {
	if d.Over {
		return
	}
	d.Over = true
	over.Landed, over.All, over.Left = d.Landed, len(script.AllData[Trip]()), max(d.Seconds-d.Time, 0)
	ctx.Announce(over)
}
