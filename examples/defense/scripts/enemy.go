package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Enemy{} })
}

// healthWidth is that of the bar when it is full, in pixels.
const healthWidth = 12

// The colors of the bar. It is red when there is little left.
const (
	healthy = "#63c74d"
	weak    = "#e43b44"
)

// Enemy walks to the castle until it has no health left.
type Enemy struct{ state enemyState }

type enemyState struct {
	Kind   script.Ref[EnemyKind]
	Number int           // its place in the horde
	Way    []script.Vec2 // the places it still has to go to
	Speed  float64       // units per second
	Health int
	Most   int     // health at the start
	Slowed float64 // seconds for which it is slow
	Gone   bool
}

func (e *Enemy) ScriptName() string { return "Enemy" }

func (e *Enemy) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Become), script.On(e.Suffer)}
}

func (e *Enemy) Become(ctx script.Context, be BeEnemy) {
	kind := enemyOf(be.Kind)
	e.state = enemyState{Kind: be.Kind, Number: be.Number, Way: be.Way, Speed: kind.Speed, Health: kind.Health, Most: kind.Health}
	sprite, _ := script.Get[script.Sprite](ctx)
	sprite.Image, sprite.FrameSize = kind.Image, script.Vec2{X: kind.Size, Y: kind.Size}
	script.Set(ctx, sprite)
	if health, ok := ctx.Child("Health"); ok {
		health.SetPosition(script.Vec2{Y: -(kind.Size/2 + 3) / unitPixels})
	}
}

func (e *Enemy) Update(ctx script.Context, dt float64) {
	if e.state.Gone || len(e.state.Way) == 0 {
		return
	}
	speed := e.state.Speed
	if e.state.Slowed > 0 {
		speed /= 2
		if e.state.Slowed -= dt; e.state.Slowed <= 0 {
			ctx.SetTint(script.White())
		}
	}
	at, to := ctx.Position(), e.state.Way[0]
	left, step := math.Hypot(to.X-at.X, to.Y-at.Y), speed*dt
	if left > step {
		at = script.MixVec2(at, to, step/left)
		left -= step
	} else {
		at, left = to, 0
		e.state.Way = e.state.Way[1:]
	}
	ctx.SetPosition(at)
	if len(e.state.Way) == 0 {
		e.leave(ctx, enemyOf(e.state.Kind).Hurts)
		return
	}
	if left > 0 {
		left += float64(len(e.state.Way) - 1) // each is a tile further, which is one unit
	} else {
		left = float64(len(e.state.Way))
	}
	ctx.Announce(Walked{Number: e.state.Number, At: at, Left: left})
}

func (e *Enemy) Suffer(ctx script.Context, hit Hit) {
	if e.state.Gone {
		return // several shots can hit at once
	}
	e.state.Health -= hit.Damage
	if e.state.Health <= 0 {
		ctx.Play("assets/fall.wav")
		e.leave(ctx, 0)
		return
	}
	e.showHealth(ctx)
	e.state.Slowed = max(e.state.Slowed, hit.Slow)
	usual := script.White()
	if e.state.Slowed > 0 {
		usual = script.Color{R: 0.5, G: 0.75, B: 1, A: 1}
	}
	ctx.Animate("flash", 0.15, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(red, usual, t))
	})
}

func (e *Enemy) leave(ctx script.Context, hurts int) {
	e.state.Gone = true
	ctx.Announce(EnemyGone{Number: e.state.Number, Hurts: hurts})
	ctx.Destroy(ctx.ID())
}

func (e *Enemy) showHealth(ctx script.Context) {
	bar, ok := ctx.Child("Health")
	if !ok {
		return
	}
	bar.SetHidden(false)
	if inside, ok := bar.Child("Fill"); ok {
		wide := max(healthWidth*e.state.Health/e.state.Most, 1)
		panel, _ := script.Get[script.Panel](inside)
		panel.Size.X, panel.Color = float64(wide), healthy
		if wide*5 < healthWidth*2 {
			panel.Color = weak
		}
		script.Set(inside, panel)
	}
}

func (e *Enemy) SaveState() ([]byte, error) { return script.Encode(e.state) }

func (e *Enemy) LoadState(data []byte) error { return script.Decode(data, &e.state) }
