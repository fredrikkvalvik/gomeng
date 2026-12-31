package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Castle{} })
}

// Castle shakes when an enemy gets in.
type Castle struct {
	Hurt script.SoundRef // what it sounds like when an enemy gets here

	state castleState
}

type castleState struct{ At script.Vec2 }

func (c *Castle) ScriptName() string { return "Castle" }

func (c *Castle) Handlers() []script.Handler { return []script.Handler{script.On(c.Shake)} }

func (c *Castle) Start(ctx script.Context) { c.state.At = ctx.Position() }

func (c *Castle) Shake(ctx script.Context, gone EnemyGone) {
	if gone.Hurts == 0 {
		return
	}
	sound.Play(ctx, c.Hurt)
	ctx.Animate("shake", 0.4, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetPosition(c.state.At.Add(script.Vec2{X: 0.2 * (1 - t) * math.Sin(t*30)}))
		ctx.SetTint(red.Mix(script.White(), t))
	})
}

func (c *Castle) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Castle) LoadState(data []byte) error { return script.Decode(data, &c.state) }
