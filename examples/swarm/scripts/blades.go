package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Blades{Radius: 6, Rest: 0.45} })
}

// Blades circle around the hero, which is the parent of its entity.
type Blades struct {
	Radius float64 // of one blade, in pixels
	Rest   float64 // seconds before the blades can hurt the same enemy again

	state bladesState
}

type bladesState struct {
	Now    Circling
	Angle  float64  // of the first blade, in degrees
	Blades []string // IDs
}

func (b *Blades) ScriptName() string { return "SwarmBlades" }

func (b *Blades) Handlers() []script.Handler { return []script.Handler{script.On(b.Become)} }

// Become makes the blades that are missing.
func (b *Blades) Become(ctx script.Context, now Circling) {
	b.state.Now = now
	for len(b.state.Blades) < now.Count {
		b.state.Blades = append(b.state.Blades, ctx.SpawnUnder(ctx.ID(), "blade", script.Vec2{}))
	}
}

func (b *Blades) Update(ctx script.Context, dt float64) {
	hero, ok := ctx.Find("Hero")
	if !ok || len(b.state.Blades) == 0 {
		return
	}
	middle, now := hero.Position(), b.state.Now
	b.state.Angle = math.Mod(b.state.Angle+now.Speed*dt, 360)
	for i, id := range b.state.Blades {
		blade, ok := ctx.Entity(id)
		if !ok {
			continue
		}
		degrees := b.state.Angle + 360*float64(i)/float64(len(b.state.Blades))
		angle := degrees * math.Pi / 180
		off := script.Vec2{X: math.Cos(angle) * now.Radius, Y: math.Sin(angle) * now.Radius}
		blade.SetPosition(off)
		blade.SetRotation(degrees + 90) // it points away from the hero
		ctx.Announce(Strike{
			At:     script.Vec2{X: middle.X + off.X, Y: middle.Y + off.Y},
			Radius: b.Radius, Damage: now.Damage, Push: now.Push, Rest: b.Rest,
		})
	}
}

func (b *Blades) SaveState() ([]byte, error) { return script.Encode(b.state) }

func (b *Blades) LoadState(data []byte) error { return script.Decode(data, &b.state) }
