package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Enemy{} })
}

// healthWidth is that of the bar when it is full, in pixels.
const healthWidth = 12

// The colors of the bar. It is red when there is little left.
const (
	healthy script.HexColor = "#63c74d"
	weak    script.HexColor = "#e43b44"
)

// Enemy walks to the castle until it has no health left.
type Enemy struct {
	Fall script.SoundRef // what it sounds like when the enemy is beaten

	Health, Fill script.EntityRef // the bar above it, and how full it is

	state enemyState
}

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
	sprite.Play(kind.Walk)
	script.Set(ctx, sprite)
	if health, ok := ctx.Entity(e.Health); ok {
		sheet, _ := script.SheetOf(kind.Walk.Sheet())
		health.SetPosition(script.Vec2{Y: -(sheet.FrameSize.Y/2 + 3) / unitPixels})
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
	to := e.state.Way[0]
	at := ctx.Position().Toward(to, speed*dt)
	left := at.Distance(to)
	if left == 0 {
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
		sound.Play(ctx, e.Fall)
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
		ctx.SetTint(red.Mix(usual, t))
	})
}

func (e *Enemy) leave(ctx script.Context, hurts int) {
	e.state.Gone = true
	ctx.Announce(EnemyGone{Number: e.state.Number, Hurts: hurts})
	ctx.Destroy(ctx.Ref())
}

func (e *Enemy) showHealth(ctx script.Context) {
	bar, ok := ctx.Entity(e.Health)
	if !ok {
		return
	}
	bar.SetHidden(false)
	if inside, ok := ctx.Entity(e.Fill); ok {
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
