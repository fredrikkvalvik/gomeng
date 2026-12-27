package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Follow{Target: "Hero", Width: 960, Height: 720, Beyond: 14} })
}

// Follow keeps the camera on an entity, but shows almost nothing beyond the map.
// It comes after the hero in the scene, so that it sees where the hero is now.
type Follow struct {
	Target        string
	Width, Height float64 // of the map, in pixels
	Beyond        float64 // how far it goes past the upper and lower edge, or the bars would cover a hero there

	state followState
}

type followState struct{ Shake float64 } // pixels

func (f *Follow) ScriptName() string { return "SwarmFollow" }

func (f *Follow) Handlers() []script.Handler { return []script.Handler{script.On(f.Shake)} }

func (f *Follow) Update(ctx script.Context, dt float64) {
	target, ok := ctx.Find(f.Target)
	if !ok {
		return
	}
	at := target.Position()
	at = script.Vec2{
		X: min(max(at.X, 160), f.Width-160), // half a screen from the edge
		Y: min(max(at.Y, 90-f.Beyond), f.Height-90+f.Beyond),
	}
	at.X += f.state.Shake
	// On whole pixels, everything that stands still moves by the same steps.
	ctx.SetPosition(script.Vec2{X: math.Floor(at.X), Y: math.Floor(at.Y)})
}

func (f *Follow) Shake(ctx script.Context, shaken Shaken) {
	ctx.Animate("shake", 0.25, script.Linear, func(ctx script.Context, t float64) {
		f.state.Shake = math.Sin(t*25) * shaken.Strength * (1 - t)
	})
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
