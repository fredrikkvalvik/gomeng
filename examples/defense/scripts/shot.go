package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Shot{Speed: 180} })
}

// Shot flies to an enemy and hurts it. If that is gone meanwhile, the shot lands
// where it was last.
type Shot struct {
	Speed float64 // pixels per second

	state shotState
}

type shotState struct {
	Card  string // the name of the tower's card
	Enemy string // an ID
	To    script.Vec2
}

func (s *Shot) ScriptName() string { return "DefenseShot" }

func (s *Shot) Handlers() []script.Handler { return []script.Handler{script.On(s.SetOut)} }

func (s *Shot) SetOut(ctx script.Context, fly Fly) {
	s.state = shotState{Card: fly.Card, Enemy: fly.Enemy, To: ctx.Position()}
	show(ctx, cardNamed(fly.Card).Shot)
	if enemy, ok := ctx.Entity(fly.Enemy); ok {
		s.state.To = enemy.Position()
	}
	at := ctx.Position()
	ctx.SetRotation(math.Atan2(s.state.To.Y-at.Y, s.state.To.X-at.X) * 180 / math.Pi)
}

func (s *Shot) Update(ctx script.Context, dt float64) {
	enemy, there := ctx.Entity(s.state.Enemy)
	if there {
		s.state.To = enemy.Position()
	}
	at, to := ctx.Position(), s.state.To
	left, step := math.Hypot(to.X-at.X, to.Y-at.Y), s.Speed*dt
	if left > step {
		ctx.SetPosition(script.MixVec2(at, to, step/left))
		return
	}
	card := cardNamed(s.state.Card)
	hit := Hit{Damage: card.Damage, Slow: card.Slow}
	if card.Splash > 0 {
		ctx.Announce(Blast{At: to, Radius: card.Splash, Hit: hit})
	} else if there {
		ctx.Send(s.state.Enemy, hit)
	}
	ctx.Destroy(ctx.ID())
}

func (s *Shot) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Shot) LoadState(data []byte) error { return script.Decode(data, &s.state) }
