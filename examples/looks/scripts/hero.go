package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
)

func init() {
	script.Register(func() script.Script { return &Hero{Speed: 4} })
}

// Hero walks with the arrow keys or WASD, and not through water, bushes or trees.
type Hero struct {
	Speed float64
}

// The rows of the hero's sheet.
const (
	facingDown = iota
	facingUp
	facingRight
	facingLeft
)

func (h *Hero) ScriptName() string { return "LooksHero" }

func (h *Hero) Update(ctx script.Context, dt float64) {
	way := ctx.Direction("left", "right", "up", "down")
	h.animate(ctx, way)
	if way == (script.Vec2{}) {
		return
	}
	if way, ok := onGrid(ctx, way); ok {
		physics2d.Walk(ctx, way.Unit().Mul(h.Speed*dt))
	}
}

// onGrid turns a direction on the screen into the one that takes the script's entity
// there. In a flat scene they are the same. In an isometric one, right on the screen is
// right and up on the grid.
func onGrid(ctx script.Context, way script.Vec2) (script.Vec2, bool) {
	eye, ok := ctx.Find("Camera")
	if !ok {
		return script.Vec2{}, false
	}
	here := ctx.Position()
	seen, ok := ctx.Convert(here, ctx.ID(), eye.ID())
	if !ok {
		return script.Vec2{}, false
	}
	there, ok := ctx.Convert(seen.Add(way), eye.ID(), ctx.ID())
	return there.Sub(here), ok
}

func (h *Hero) animate(ctx script.Context, way script.Vec2) {
	sprite, ok := script.Get[script.Sprite](ctx)
	if !ok {
		return
	}
	switch {
	case way.X > 0:
		sprite.Direction = facingRight
	case way.X < 0:
		sprite.Direction = facingLeft
	case way.Y > 0:
		sprite.Direction = facingDown
	case way.Y < 0:
		sprite.Direction = facingUp
	}
	if way == (script.Vec2{}) {
		sprite.Play("stand")
	} else {
		sprite.Play("walk")
	}
	script.Set(ctx, sprite)
}
