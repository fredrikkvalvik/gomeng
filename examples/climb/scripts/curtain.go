package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Curtain{Seconds: 0.25} })
}

// Curtain covers the screen while the game goes to another scene. It is in the
// global scene, or it would be gone halfway.
type Curtain struct {
	Seconds float64 // to close, and to open again
	Closing bool
}

func (c *Curtain) ScriptName() string { return "ClimbCurtain" }

func (c *Curtain) Handlers() []script.Handler { return []script.Handler{script.On(c.Leave)} }

func (c *Curtain) Update(ctx script.Context, dt float64) {}

func (c *Curtain) Leave(ctx script.Context, asked SceneAsked) {
	if c.Closing {
		return
	}
	c.Closing = true
	ctx.SetHidden(false)
	ctx.Animate("curtain", c.Seconds, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: t})
		if t == 1 {
			c.Closing = false
			ctx.SwitchScene(asked.Name)
			c.open(ctx)
		}
	})
}

func (c *Curtain) open(ctx script.Context) {
	ctx.Animate("curtain", c.Seconds, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: 1 - t})
		ctx.SetHidden(t == 1)
	})
}
