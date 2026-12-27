package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Journey{Seconds: 0.25} })
}

// Journey takes the hero from scene to scene. It is on a curtain in the global
// scene, which hides the change. The Window in it, named Shield, keeps keys from
// everybody while the curtain closes.
type Journey struct {
	Seconds  float64 // for the curtain to close, and to open again
	Entrance string  // where the hero is to come in
}

func (j *Journey) ScriptName() string { return "Journey" }

func (j *Journey) Handlers() []script.Handler {
	return []script.Handler{script.On(j.Travel), script.On(j.Tell)}
}

func (j *Journey) Update(ctx script.Context, dt float64) {}

func (j *Journey) Travel(ctx script.Context, asked TravelAsked) {
	j.Entrance = asked.Entrance
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.Announce(Opened{Window: ctx.ID()})
	shield(ctx, true)
	ctx.SetTint(clear)
	ctx.SetHidden(false)
	ctx.Animate("curtain", j.Seconds, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(clear, script.White(), t))
		if t < 1 {
			return
		}
		ctx.Announce(Closed{Window: ctx.ID()})
		shield(ctx, false)
		ctx.SwitchScene(asked.Scene)
		ctx.Animate("open", 2*j.Seconds, script.EaseIn, func(ctx script.Context, t float64) {
			ctx.SetTint(script.MixColor(script.White(), clear, t))
			ctx.SetHidden(t == 1)
		})
	})
}

func (j *Journey) Tell(ctx script.Context, started PlaceStarted) {
	ctx.Announce(CameIn{Entrance: j.Entrance})
}

func shield(ctx script.Context, up bool) {
	if window, ok := ctx.Child("Shield"); ok {
		window.SetHidden(!up)
	}
}
