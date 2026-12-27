package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// open shows a window, which fades in.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.2, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(clear, script.White(), t))
	})
}

// vanish fades an entity out while it moves a little, and removes it.
func vanish(ctx script.Context, move script.Vec2, seconds float64) {
	from, clear := ctx.Position(), script.Color{R: 1, G: 1, B: 1, A: 0}
	to := script.Vec2{X: from.X + move.X, Y: from.Y + move.Y}
	ctx.Animate("vanish", seconds, script.EaseOut, func(ctx script.Context, t float64) {
		ctx.SetPosition(script.MixVec2(from, to, t))
		ctx.SetTint(script.MixColor(script.White(), clear, t))
		if t == 1 {
			ctx.Destroy(ctx.ID())
		}
	})
}

// show plays a row of a sprite's sheet. It leaves a row alone that plays
// already, or that would start over on every update.
func show(ctx script.Context, first, frames int, rate float64) {
	sprite, _ := script.Get[script.Sprite](ctx)
	if sprite.First == first && sprite.Frames == frames {
		return
	}
	sprite.First, sprite.Frame, sprite.Frames, sprite.Rate = first, 0, frames, rate
	script.Set(ctx, sprite)
}

// face mirrors an entity, so that it looks to the left (-1) or the right (1).
func face(ctx script.Context, side float64) {
	if ctx.Scale().X != side {
		ctx.SetScale(script.Vec2{X: side, Y: 1})
	}
}
