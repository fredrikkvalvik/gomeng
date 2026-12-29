package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Shot{} })
}

// Shot flies to an enemy and hurts it. If that is gone meanwhile, the shot lands
// where it was last.
type Shot struct{ state shotState }

type shotState struct {
	Kind  script.Ref[TowerKind] // of the tower
	Enemy string                // an ID, or nothing if it flies to a place
	From  script.Vec2
	To    script.Vec2
	Takes float64 // seconds from there to there
	Flown float64 // seconds
}

func (s *Shot) ScriptName() string { return "Shot" }

func (s *Shot) Handlers() []script.Handler { return []script.Handler{script.On(s.SetOut)} }

func (s *Shot) SetOut(ctx script.Context, fly Fly) {
	s.state = shotState{Kind: fly.Kind, Enemy: fly.Enemy, From: ctx.Position(), To: ctx.Position()}
	if fly.Enemy == "" {
		s.state.To = fly.To
	}
	script.Set(ctx, towerOf(fly.Kind).Shot)
	if enemy, ok := ctx.Entity(fly.Enemy); ok {
		s.state.To = enemy.Position()
	}
	s.state.Takes = towerOf(fly.Kind).Flight.Time(s.state.From, s.state.To)
	s.fly(ctx)
}

// fly puts it where it is by now, pointing ahead. The enemy walks, so the end moves too.
func (s *Shot) fly(ctx script.Context) {
	flight, part := towerOf(s.state.Kind).Flight, 1.0
	if s.state.Takes > 0 {
		part = s.state.Flown / s.state.Takes
	}
	ctx.SetPosition(flight.At(part, s.state.From, s.state.To))
	ctx.SetRotation(flight.Heading(part, s.state.From, s.state.To).Angle())
}

func (s *Shot) Update(ctx script.Context, dt float64) {
	enemy, there := ctx.Entity(s.state.Enemy)
	if there {
		s.state.To = enemy.Position()
	}
	if s.state.Flown += dt; s.state.Flown < s.state.Takes {
		s.fly(ctx)
		return
	}
	kind := towerOf(s.state.Kind)
	hit := Hit{Damage: kind.Damage, Slow: kind.Slow}
	if kind.Splash > 0 {
		ctx.Announce(Blast{At: s.state.To, Radius: kind.Splash, Effect: kind.Effect, Hit: hit})
	} else if there {
		ctx.Send(s.state.Enemy, hit)
	}
	ctx.Destroy(ctx.ID())
}

func (s *Shot) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Shot) LoadState(data []byte) error { return script.Decode(data, &s.state) }
