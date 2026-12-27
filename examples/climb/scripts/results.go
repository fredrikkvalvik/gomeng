package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Results{} })
}

// bestTime is the name of a stored number of seconds.
const bestTime = "best-time"

// Results shows how the run went when it is over.
type Results struct{ Won bool }

func (r *Results) ScriptName() string { return "ClimbResults" }

func (r *Results) Handlers() []script.Handler {
	return []script.Handler{script.On(r.Show), script.On(r.Press), script.On(r.Type)}
}

func (r *Results) Start(ctx script.Context) { ctx.Announce(RunAsked{}) }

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
		ctx.Announce(SceneAsked{Name: "menu"})
	}
}

func (r *Results) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key == script.KeyEnter {
		r.Press(ctx, script.Pressed{Button: "Play again"})
	}
}
