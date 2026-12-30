package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Results{Moment: 0.4} })
}

// bestTime is the name of a stored number of seconds.
const bestTime = "best-time"

// Results shows how the run went when it is over. Its buttons can be pressed after
// a moment: Space presses them too, and the player may still want to jump.
type Results struct {
	Won    bool
	Moment float64 // in seconds
	Menu   script.SceneRef
}

func (r *Results) ScriptName() string { return "Results" }

func (r *Results) Handlers() []script.Handler {
	return []script.Handler{script.On(r.Show), script.On(r.Press), script.On(r.Allow)}
}

func (r *Results) Start(ctx script.Context) {
	ctx.Announce(RunAsked{})
	r.enable(ctx, false)
	ctx.After(r.Moment, ButtonsDue{})
}

func (r *Results) Allow(ctx script.Context, due ButtonsDue) { r.enable(ctx, true) }

func (r *Results) enable(ctx script.Context, enabled bool) {
	for _, name := range []string{"Play again", "Main menu"} {
		if button, ok := ctx.Child(name); ok {
			button.SetDisabled(!enabled)
		}
	}
}

func (r *Results) Update(ctx script.Context, dt float64) {}

// Show also remembers the best time. That is not part of a saved game, so a new
// run does not forget it.
func (r *Results) Show(ctx script.Context, run RunChanged) {
	write(ctx, "Time", "Time: "+clock(run.Seconds))
	write(ctx, "Coins", fmt.Sprintf("Coins: %d of %d", run.Coins, run.Most))
	write(ctx, "Deaths", fmt.Sprintf("Deaths: %d", run.Deaths))
	if !r.Won {
		return
	}
	ctx.DeleteGame(savedRun) // there is nothing to go on with
	best := 0.0
	if ctx.Recall(bestTime, &best) && best <= run.Seconds {
		write(ctx, "Best", "Best time: "+clock(best))
		return
	}
	ctx.Store(bestTime, run.Seconds)
	write(ctx, "Best", "A new best time!")
}

func (r *Results) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Play again":
		ctx.Announce(RunBegun{})
	case "Main menu":
		ctx.Announce(SceneAsked{Scene: r.Menu})
	}
}
