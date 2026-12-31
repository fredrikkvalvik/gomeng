package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/saves"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Results{Moment: 2} })
}

// bestTime is the name of a stored number of seconds that were left.
const bestTime = "best-left"

// Results is a window that shows how the day ended, a moment after it did.
type Results struct {
	Moment float64         // how long it takes from the end of the day until this shows, in seconds
	Won    script.SoundRef // what it sounds like if everybody is home
	Lost   script.SoundRef // what it sounds like if the day is lost
	Again  script.SceneRef // the scene that SailAgain opens
	Menu   script.SceneRef // the scene that Leave opens

	SailAgain, Leave   script.EntityRef // a button of this window
	Title, Words, Best script.EntityRef // a text that says how the day went

	Over DayOver
}

func (r *Results) ScriptName() string { return "Results" }

func (r *Results) Handlers() []script.Handler {
	return []script.Handler{script.On(r.Wait), script.On(r.Show), script.On(r.Press)}
}

func (r *Results) Wait(ctx script.Context, over DayOver) {
	r.Over = over
	ctx.After(r.Moment, ResultDue{})
}

func (r *Results) Show(ctx script.Context, due ResultDue) {
	title, words, tune := "The sun has set", "It is too dark to go on.", r.Lost
	switch {
	case r.Over.Won:
		title, words, tune = "Everybody is home!", "Time left: "+clock(r.Over.Left), r.Won
		best := 0.0
		if !saves.Recall(ctx, bestTime, &best) || best < r.Over.Left {
			best = r.Over.Left
			saves.Store(ctx, bestTime, best)
		}
		write(ctx, r.Best, "Best: "+clock(best))
	case r.Over.Sunk:
		title, words = "The boat has sunk", "Keep away from rocks and whales."
	}
	write(ctx, r.Title, title)
	write(ctx, r.Words, words)
	if !r.Over.Won {
		write(ctx, r.Best, fmt.Sprintf("%d of %d people got home.", r.Over.Landed, r.Over.All))
	}
	sound.Play(ctx, tune)
	open(ctx)
}

func (r *Results) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case r.SailAgain:
		ctx.Announce(SceneAsked{Scene: r.Again})
	case r.Leave:
		ctx.Announce(SceneAsked{Scene: r.Menu})
	}
}
