package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// open shows a window, which fades in and gets the keys from now on.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.12, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(clear, script.White(), t))
	})
	ctx.Announce(Opened{Window: ctx.ID()})
	ctx.Send(ctx.ID(), Refreshed{})
}

// shut hides a window. The one below gets the keys again.
func shut(ctx script.Context) {
	ctx.SetHidden(true)
	ctx.Announce(Closed{Window: ctx.ID()})
}

// write sets the text of something in a window.
func write(ctx script.Context, name, text string) {
	if words, ok := ctx.Child(name); ok {
		words.SetText(text)
	}
}

// offer shows an option with a text, or hides it if there is none.
func offer(ctx script.Context, name, text string) {
	if option, ok := ctx.Child(name); ok {
		option.SetText(text)
		option.SetHidden(text == "")
		option.SetDisabled(false)
	}
}
