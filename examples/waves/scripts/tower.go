package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Tower{Aim: "Enemy", Pause: 0.4} })
}

// Tower shoots at the first entity with the name in Aim.
type Tower struct {
	Aim   string
	Pause float64 // seconds between shots

	wait float64
}

func (t *Tower) ScriptName() string { return "Tower" }

func (t *Tower) Update(ctx script.Context, dt float64) {
	t.wait -= dt
	if t.wait > 0 {
		return
	}
	enemy, ok := ctx.Find(t.Aim)
	if !ok {
		return
	}
	t.wait = t.Pause
	shot := ctx.Spawn("shot", ctx.Position())
	ctx.Send(shot, Target{Entity: enemy.ID()})
}
