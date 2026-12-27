package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Shot{Speed: 400, Damage: 1} })
}

// Shot flies to its target and hurts it.
type Shot struct {
	Speed  float64 // pixels per second
	Damage int
	Target string // the ID of an entity
}

func (s *Shot) ScriptName() string { return "Shot" }

func (s *Shot) Handlers() []script.Handler {
	return []script.Handler{script.On(s.TakeTarget)}
}

func (s *Shot) TakeTarget(ctx script.Context, target Target) { s.Target = target.Entity }

func (s *Shot) Update(ctx script.Context, dt float64) {
	target, ok := ctx.Entity(s.Target)
	if !ok {
		ctx.Destroy(ctx.ID()) // another shot was faster
		return
	}
	at, to := ctx.Position(), target.Position()
	x, y := to.X-at.X, to.Y-at.Y
	distance, step := math.Hypot(x, y), s.Speed*dt
	if distance <= step {
		ctx.Send(s.Target, Damage{Amount: s.Damage})
		ctx.Destroy(ctx.ID())
		return
	}
	ctx.SetPosition(script.Vec2{X: at.X + x/distance*step, Y: at.Y + y/distance*step})
}
