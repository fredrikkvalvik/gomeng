package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Ending{} })
}

// Ending is the window of the last scene.
type Ending struct {
	Tune script.Ref[Tune]
	Bell script.SoundRef
	Menu script.SceneRef // the main menu
}

func (e *Ending) ScriptName() string { return "Ending" }

func (e *Ending) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Follow), script.On(e.Press)}
}

// Start also removes the saved game, because there is nothing left to continue.
func (e *Ending) Start(ctx script.Context) {
	ctx.DeleteGame(savedGame)
	ctx.Announce(StoryAsked{From: ctx.ID()})
	ctx.Announce(TuneAsked{Tune: e.Tune})
	ctx.Play(e.Bell)
	open(ctx)
}

func (e *Ending) Update(ctx script.Context, dt float64) {}

func (e *Ending) Follow(ctx script.Context, changed StoryChanged) {
	write(ctx, "Score", fmt.Sprintf("You ended at level %d with %d coins.", changed.Tale.Level, changed.Tale.Coins))
}

func (e *Ending) Press(ctx script.Context, pressed script.Pressed) {
	ctx.Announce(TravelAsked{Scene: e.Menu})
}
