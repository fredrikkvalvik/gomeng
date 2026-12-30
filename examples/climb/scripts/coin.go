package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Coin{} })
}

// Coin is there to be taken.
type Coin struct {
	Sound script.SoundRef
	Taken bool
}

func (c *Coin) ScriptName() string { return "Coin" }

func (c *Coin) Handlers() []script.Handler { return []script.Handler{script.On(c.Take)} }

func (c *Coin) Update(ctx script.Context, dt float64) {}

func (c *Coin) Take(ctx script.Context, touched Touched) {
	if c.Taken {
		return
	}
	c.Taken = true
	ctx.Play(c.Sound)
	ctx.Announce(CoinTaken{})
	vanish(ctx, script.Vec2{Y: -0.875}, 0.3)
}
