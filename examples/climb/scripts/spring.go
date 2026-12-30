package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Spring{Speed: 26.25} })
}

// Spring throws the hero up, higher than it can jump.
type Spring struct {
	Speed float64 // units per second
	Sound script.SoundRef
}

func (s *Spring) ScriptName() string { return "Spring" }

func (s *Spring) Handlers() []script.Handler { return []script.Handler{script.On(s.Throw)} }

func (s *Spring) Update(ctx script.Context, dt float64) {}

func (s *Spring) Throw(ctx script.Context, touched Touched) {
	if !touched.Falling {
		return // it has just been thrown
	}
	ctx.Send(touched.Hero, Bounced{Speed: s.Speed})
	ctx.Play(s.Sound)
	sprite, _ := script.Get[script.Sprite](ctx)
	sprite.Play("throw")
	sprite.Frame = 0 // it may still play from the last time
	script.Set(ctx, sprite)
}
