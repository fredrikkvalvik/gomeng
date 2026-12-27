package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Banner{Seconds: 2} })
}

// Banner shows what it is told, in the Text of its entity, and fades.
type Banner struct{ Seconds float64 }

func (b *Banner) ScriptName() string { return "ClimbBanner" }

func (b *Banner) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Say), script.On(b.Fade)}
}

func (b *Banner) Update(ctx script.Context, dt float64) {}

func (b *Banner) Say(ctx script.Context, said Said) {
	ctx.SetText(said.Words)
	ctx.After(b.Seconds, FadeDue{})
}

func (b *Banner) Fade(ctx script.Context, due FadeDue) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.Animate("fade", 0.5, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(script.White(), clear, t))
		if t == 1 {
			ctx.Destroy(ctx.ID())
		}
	})
}
