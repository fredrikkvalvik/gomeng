package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Checkpoint{} })
}

// Checkpoint is a flag that goes up when the hero gets there. The hero comes back
// to the last one.
type Checkpoint struct{ Reached bool }

func (c *Checkpoint) ScriptName() string { return "ClimbCheckpoint" }

func (c *Checkpoint) Handlers() []script.Handler { return []script.Handler{script.On(c.Reach)} }

func (c *Checkpoint) Update(ctx script.Context, dt float64) {}

func (c *Checkpoint) Reach(ctx script.Context, touched Touched) {
	if c.Reached {
		return
	}
	c.Reached = true
	show(ctx, 1, 2, 4)
	ctx.Play("assets/checkpoint.wav")
	ctx.Announce(CheckpointReached{At: ctx.Position()})
}
