package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Tower{Aim: "Enemy", Pause: 0.4} })
}

// Tower shoots at the first entity with the name in Aim.
type Tower struct {
	Aim   string
	Pause float64 // seconds between shots

	loading bool
}

func (t *Tower) ScriptName() string { return "Tower" }

func (t *Tower) Handlers() []script.Handler { return []script.Handler{script.On(t.Load)} }

func (t *Tower) Update(ctx script.Context, dt float64) {
	if t.loading {
		return
	}
	enemy, ok := ctx.Find(t.Aim)
	if !ok {
		return
	}
	t.loading = true
	ctx.After(t.Pause, Loaded{})
	ctx.Play("assets/shot.wav")
	shot := ctx.Spawn("shot", ctx.Position())
	ctx.Send(shot, Target{Entity: enemy.ID()})
}

func (t *Tower) Load(ctx script.Context, loaded Loaded) { t.loading = false }
