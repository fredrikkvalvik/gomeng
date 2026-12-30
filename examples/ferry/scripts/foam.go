package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Foam{Seconds: 1.4} })
}

// Foam is on the water for a moment.
type Foam struct{ Seconds float64 }

func (f *Foam) ScriptName() string { return "Foam" }

func (f *Foam) Start(ctx script.Context) {
	ctx.Animate("fade", f.Seconds, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: 0.9 * (1 - t)})
		if t == 1 {
			ctx.Destroy(ctx.Ref())
		}
	})
}

func (f *Foam) Update(ctx script.Context, dt float64) {}
