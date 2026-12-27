package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Effect{Seconds: 0.3} })
}

// Effect is something to look at that is gone after a moment.
type Effect struct{ Seconds float64 }

func (e *Effect) ScriptName() string { return "SwarmEffect" }

func (e *Effect) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Resize), script.On(e.Vanish)}
}

func (e *Effect) Start(ctx script.Context) { ctx.After(e.Seconds, Passed{}) }

func (e *Effect) Update(ctx script.Context, dt float64) {}

func (e *Effect) Resize(ctx script.Context, sized Sized) {
	ctx.SetScale(script.Vec2{X: sized.Scale, Y: sized.Scale})
}

func (e *Effect) Vanish(ctx script.Context, passed Passed) { ctx.Destroy(ctx.ID()) }
