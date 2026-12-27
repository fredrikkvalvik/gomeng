package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Goal{} })
}

// Goal ends the level when the hero gets there.
type Goal struct{ Reached bool }

func (g *Goal) ScriptName() string { return "ClimbGoal" }

func (g *Goal) Handlers() []script.Handler { return []script.Handler{script.On(g.Reach)} }

func (g *Goal) Update(ctx script.Context, dt float64) {}

func (g *Goal) Reach(ctx script.Context, touched Touched) {
	if g.Reached {
		return
	}
	g.Reached = true
	ctx.Play("assets/goal.wav")
	ctx.Announce(GoalReached{})
}
