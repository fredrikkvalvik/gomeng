package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

func init() {
	script.Register(func() script.Script { return &Hero{Speed: 4.7, Reach: 0.8} })
}

// heroName is the name of the hero's entity.
const heroName = "Hero"

// The rows of the hero's sheet. Each has four frames.
const (
	facingDown = iota
	facingUp
	facingRight
	facingLeft
)

// Hero walks with the arrow keys or WASD, and uses what is in front.
type Hero struct {
	Speed  float64 // units per second
	Reach  float64 // how far away the middle of a thing in front may be
	Facing int

	state heroState
}

type heroState struct{ InReach string } // the ID of what can be used now

func (h *Hero) ScriptName() string { return "Hero" }

func (h *Hero) Handlers() []script.Handler { return []script.Handler{script.On(h.Act)} }

func (h *Hero) Start(ctx script.Context) {
	stand(ctx, ctx.Position())
	look(ctx)
}

func (h *Hero) Update(ctx script.Context, dt float64) {
	solid := solidThings(ctx)
	way := wanted(ctx)
	h.walk(ctx, solid, script.Vec2{X: way.X * h.Speed * dt, Y: way.Y * h.Speed * dt})
	h.animate(ctx, way)
	h.lookAhead(ctx, solid)
	look(ctx)
}

// wanted returns which way the player wants to go. It is as fast at a slant.
func wanted(ctx script.Context) script.Vec2 {
	var way script.Vec2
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
	if way.X != 0 && way.Y != 0 {
		way.X, way.Y = way.X*math.Sqrt2/2, way.Y*math.Sqrt2/2
	}
	return way
}

// walk moves the hero, who slides along what is in the way.
func (h *Hero) walk(ctx script.Context, solid []script.Entity, move script.Vec2) {
	place, ok := ctx.Find(mapName)
	if !ok {
		return
	}
	tiles, ok := place.Map()
	if !ok {
		return
	}
	walls := ground(tiles)
	for _, other := range solid {
		walls.Boxes = append(walls.Boxes, thing.At(other.Position()))
	}
	stand(ctx, collision.Move(walls, feet, ctx.Position(), move).Position)
}

func (h *Hero) animate(ctx script.Context, way script.Vec2) {
	switch {
	case way.X > 0:
		h.Facing = facingRight
	case way.X < 0:
		h.Facing = facingLeft
	case way.Y > 0:
		h.Facing = facingDown
	case way.Y < 0:
		h.Facing = facingUp
	}
	sprite, _ := script.Get[script.Sprite](ctx)
	frames := 4
	if way == (script.Vec2{}) {
		frames = 1
	}
	if first := 4 * h.Facing; sprite.First != first || sprite.Frames != frames {
		sprite.First, sprite.Frames, sprite.Frame = first, frames, 0
		script.Set(ctx, sprite)
	}
}

// lookAhead finds what the hero could use, and shows a sign above it.
func (h *Hero) lookAhead(ctx script.Context, solid []script.Entity) {
	at := ctx.Position()
	ahead := at
	switch h.Facing {
	case facingDown:
		ahead.Y += 0.75
	case facingUp:
		ahead.Y -= 0.75
	case facingRight:
		ahead.X += 0.75
	case facingLeft:
		ahead.X -= 0.75
	}
	h.state.InReach = ""
	nearest, above := h.Reach, script.Vec2{}
	for _, other := range solid {
		p := other.Position()
		if away := math.Hypot(p.X-ahead.X, p.Y-ahead.Y); away < nearest {
			nearest, h.state.InReach = away, other.ID()
			above = script.Vec2{X: p.X - at.X, Y: p.Y - at.Y - 0.9375}
		}
	}
	sign, ok := ctx.Child("Hint")
	if !ok {
		return
	}
	sign.SetPosition(above)
	if hidden := h.state.InReach == ""; sign.Hidden() != hidden {
		sign.SetHidden(hidden)
	}
}

func (h *Hero) Act(ctx script.Context, asked ActAsked) {
	if h.state.InReach != "" {
		ctx.Send(h.state.InReach, Used{})
	}
}

func (h *Hero) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Hero) LoadState(data []byte) error { return script.Decode(data, &h.state) }
