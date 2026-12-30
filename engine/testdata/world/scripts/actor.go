package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
)

// Actor writes down which actions the user does.
type Actor struct {
	Did    []string
	Holds  bool // that is the action jump
	Way    script.Vec2
	Along  float64
	Jump   script.ActionRef
	Pause  script.ActionRef
	Asks   script.ActionRef `optional:"true"` // another action
	Resend bool             // give itself the message again, later
}

func (a *Actor) ScriptName() string { return "Actor" }

func (a *Actor) Handlers() []script.Handler { return []script.Handler{script.On(a.Press)} }

func (a *Actor) Press(ctx script.Context, pressed script.KeyPressed) {
	did := string(pressed.Key) + ":"
	for _, action := range []script.ActionRef{a.Jump, a.Pause, script.ActionBack} {
		if pressed.Is(action) {
			did += " " + action.String()
		}
	}
	a.Did = append(a.Did, did)
	if a.Resend {
		a.Resend = false
		ctx.After(0.1, pressed)
		ctx.After(0.1, script.KeyPressed{Key: pressed.Key})
	}
}

func (a *Actor) Update(ctx script.Context, dt float64) {
	a.Holds = input.Held(ctx, a.Jump)
	a.Way = input.Direction(ctx, script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
	a.Along = input.Axis(ctx, script.ActionLeft, script.ActionRight)
	input.Held(ctx, a.Asks)
}
