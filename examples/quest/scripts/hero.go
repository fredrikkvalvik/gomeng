package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Hero{Speed: 75, Reach: 13} })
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
	Speed  float64 // pixels per second
	Reach  float64 // how far away the middle of a thing in front may be, in pixels
	Facing int

	state heroState
}

type heroState struct{ InReach string } // the ID of what can be used now

func (h *Hero) ScriptName() string { return "QuestHero" }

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

// walk tries each direction by itself, so that the hero slides along a wall.
func (h *Hero) walk(ctx script.Context, solid []script.Entity, move script.Vec2) {
	place, ok := ctx.Find(mapName)
	if !ok {
		return
	}
	tiles, ok := place.Map()
	if !ok {
		return
	}
	at := ctx.Position()
	stuck := inTheWay(solid, at) // then it must be possible to get out
	free := func(to script.Vec2) bool { return canStand(tiles, to) && (stuck || !inTheWay(solid, to)) }
	if to := (script.Vec2{X: at.X + move.X, Y: at.Y}); move.X != 0 && free(to) {
		at = to
	}
	if to := (script.Vec2{X: at.X, Y: at.Y + move.Y}); move.Y != 0 && free(to) {
		at = to
	}
	stand(ctx, at)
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
	sprite, frames := ctx.Sprite(), 4
	if way == (script.Vec2{}) {
		frames = 1
	}
	if first := 4 * h.Facing; sprite.First != first || sprite.Frames != frames {
		sprite.First, sprite.Frames, sprite.Frame = first, frames, 0
		ctx.SetSprite(sprite)
	}
}

// lookAhead finds what the hero could use, and shows a sign above it.
func (h *Hero) lookAhead(ctx script.Context, solid []script.Entity) {
	at := ctx.Position()
	ahead := at
	switch h.Facing {
	case facingDown:
		ahead.Y += 12
	case facingUp:
		ahead.Y -= 12
	case facingRight:
		ahead.X += 12
	case facingLeft:
		ahead.X -= 12
	}
	h.state.InReach = ""
	nearest, above := h.Reach, script.Vec2{}
	for _, other := range solid {
		p := other.Position()
		if away := math.Hypot(p.X-ahead.X, p.Y-ahead.Y); away < nearest {
			nearest, h.state.InReach = away, other.ID()
			above = script.Vec2{X: p.X - at.X, Y: p.Y - at.Y - 15}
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
