package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// open shows a window, which fades in.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.2, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(clear.Mix(script.White(), t))
	})
}

// write changes the text of an entity.
func write(ctx script.Context, on script.EntityRef, words string) {
	if label, ok := ctx.Entity(on); ok {
		label.SetText(words)
	}
}

// frame shows a frame of the sheet of an entity.
func frame(ctx script.Context, on script.EntityRef, number int) {
	if e, ok := ctx.Entity(on); ok {
		sprite, _ := script.Get[script.Sprite](e)
		sprite.Frame = number
		script.Set(e, sprite)
	}
}

// clock writes seconds the way a clock does.
func clock(seconds float64) string {
	return fmt.Sprintf("%d:%02d", int(seconds)/60, int(seconds)%60)
}
