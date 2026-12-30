package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Ending{} })
}

// Ending is the window that says if the player has won.
type Ending struct {
	Win, Lose    script.SoundRef
	Again, Leave script.EntityRef // its buttons
	Game, Menu   script.SceneRef  // where they go
}

func (e *Ending) ScriptName() string { return "Ending" }

func (e *Ending) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Open), script.On(e.Press)}
}

func (e *Ending) Update(ctx script.Context, dt float64) {}

func (e *Ending) Open(ctx script.Context, ended RunEnded) {
	if ended.Won {
		write(ctx, "Title", "You have won!")
		write(ctx, "Words", "The ogre king is beaten, and the castle stands.")
		ctx.Play(e.Win)
	} else {
		write(ctx, "Title", "You have lost")
		write(ctx, "Words", fmt.Sprintf("The castle fell in wave %d of %d.", ended.Wave, len(waves)))
		ctx.Play(e.Lose)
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
