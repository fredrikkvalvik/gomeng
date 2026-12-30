package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Tower{Aim: "enemy", Pause: 0.4} })
}

// Tower shoots at the first entity in the group that Aim names.
type Tower struct {
	Aim   string
	Pause float64 // seconds between shots
	Shot  script.TemplateRef
	Bang  script.SoundRef

	loading bool
}

func (t *Tower) ScriptName() string { return "Tower" }

func (t *Tower) Handlers() []script.Handler { return []script.Handler{script.On(t.Load)} }

func (t *Tower) Update(ctx script.Context, dt float64) {
	if t.loading {
		return
	}
	enemies := ctx.Group(t.Aim)
	if len(enemies) == 0 {
		return
	}
	t.loading = true
	ctx.After(t.Pause, Loaded{})
	ctx.Play(t.Bang)
	shot := ctx.Spawn(t.Shot, ctx.Position())
	ctx.Send(shot, Target{Entity: enemies[0].ID()})
}

func (t *Tower) Load(ctx script.Context, loaded Loaded) { t.loading = false }
