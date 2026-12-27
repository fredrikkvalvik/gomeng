package scripts

import (
	"math"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Hero{Health: 100, Safe: 0.7} })
}

// heroRadius is how large the hero is for what touches it.
const heroRadius = 0.3

// Hero walks with the arrow keys or WASD, and owns its health. Nothing else can
// change that. Its picture is the child Body.
type Hero struct {
	Health float64
	Safe   float64 // seconds after a hit in which nothing else hurts

	state heroState
}

type heroState struct {
	Stats Stats
	Left  float64 // of the time in which it is safe
	Dead  bool
}

func (h *Hero) ScriptName() string { return "Hero" }

func (h *Hero) Handlers() []script.Handler {
	return []script.Handler{script.On(h.Suffer), script.On(h.Heal), script.On(h.Improve)}
}

func (h *Hero) Update(ctx script.Context, dt float64) {
	if h.state.Dead {
		return
	}
	way := h.way(ctx)
	if body, ok := ctx.Child("Body"); ok {
		h.show(body, way != script.Vec2{}, dt)
	}
	if way == (script.Vec2{}) {
		return
	}
	at, step := ctx.Position(), h.state.Stats.Speed*dt
	at = script.Vec2{X: at.X + way.X*step, Y: at.Y + way.Y*step}
	if ground, ok := ctx.Find("Map"); ok {
		if tiles, ok := ground.Map(); ok {
			at = around(tiles, at)
		}
	}
	ctx.SetPosition(at)
}

// way returns where the keys point, with a length of 1, or 0 if nowhere.
func (h *Hero) way(ctx script.Context) script.Vec2 {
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

// show lets the body walk or stand, and flash and blink after a hit.
func (h *Hero) show(body script.Entity, walks bool, dt float64) {
	animation := "stand"
	if walks {
		animation = "walk"
	}
	if sprite, _ := script.Get[script.Sprite](body); strings.TrimSuffix(sprite.Animation, inWhite) != animation {
		sprite.Play(animation)
		script.Set(body, sprite)
	}
	if h.state.Left <= 0 {
		return
	}
	h.state.Left -= dt
	whiten(body, h.state.Left > h.Safe-0.1)
	tint := script.White()
	if h.state.Left > 0 && int(h.state.Left*16)%2 == 0 {
		tint.A = 0.4
	}
	body.SetTint(tint)
}

// around keeps a round thing out of the solid tiles, so that it slides along
// them.
func around(tiles script.Map, at script.Vec2) script.Vec2 {
	middle := tiles.CellAt(at)
	for y := middle.Y - 1; y <= middle.Y+1; y++ {
		for x := middle.X - 1; x <= middle.X+1; x++ {
			cell := script.Cell{X: x, Y: y}
			if !tiles.In(cell, "solid") {
				continue
			}
			// The closest point of the tile, a little rounder than it is.
			center := tiles.Center(cell)
			near := script.Vec2{
				X: min(max(at.X, center.X-0.3), center.X+0.3),
				Y: min(max(at.Y, center.Y-0.3), center.Y+0.3),
			}
			off := script.Vec2{X: at.X - near.X, Y: at.Y - near.Y}
			const apart = heroRadius + 0.2
			if d := math.Hypot(off.X, off.Y); d < apart && d > 0 {
				at = script.Vec2{X: near.X + off.X/d*apart, Y: near.Y + off.Y/d*apart}
			}
		}
	}
	return at
}

func (h *Hero) Suffer(ctx script.Context, hurt Hurt) {
	if h.state.Dead || h.state.Left > 0 {
		return
	}
	h.Health -= max(hurt.Damage-h.state.Stats.Armor, 1)
	h.state.Left = h.Safe
	ctx.Play("assets/hurt.wav")
	ctx.Announce(Shaken{Strength: 0.2})
	h.tell(ctx)
	if h.Health > 0 {
		return
	}
	h.state.Dead = true
	if body, ok := ctx.Child("Body"); ok {
		body.SetHidden(true)
	}
	ctx.Spawn("poof", ctx.Position())
	ctx.Announce(HeroDied{})
}

func (h *Hero) Heal(ctx script.Context, healed Healed) {
	if h.state.Dead {
		return
	}
	h.Health = max(h.Health, min(h.Health+healed.Health, h.state.Stats.Health))
	h.tell(ctx)
}

// Improve gives more health at once when there can be more.
func (h *Hero) Improve(ctx script.Context, changed StatsChanged) {
	if more := changed.Stats.Health - h.state.Stats.Health; h.state.Stats.Health > 0 {
		h.Health += more
	}
	h.state.Stats = changed.Stats
	h.tell(ctx)
}

func (h *Hero) tell(ctx script.Context) {
	ctx.Announce(HealthChanged{Health: max(h.Health, 0), Most: h.state.Stats.Health})
}

func (h *Hero) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Hero) LoadState(data []byte) error { return script.Decode(data, &h.state) }
