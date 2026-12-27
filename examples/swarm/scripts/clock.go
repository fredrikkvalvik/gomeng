package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Clock{} })
}

// Clock shows how long the run has been, in the Text of its entity.
type Clock struct{}

func (c *Clock) ScriptName() string { return "SwarmClock" }

func (c *Clock) Handlers() []script.Handler { return []script.Handler{script.On(c.Show)} }

func (c *Clock) Update(ctx script.Context, dt float64) {}

func (c *Clock) Show(ctx script.Context, passed SecondPassed) { ctx.SetText(clock(passed.Seconds)) }
