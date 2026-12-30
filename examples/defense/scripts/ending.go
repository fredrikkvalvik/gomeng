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
	Win, Lose    script.SoundRef
	Title, Words script.EntityRef
	Again, Leave script.EntityRef // its buttons
	Game, Menu   script.SceneRef  // where they go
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
