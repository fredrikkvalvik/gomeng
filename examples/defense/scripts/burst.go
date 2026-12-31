package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Burst{Seconds: 0.4} })
}

// burstImage is how far a frame of the sheet burst reaches, in units.
const burstImage = 1

// Burst is what is seen of a blast. It goes away when its frames have played.
type Burst struct {
	Seconds float64             // how long it can be seen
	Cold    script.AnimationRef // what it looks like if it makes enemies slow, instead of its Sprite
}

func (b *Burst) ScriptName() string { return "Burst" }

func (b *Burst) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Fill), script.On(b.Leave)}
}

func (b *Burst) Start(ctx script.Context) { ctx.After(b.Seconds, BurstOver{}) }

func (b *Burst) Fill(ctx script.Context, grow Grow) {
	ctx.SetScale(script.Vec2{X: grow.Radius / burstImage, Y: grow.Radius / burstImage})
	if grow.Cold {
		sprite, _ := script.Get[script.Sprite](ctx)
		sprite.Animation = b.Cold // from the frame that it has got to
		script.Set(ctx, sprite)
	}
}

func (b *Burst) Leave(ctx script.Context, over BurstOver) { ctx.Destroy(ctx.Ref()) }
