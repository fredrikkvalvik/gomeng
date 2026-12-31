package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Mover{Speed: 3, Radius: 50} })
}

// Mover flies its entity in a circle around the place it started.
type Mover struct {
	Speed  float64 // how fast it goes around, in radians per second; a whole circle has about 6.3
	Radius float64 // how far it is from the middle of the circle, in pixels

	state moverState
}

type moverState struct {
	Center script.Vec2
	Angle  float64
}

func (m *Mover) ScriptName() string { return "Mover" }

func (m *Mover) Start(ctx script.Context) { m.state.Center = ctx.Position() }

func (m *Mover) Update(ctx script.Context, dt float64) {
	m.state.Angle -= m.Speed * dt
	ctx.SetPosition(script.Vec2{
		X: m.state.Center.X + math.Cos(m.state.Angle)*m.Radius,
		Y: m.state.Center.Y + math.Sin(m.state.Angle)*m.Radius,
	})
}

func (m *Mover) SaveState() ([]byte, error) { return script.Encode(m.state) }

func (m *Mover) LoadState(data []byte) error { return script.Decode(data, &m.state) }
