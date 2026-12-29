package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Actor writes down which actions the user does.
type Actor struct {
	Did    []string
	Holds  bool // that is the action jump
	Way    script.Vec2
	Along  float64
	Asks   string // for another action
	Resend bool   // give itself the message again, later
}

func (a *Actor) ScriptName() string { return "Actor" }

func (a *Actor) Handlers() []script.Handler { return []script.Handler{script.On(a.Press)} }

func (a *Actor) Press(ctx script.Context, pressed script.KeyPressed) {
	did := string(pressed.Key) + ":"
	for _, action := range []string{"jump", "pause", "back"} {
		if pressed.Is(action) {
			did += " " + action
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
	a.Holds = ctx.Held("jump")
	a.Way = ctx.Direction("left", "right", "up", "down")
	a.Along = ctx.Axis("left", "right")
	if a.Asks != "" {
		ctx.Held(a.Asks)
	}
}
