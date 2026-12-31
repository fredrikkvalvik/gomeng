package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Ending{} })
}

// Ending is the window that says if the player has won.
type Ending struct {
	Win, Lose    script.SoundRef  // what the end of a run sounds like
	Title, Words script.EntityRef // a text that says how the run went
	Again, Leave script.EntityRef // a button of this window
	Game, Menu   script.SceneRef  // the scene that one of the buttons opens
}

func (e *Ending) ScriptName() string { return "Ending" }

func (e *Ending) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Open), script.On(e.Press)}
}

func (e *Ending) Open(ctx script.Context, ended RunEnded) {
	if ended.Won {
		write(ctx, e.Title, "You have won!")
		write(ctx, e.Words, "The ogre king is beaten, and the castle stands.")
		sound.Play(ctx, e.Win)
	} else {
		write(ctx, e.Title, "You have lost")
		write(ctx, e.Words, fmt.Sprintf("The castle fell in wave %d of %d.", ended.Wave, len(waves)))
		sound.Play(ctx, e.Lose)
	}
	open(ctx)
}

func (e *Ending) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case e.Again:
		ctx.SwitchScene(e.Game)
	case e.Leave:
		ctx.SwitchScene(e.Menu)
	}
}
