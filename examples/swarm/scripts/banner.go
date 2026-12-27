package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Banner{Seconds: 3} })
}

// Banner shows for a moment what happens, in the Text of its entity.
type Banner struct{ Seconds float64 }

func (b *Banner) ScriptName() string { return "SwarmBanner" }

func (b *Banner) Handlers() []script.Handler { return []script.Handler{script.On(b.Show)} }

func (b *Banner) Update(ctx script.Context, dt float64) {}

func (b *Banner) Show(ctx script.Context, cried Cried) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetText(cried.Words)
	ctx.SetHidden(false)
	ctx.Animate("fade", b.Seconds, script.EaseIn, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(script.White(), clear, t))
		if t == 1 {
			ctx.SetHidden(true)
		}
	})
}
