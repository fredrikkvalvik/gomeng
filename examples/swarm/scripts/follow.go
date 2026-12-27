package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Follow{Target: "Hero", Width: 60, Height: 45, Beyond: 0.875} })
}

// Half the size of the screen, and a pixel of it, in units.
const (
	halfWidth  = 10
	halfHeight = 5.625
	pixel      = 1. / 16
)

// Follow keeps the camera on an entity, but shows almost nothing beyond the map.
// It comes after the hero in the scene, so that it sees where the hero is now.
type Follow struct {
	Target        string
	Width, Height float64 // of the map, in units
	Beyond        float64 // how far it goes past the upper and lower edge, or the bars would cover a hero there

	state followState
}

type followState struct{ Shake float64 } // units

func (f *Follow) ScriptName() string { return "Follow" }

func (f *Follow) Handlers() []script.Handler { return []script.Handler{script.On(f.Shake)} }

func (f *Follow) Update(ctx script.Context, dt float64) {
	target, ok := ctx.Find(f.Target)
	if !ok {
		return
	}
	at := target.Position()
	at = script.Vec2{
		X: min(max(at.X, halfWidth), f.Width-halfWidth),
		Y: min(max(at.Y, halfHeight-f.Beyond), f.Height-halfHeight+f.Beyond),
	}
	at.X += f.state.Shake
	// On whole pixels, everything that stands still moves by the same steps.
	ctx.SetPosition(script.Vec2{X: math.Floor(at.X/pixel) * pixel, Y: math.Floor(at.Y/pixel) * pixel})
}

func (f *Follow) Shake(ctx script.Context, shaken Shaken) {
	ctx.Animate("shake", 0.25, script.Linear, func(ctx script.Context, t float64) {
		f.state.Shake = math.Sin(t*25) * shaken.Strength * (1 - t)
	})
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
