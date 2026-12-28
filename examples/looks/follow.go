package looks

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
	Snap   bool    // it stays on whole pixels, for pixel art

	state script.Vec2 // where it is, more exact than the position
}

func (f *Follow) ScriptName() string { return "LooksFollow" }

func (f *Follow) Start(ctx script.Context) {
	if target, ok := ctx.Find(f.Target); ok {
		f.state = target.Position()
		f.place(ctx)
	}
}

func (f *Follow) Update(ctx script.Context, dt float64) {
	if target, ok := ctx.Find(f.Target); ok {
		f.state = camera.Follow(f.state, target.Position(), f.Haste, dt)
		f.place(ctx)
	}
}

func (f *Follow) place(ctx script.Context) {
	ground, ok := tiles(ctx)
	if !ok {
		return
	}
	at := camera.Keep(f.state, ctx.View(), camera.AreaOf(ground))
	if f.Snap {
		at = camera.Snap(at, ctx.View())
	}
	ctx.SetPosition(at)
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
