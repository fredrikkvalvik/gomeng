package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Shot{Radius: 0.25, Seconds: 1.1} })
}

// Shot flies straight on, and hurts the enemies it meets.
type Shot struct {
	Radius  float64 `gizmo:"radius"` // units
	Seconds float64 // how long it flies

	state shotState
}

type shotState struct {
	Flight Flight
	Hit    []string // the IDs of enemies it has hit, because it hurts each only once
}

func (s *Shot) ScriptName() string { return "Shot" }

func (s *Shot) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Begin), script.On(s.Land)}
}

func (s *Shot) Begin(ctx script.Context, flight Flight) {
	s.state.Flight = flight
	ctx.SetRotation(flight.Speed.Angle())
}

func (s *Shot) Update(ctx script.Context, dt float64) {
	if s.Seconds -= dt; s.Seconds <= 0 {
		ctx.Destroy(ctx.ID())
		return
	}
	flight := s.state.Flight
	at := ctx.Position().Add(flight.Speed.Mul(dt))
	ctx.SetPosition(at)
	ctx.Announce(Strike{
		By: ctx.ID(), At: at, Radius: s.Radius, Damage: flight.Damage, Push: flight.Push,
		Most: flight.Pierce - len(s.state.Hit), Spared: s.state.Hit,
	})
}

func (s *Shot) Land(ctx script.Context, landed Landed) {
	s.state.Hit = append(s.state.Hit, landed.Enemies...)
	if len(s.state.Hit) >= s.state.Flight.Pierce {
		ctx.Destroy(ctx.ID())
	}
}

func (s *Shot) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Shot) LoadState(data []byte) error { return script.Decode(data, &s.state) }
