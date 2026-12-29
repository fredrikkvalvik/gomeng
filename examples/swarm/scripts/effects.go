package scripts

import (
	"math"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// open shows a window, which fades in.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.15, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(clear.Mix(script.White(), t))
	})
}

// show makes something as large and as clear as a curve says.
func show(e script.Entity, size, fade float64) {
	e.SetScale(script.Vec2{X: size, Y: size})
	e.SetTint(script.Color{R: 1, G: 1, B: 1, A: fade})
}

// inWhite ends the name of an animation that is another one in white.
const inWhite = "-white"

// whiten makes an entity flash. It walks on meanwhile, because the frame stays. A
// Tint cannot do that, because it only makes things darker.
func whiten(e script.Entity, white bool) {
	sprite, _ := script.Get[script.Sprite](e)
	animation := strings.TrimSuffix(sprite.Animation, inWhite)
	if white {
		animation += inWhite
	}
	if sprite.Animation != animation {
		sprite.Animation = animation
		script.Set(e, sprite)
	}
}

// fill shows how full a bar is, by the width of its child Fill, which is anchored
// to the left.
func fill(bar script.Entity, part, width float64) {
	if inside, ok := bar.Child("Fill"); ok {
		panel, _ := script.Get[script.Panel](inside)
		panel.Size.X = math.Round(width * script.Clamp(part, 0, 1))
		script.Set(inside, panel)
	}
}

// write changes the text of what moves with an entity and has a name.
func write(e script.Entity, name, text string) {
	if child, ok := e.Child(name); ok {
		child.SetText(text)
	}
}
