package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
)

func init() {
	script.Register(func() script.Script { return &Follow{Target: "Hero", Beyond: 0.875} })
}

// Follow keeps the camera on an entity, but shows almost nothing beyond the map.
// It comes after the hero in the scene, so that it sees where the hero is now.
type Follow struct {
	Target string
	Beyond float64 // how far it goes past the upper and lower edge, or the bars would cover a hero there

	state followState
}

type followState struct{ Shake float64 } // units

func (f *Follow) ScriptName() string { return "Follow" }

func (f *Follow) Handlers() []script.Handler { return []script.Handler{script.On(f.Shake)} }

func (f *Follow) Update(ctx script.Context, dt float64) {
	target, ok := ctx.Find(f.Target)
	ground, there := ctx.Find("Map")
	if !ok || !there {
		return
	}
	tiles, ok := ground.Map()
	if !ok {
		return
	}
	view, area := ctx.View(), camera.AreaOf(tiles)
	area.Min.Y -= f.Beyond
	area.Max.Y += f.Beyond
	at := camera.Keep(target.Position(), view, area)
	at.X += f.state.Shake
	ctx.SetPosition(camera.Snap(at, view))
}

func (f *Follow) Shake(ctx script.Context, shaken Shaken) {
	ctx.Animate("shake", 0.25, script.Linear, func(ctx script.Context, t float64) {
		f.state.Shake = math.Sin(t*25) * shaken.Strength * (1 - t)
	})
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
