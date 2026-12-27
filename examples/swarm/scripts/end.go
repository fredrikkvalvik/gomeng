package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &End{} })
}

// End is the window with the result of a run.
type End struct{}

func (e *End) ScriptName() string { return "SwarmEnd" }

func (e *End) Update(ctx script.Context, dt float64) {}

func (e *End) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Open), script.On(e.Press), script.On(e.Type)}
}

func (e *End) Open(ctx script.Context, ended RunEnded) {
	r := ended.Result
	title, sound := "The swarm got you", "assets/lost.wav"
	if r.Won {
		title, sound = "You have beaten the Reaper!", "assets/won.wav"
	}
	write(ctx, "Title", title)
	write(ctx, "Result", fmt.Sprintf("Time %s\nLevel %d\nBeaten %d", clock(r.Seconds), r.Level, r.Beaten))
	var best Result
	if ctx.Recall(bestResult, &best) {
		words := "Best: " + best.words()
		if best == r {
			words = "That is your best run!"
		}
		write(ctx, "Best", words)
	}
	ctx.SetSpeed(0)
	ctx.Play(sound)
	open(ctx)
}

func (e *End) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Play again":
		ctx.SwitchScene("main")
	case "Main menu":
		ctx.SwitchScene("menu")
	}
}

func (e *End) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key == script.KeyEnter && !ctx.Hidden() {
		ctx.SwitchScene("main")
	}
}
