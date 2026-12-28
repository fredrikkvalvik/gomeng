package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Shuttle{Seconds: 2} })
}

// Shuttle moves its entity to another place and back, over and over.
type Shuttle struct {
	Move    script.Vec2 `gizmo:"point"` // from where it starts
	Seconds float64     // for one way
	Begin   float64     // seconds that it is ahead at the start

	state shuttleState
}

type shuttleState struct {
	Home script.Vec2
	Time float64
}

func (s *Shuttle) ScriptName() string { return "Shuttle" }

func (s *Shuttle) Start(ctx script.Context) {
	s.state = shuttleState{Home: ctx.Position(), Time: s.Begin}
	s.Update(ctx, 0)
}

func (s *Shuttle) Update(ctx script.Context, dt float64) {
	s.state.Time += dt
	way := (1 - math.Cos(s.state.Time/s.Seconds*math.Pi)) / 2
	ctx.SetPosition(script.Vec2{X: s.state.Home.X + s.Move.X*way, Y: s.state.Home.Y + s.Move.Y*way})
}

func (s *Shuttle) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Shuttle) LoadState(data []byte) error { return script.Decode(data, &s.state) }
