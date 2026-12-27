package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Ending{} })
}

// Ending is the window that says if the player has won.
type Ending struct{}

func (e *Ending) ScriptName() string { return "DefenseEnding" }

func (e *Ending) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Open), script.On(e.Press)}
}

func (e *Ending) Update(ctx script.Context, dt float64) {}

func (e *Ending) Open(ctx script.Context, ended RunEnded) {
	if ended.Won {
		write(ctx, "Title", "You have won!")
		write(ctx, "Words", "The ogre king is beaten, and the castle stands.")
		ctx.Play("assets/win.wav")
	} else {
		write(ctx, "Title", "You have lost")
		write(ctx, "Words", fmt.Sprintf("The castle fell in wave %d of %d.", ended.Wave, len(waves)))
		ctx.Play("assets/lose.wav")
	}
	open(ctx)
}

func (e *Ending) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Play again":
		ctx.SwitchScene("main")
	case "Main menu":
		ctx.SwitchScene("menu")
	}
}
