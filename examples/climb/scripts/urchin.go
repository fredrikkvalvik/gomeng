package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Urchin{} })
}

// Urchin hurts the hero from every side.
type Urchin struct{}

func (u *Urchin) ScriptName() string { return "ClimbUrchin" }

func (u *Urchin) Handlers() []script.Handler { return []script.Handler{script.On(u.Meet)} }

func (u *Urchin) Update(ctx script.Context, dt float64) {}

func (u *Urchin) Meet(ctx script.Context, touched Touched) { ctx.Send(touched.Hero, Hurt{}) }
