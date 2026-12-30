package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Enemy{Health: 3, Speed: 80, Reward: 1} })
}

// Enemy walks to the right until it has no health left.
type Enemy struct {
	Health int
	Speed  float64 // pixels per second
	Reward int     // gold for who beats it
	Hurt   script.SoundRef
	Beaten script.SoundRef
}

func (e *Enemy) ScriptName() string { return "Enemy" }

func (e *Enemy) Handlers() []script.Handler {
	return []script.Handler{script.On(e.TakeDamage)}
}

func (e *Enemy) Update(ctx script.Context, dt float64) {
	at := ctx.Position()
	at.X += e.Speed * dt
	if at.X > 660 {
		at.X = -20 // off the right edge, so it comes back on the left
	}
	ctx.SetPosition(at)
}

func (e *Enemy) TakeDamage(ctx script.Context, damage Damage) {
	if e.Health <= 0 {
		return // several shots can hit at once
	}
	e.Health -= damage.Amount
	if e.Health <= 0 {
		ctx.Announce(EnemyDied{Reward: e.Reward})
		ctx.Play(e.Beaten)
		ctx.Destroy(ctx.ID())
		return
	}
	ctx.Play(e.Hurt)
	red := script.Color{R: 1, G: 0.2, B: 0.2, A: 1}
	ctx.Animate("flash", 0.2, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(red.Mix(script.White(), t))
	})
}
