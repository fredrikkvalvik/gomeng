package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// glide moves an entity to a place among what it moves with.
func glide(ctx script.Context, to script.Vec2, seconds float64) {
	from := ctx.Position()
	ctx.Animate("glide", seconds, script.EaseOut, func(ctx script.Context, t float64) {
		ctx.SetPosition(script.MixVec2(from, to, t))
	})
}

// open shows a window, which fades in.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.2, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(clear, script.White(), t))
	})
}
