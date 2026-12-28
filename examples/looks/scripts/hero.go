package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

func init() {
	script.Register(func() script.Script { return &Hero{Speed: 4, Feet: script.Vec2{Y: 0.275}} })
}

// Hero walks with the arrow keys or WASD, and not through water, bushes or trees.
type Hero struct {
	Speed float64
	Feet  script.Vec2 `gizmo:"point"` // the middle of what bumps into things, from its position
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
	way := h.way(ctx)
	h.animate(ctx, way)
	ground, ok := tiles(ctx, "Map")
	if !ok || way == (script.Vec2{}) {
		return
	}
	way, ok = onGrid(ctx, way)
	if !ok {
		return
	}
	step := h.Speed * dt / math.Hypot(way.X, way.Y)
	feet := collision.Box{
		Min: script.Vec2{X: h.Feet.X - 0.25, Y: h.Feet.Y - 0.175},
		Max: script.Vec2{X: h.Feet.X + 0.25, Y: h.Feet.Y + 0.175},
	}
	walls := collision.Walls{Maps: []script.Map{ground}, Solid: []string{"solid"}, Edges: collision.AllEdges}
	if trees, ok := tiles(ctx, "Trees"); ok {
		walls.Maps = append(walls.Maps, trees)
	}
	ctx.SetPosition(collision.Move(walls, feet, ctx.Position(), script.Vec2{X: way.X * step, Y: way.Y * step}).Position)
}

// way returns where the user wants to go on the screen.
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
	there, ok := ctx.Convert(script.Vec2{X: seen.X + way.X, Y: seen.Y + way.Y}, eye.ID(), ctx.ID())
	return script.Vec2{X: there.X - here.X, Y: there.Y - here.Y}, ok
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
