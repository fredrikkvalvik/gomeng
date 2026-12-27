package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// The buttons that several windows have.
const (
	next = "Next" // if there is nothing to choose
	back = "Back"
)

// goesBack says if a key is one that leaves this window. It is not if the window
// is hidden: while none is open, all scripts get the keys.
func goesBack(ctx script.Context, key script.Key) bool {
	return !ctx.Hidden() && (key == script.KeyEscape || key == script.KeyBackspace)
}

// open shows a window, which fades in.
func open(ctx script.Context) {
	clear := script.Color{R: 1, G: 1, B: 1, A: 0}
	ctx.SetHidden(false)
	ctx.SetTint(clear)
	ctx.Animate("fade", 0.12, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(clear, script.White(), t))
	})
	ctx.Announce(Opened{Window: ctx.ID()})
}

// shut hides a window.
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
