package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Bar{Width: 48} })
}

// Bar is a sprite that gets shorter from the right.
type Bar struct {
	Width float64 // of the whole image, in pixels
	Left  float64 // where its left edge is, among what it moves with
}

func (b *Bar) ScriptName() string { return "QuestBar" }

func (b *Bar) Handlers() []script.Handler { return []script.Handler{script.On(b.Fill)} }

func (b *Bar) Update(ctx script.Context, dt float64) {}

func (b *Bar) Fill(ctx script.Context, filled Filled) {
	width := math.Ceil(b.Width * min(max(filled.Part, 0), 1))
	ctx.SetHidden(width == 0)
	ctx.SetScale(script.Vec2{X: width / b.Width, Y: 1})
	ctx.SetPosition(script.Vec2{X: b.Left + width/2, Y: ctx.Position().Y})
}
