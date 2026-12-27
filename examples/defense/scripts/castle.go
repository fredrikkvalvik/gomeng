package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Castle{} })
}

// Castle shakes when an enemy gets in.
type Castle struct{ state castleState }

type castleState struct{ At script.Vec2 }

func (c *Castle) ScriptName() string { return "DefenseCastle" }

func (c *Castle) Handlers() []script.Handler { return []script.Handler{script.On(c.Shake)} }

func (c *Castle) Start(ctx script.Context) { c.state.At = ctx.Position() }

func (c *Castle) Update(ctx script.Context, dt float64) {}

func (c *Castle) Shake(ctx script.Context, gone EnemyGone) {
	if gone.Hurts == 0 {
		return
	}
	ctx.Play("assets/hurt.wav")
	ctx.Animate("shake", 0.4, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetPosition(script.Vec2{X: c.state.At.X + 3*(1-t)*math.Sin(t*30), Y: c.state.At.Y})
		ctx.SetTint(script.MixColor(red, script.White(), t))
	})
}

func (c *Castle) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Castle) LoadState(data []byte) error { return script.Decode(data, &c.state) }
