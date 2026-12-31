// Package scripts holds scripts for the tests of physics2d.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

// Host returns the scripts of the game.
func Host() *script.Host {
	return script.NewHost(physics2d.New(physics2d.Settings{Gravity: 900, Meter: 32}))
}

func init() {
	script.Register(func() script.Script { return &Ear{} })
	script.Register(func() script.Script { return &Walker{} })
}

// Ear remembers what its entity has touched.
type Ear struct {
	Touched []script.EntityRef
	Parted  []script.EntityRef
	Way     script.Vec2 // the last one
	Speed   float64
	Leaves  bool            // it destroys its entity
	Next    script.SceneRef `optional:"true"` // to go to
}

func (e *Ear) ScriptName() string { return "Ear" }

func (e *Ear) Update(ctx script.Context, dt float64) {
	if e.Leaves {
		ctx.Destroy(ctx.Ref())
	}
	if e.Next.IsSet() {
		ctx.SwitchScene(e.Next)
	}
}

func (e *Ear) Handlers() []script.Handler {
	return []script.Handler{script.On(e.touch), script.On(e.part)}
}

func (e *Ear) touch(ctx script.Context, t physics2d.Touched) {
	e.Touched = append(e.Touched, t.Other)
	e.Way, e.Speed = t.Way, t.Speed
}

func (e *Ear) part(ctx script.Context, p physics2d.Parted) {
	e.Parted = append(e.Parted, p.Other)
}

// Walker falls, and walks at a speed.
type Walker struct {
	Going  script.Vec2 // in a second
	Falls  bool
	Left   bool // what the last Walk ran into
	Right  bool
	Top    bool
	Bottom bool
	On     script.EntityRef `optional:"true"`
	Ground bool             // what OnGround said before that
}

func (w *Walker) ScriptName() string { return "Walker" }

func (w *Walker) Update(ctx script.Context, dt float64) {
	w.Ground = physics2d.OnGround(ctx)
	if w.Falls {
		w.Going.Y = min(w.Going.Y+900*dt, 600)
	}
	hit := physics2d.Walk(ctx, w.Going.Mul(dt))
	if hit.Top || hit.Bottom {
		w.Going.Y = 0
	}
	w.Left, w.Right, w.Top, w.Bottom, w.On = hit.Left, hit.Right, hit.Top, hit.Bottom, script.EntityRef{}
	if hit.On != nil {
		w.On = hit.On.Ref()
	}
}
