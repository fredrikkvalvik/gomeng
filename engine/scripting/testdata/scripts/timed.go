package scripts

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Bell is what a Timed waits for.
type Bell struct {
	Times int
	Notes []string
}

// Other is something else that a Timed waits for. It cancels every Bell.
type Other struct{}

// Timed does what Do says in its first update.
type Timed struct {
	Do string

	state timedState
}

type timedState struct{ Begun bool }

func (d *Timed) ScriptName() string { return "Timed" }

func (d *Timed) Handlers() []script.Handler {
	return []script.Handler{script.On(d.Ring), script.On(d.Hush)}
}

func (d *Timed) Update(ctx script.Context, dt float64) {
	if d.state.Begun {
		return
	}
	d.state.Begun = true
	switch d.Do {
	case "wait":
		ctx.After(1, Bell{Times: 2, Notes: []string{"ding", "dong"}})
	case "wait and cancel":
		ctx.After(1, Bell{Times: 1})
		ctx.After(1, Other{})
		ctx.Cancel(Bell{})
		ctx.After(1, Bell{Times: 3})
	case "cancel too late":
		ctx.After(1, Other{})
		ctx.After(1, Bell{Times: 1})
	case "cancel for nobody":
		ctx.Cancel(Unheard{})
	case "wait for nobody":
		ctx.After(1, Unheard{})
	case "slide":
		d.slide(ctx, script.EaseIn, 80)
	case "own curve":
		d.slide(ctx, func(t float64) float64 { return math.Sqrt(t) }, 80)
	case "replace":
		d.slide(ctx, script.Linear, 80)
		d.slide(ctx, script.Linear, -80)
	case "chain":
		ctx.Animate("first", 1, nil, func(ctx script.Context, t float64) {
			if t == 1 {
				d.slide(ctx, script.Linear, 80)
			}
		})
	case "forever":
		d.pulse(ctx)
	case "stop":
		d.slide(ctx, script.Linear, 80)
		ctx.Animate("stopper", 0.5, script.Linear, func(ctx script.Context, t float64) {
			if t == 1 {
				ctx.StopAnimation("slide")
			}
		})
	case "panic":
		ctx.Animate("bad", 1, script.Linear, func(ctx script.Context, t float64) { panic("no") })
	}
}

func (d *Timed) slide(ctx script.Context, curve func(t float64) float64, to float64) {
	from := ctx.Position()
	ctx.Animate("slide", 1, curve, func(ctx script.Context, t float64) {
		ctx.SetPosition(script.MixVec2(from, script.Vec2{X: to}, t))
	})
}

func (d *Timed) pulse(ctx script.Context) {
	ctx.Animate("pulse", 1, script.Linear, func(ctx script.Context, t float64) {
		if t == 1 {
			ctx.Log("pulse")
			d.pulse(ctx)
		}
	})
}

func (d *Timed) Ring(ctx script.Context, bell Bell) { ctx.Log(fmt.Sprint(bell.Times, bell.Notes)) }

func (d *Timed) Hush(ctx script.Context, other Other) {
	ctx.Log("hush")
	if d.Do == "cancel too late" {
		ctx.Cancel(Bell{})
	}
}

func (d *Timed) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Timed) LoadState(data []byte) error { return script.Decode(data, &d.state) }
