package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
)

func init() {
	script.Register(func() script.Script { return &Follow{Target: "Hero", Ahead: 1.75, Haste: 6} })
}

// Follow keeps the camera at its target, and inside of the map.
type Follow struct {
	Target string
	Ahead  float64 // how far it looks to where the target faces
	Haste  float64 // how soon it is there

	state followState
}

type followState struct {
	At    script.Vec2 // more exact than the position, which is on whole pixels
	Ahead float64
}

func (f *Follow) ScriptName() string { return "Follow" }

func (f *Follow) Start(ctx script.Context) {
	if target, ok := ctx.Find(f.Target); ok {
		f.state = followState{At: target.Position(), Ahead: f.Ahead * target.Scale().X}
		f.place(ctx)
	}
}

func (f *Follow) Update(ctx script.Context, dt float64) {
	target, ok := ctx.Find(f.Target)
	if !ok {
		return
	}
	// Turning around moves the view a long way, so that takes more time.
	f.state.Ahead = script.Mix(f.state.Ahead, f.Ahead*target.Scale().X, 1-math.Exp(-f.Haste/3*dt))
	to := target.Position()
	to.X += f.state.Ahead
	f.state.At = camera.Follow(f.state.At, to, f.Haste, dt)
	f.place(ctx)
}

// place puts the camera on a whole pixel, but remembers where it would be.
func (f *Follow) place(ctx script.Context) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return
	}
	tiles, ok := ground.Map()
	if !ok {
		return
	}
	view := ctx.View()
	f.state.At = camera.Keep(f.state.At, view, camera.AreaOf(tiles))
	ctx.SetPosition(camera.Snap(f.state.At, view))
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
