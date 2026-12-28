package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

func init() {
	script.Register(func() script.Script { return &Hero{Speed: 4} })
}

// Hero walks with the arrow keys or WASD, and not through water, bushes or trees.
type Hero struct{ Speed float64 }

// feet is the part of the hero that bumps into things.
var feet = collision.Box{Min: script.Vec2{X: -0.25, Y: 0.1}, Max: script.Vec2{X: 0.25, Y: 0.45}}

// The rows of the hero's sheet.
const (
	facingDown = iota
	facingUp
	facingRight
	facingLeft
)

func (h *Hero) ScriptName() string { return "LooksHero" }

func (h *Hero) Update(ctx script.Context, dt float64) {
	way := h.way(ctx)
	h.animate(ctx, way)
	ground, ok := tiles(ctx, "Map")
	if !ok || way == (script.Vec2{}) {
		return
	}
	step := h.Speed * dt / math.Hypot(way.X, way.Y)
	walls := collision.Walls{Maps: []script.Map{ground}, Solid: []string{"solid"}, Edges: collision.AllEdges}
	if trees, ok := tiles(ctx, "Trees"); ok {
		walls.Maps = append(walls.Maps, trees)
	}
	ctx.SetPosition(collision.Move(walls, feet, ctx.Position(), script.Vec2{X: way.X * step, Y: way.Y * step}).Position)
}

// way returns where the user wants to go.
func (h *Hero) way(ctx script.Context) (way script.Vec2) {
	if ctx.KeyHeld(script.KeyLeft) || ctx.KeyHeld("A") {
		way.X--
	}
	if ctx.KeyHeld(script.KeyRight) || ctx.KeyHeld("D") {
		way.X++
	}
	if ctx.KeyHeld(script.KeyUp) || ctx.KeyHeld("W") {
		way.Y--
	}
	if ctx.KeyHeld(script.KeyDown) || ctx.KeyHeld("S") {
		way.Y++
	}
	return way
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
