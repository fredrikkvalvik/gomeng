package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Burst{Seconds: 0.4} })
}

// burstImage is how far a frame of assets/burst.png reaches, in pixels.
const burstImage = 16

// Burst is what is seen of a blast. It goes away when its frames have played.
type Burst struct{ Seconds float64 }

func (b *Burst) ScriptName() string { return "DefenseBurst" }

func (b *Burst) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Fill), script.On(b.Leave)}
}

func (b *Burst) Start(ctx script.Context) { ctx.After(b.Seconds, BurstOver{}) }

func (b *Burst) Update(ctx script.Context, dt float64) {}

func (b *Burst) Fill(ctx script.Context, grow Grow) {
	ctx.SetScale(script.Vec2{X: grow.Radius / burstImage, Y: grow.Radius / burstImage})
	if grow.Cold {
		sprite := ctx.Sprite()
		sprite.First = sprite.Frames // the cold one follows the hot one in the sheet
		ctx.SetSprite(sprite)
	}
}

func (b *Burst) Leave(ctx script.Context, over BurstOver) { ctx.Destroy(ctx.ID()) }
