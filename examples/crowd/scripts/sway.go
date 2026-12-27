package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Sway{Speed: 2, Distance: 12} })
}

// Sway moves its entity up and down, a little later the further right it is.
type Sway struct {
	Speed    float64 // radians per second
	Distance float64 // pixels to each side

	state swayState
}

type swayState struct {
	Middle float64
	Time   float64
}

func (s *Sway) ScriptName() string { return "Sway" }

func (s *Sway) Start(ctx script.Context) {
	at := ctx.Position()
	s.state = swayState{Middle: at.Y, Time: -at.X / 100}
}

func (s *Sway) Update(ctx script.Context, dt float64) {
	s.state.Time += dt
	ctx.SetPosition(script.Vec2{
		X: ctx.Position().X,
		Y: s.state.Middle + math.Sin(s.state.Time*s.Speed)*s.Distance,
	})
}

func (s *Sway) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Sway) LoadState(data []byte) error { return script.Decode(data, &s.state) }
