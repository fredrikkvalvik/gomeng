package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Spin{Speed: 40} })
}

// Spin turns its entity.
type Spin struct {
	Speed float64 // in degrees per second
}

func (s *Spin) ScriptName() string { return "LooksSpin" }

func (s *Spin) Update(ctx script.Context, dt float64) { ctx.SetRotation(ctx.Rotation() + s.Speed*dt) }
