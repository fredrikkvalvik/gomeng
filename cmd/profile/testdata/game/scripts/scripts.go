// Package scripts holds the scripts of the game that cmd/profile opens.
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// Host returns the scripts of the game.
func Host() *script.Host { return script.NewHost(particles.New()) }

func init() {
	script.Register(func() script.Script { return &Mover{Speed: 2, Radius: 100} })
}

// Mover goes in a circle, so that the scene and what the inspector shows never stand still.
type Mover struct {
	Speed  float64 // in radians per second
	Radius float64
	Angle  float64
	Middle script.Vec2
}

func (m *Mover) ScriptName() string { return "Mover" }

func (m *Mover) Update(ctx script.Context, dt float64) {
	m.Angle += m.Speed * dt
	ctx.SetPosition(m.Middle.Add(script.Vec2{X: math.Cos(m.Angle), Y: math.Sin(m.Angle)}.Mul(m.Radius)))
}
