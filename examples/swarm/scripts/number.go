package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Number{Seconds: 0.45, Rise: 12} })
}

// Number shows for a moment how much a hit has hurt.
type Number struct {
	Seconds float64
	Rise    float64 // pixels
}

func (n *Number) ScriptName() string { return "SwarmNumber" }

func (n *Number) Handlers() []script.Handler { return []script.Handler{script.On(n.Write)} }

func (n *Number) Start(ctx script.Context) {
	from := ctx.Position()
	to := script.Vec2{X: from.X, Y: from.Y - n.Rise}
	ctx.Animate("rise", n.Seconds, script.EaseOut, func(ctx script.Context, t float64) {
		ctx.SetPosition(script.MixVec2(from, to, t))
		if t == 1 {
			ctx.Destroy(ctx.ID())
		}
	})
}

func (n *Number) Update(ctx script.Context, dt float64) {}

func (n *Number) Write(ctx script.Context, written Written) { ctx.SetText(written.Text) }
