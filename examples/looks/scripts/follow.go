package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
)

func init() {
	script.Register(func() script.Script { return &Follow{Target: "Hero", Haste: 6} })
}

// Follow keeps the camera at its target, and inside of the map.
type Follow struct {
	Target string
	Haste  float64 // how soon it is there

	state script.Vec2 // where it is, more exact than the position
}

func (f *Follow) ScriptName() string { return "LooksFollow" }

func (f *Follow) Start(ctx script.Context) {
	if at, ok := f.target(ctx); ok {
		f.state = at
		f.place(ctx)
	}
}

func (f *Follow) Update(ctx script.Context, dt float64) {
	if at, ok := f.target(ctx); ok {
		f.state = camera.Follow(f.state, at, f.Haste, dt)
		f.place(ctx)
	}
}

// target returns where the target is for the camera. In an isometric scene its own
// position is on the grid.
func (f *Follow) target(ctx script.Context) (script.Vec2, bool) {
	target, ok := ctx.Find(f.Target)
	if !ok {
		return script.Vec2{}, false
	}
	return ctx.Convert(target.Position(), target.ID(), ctx.ID())
}

func (f *Follow) place(ctx script.Context) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return
	}
	first, last := ground.Covers()
	at := camera.Keep(f.state, ctx.View(), camera.Area{Min: first, Max: last})
	ctx.SetPosition(camera.Snap(at, ctx.View()))
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
