package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// open shows a window, which fades in.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.15, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(clear, script.White(), t))
	})
}

// whiten makes an entity flash: its sheet has the same frames in white after
// the others. A Tint cannot do that, because it only makes things darker.
func whiten(e script.Entity, white bool) {
	sprite := e.Sprite()
	first := 0
	if white {
		first = sprite.Frames
	}
	if sprite.First != first {
		sprite.First = first
		e.SetSprite(sprite)
	}
}

// fill shows how full a bar is. Its child Fill is one pixel that is stretched
// over a part of the width, and the bar's entity is in the middle.
func fill(bar script.Entity, part, width float64) {
	pixel, ok := bar.Child("Fill")
	if !ok {
		return
	}
	wide := float64(int(width*min(max(part, 0), 1) + 0.5))
	pixel.SetScale(script.Vec2{X: wide, Y: pixel.Scale().Y})
	pixel.SetPosition(script.Vec2{X: (wide - width) / 2, Y: pixel.Position().Y})
}

// write changes the text of what moves with an entity and has a name.
func write(e script.Entity, name, text string) {
	if child, ok := e.Child(name); ok {
		child.SetText(text)
	}
}
