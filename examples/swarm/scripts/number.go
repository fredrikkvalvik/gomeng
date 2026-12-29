package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script {
		return &Number{
			Seconds: 0.45, Rise: 0.75,
			Size: script.Curve{{Value: 0.5}, {At: 0.25, Value: 1.3}, {At: 0.5, Value: 1}, {At: 1, Value: 1}},
			Fade: script.Curve{{Value: 1}, {At: 0.6, Value: 1}, {At: 1}},
		}
	})
}

// Number shows for a moment how much a hit has hurt.
type Number struct {
	Seconds float64
	Rise    float64      // units
	Size    script.Curve // how large it is meanwhile; 1 is normal
	Fade    script.Curve // how much of it there is to see, from 0 to 1
}

func (n *Number) ScriptName() string { return "Number" }

func (n *Number) Handlers() []script.Handler { return []script.Handler{script.On(n.Write)} }

func (n *Number) Start(ctx script.Context) {
	from := ctx.Position()
	to := script.Vec2{X: from.X, Y: from.Y - n.Rise}
	ctx.Animate("rise", n.Seconds, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetPosition(from.Mix(to, script.EaseOut(t)))
		show(ctx, n.Size.At(t), n.Fade.At(t))
		if t == 1 {
			ctx.Destroy(ctx.ID())
		}
	})
}

func (n *Number) Update(ctx script.Context, dt float64) {}

func (n *Number) Write(ctx script.Context, written Written) { ctx.SetText(written.Text) }
