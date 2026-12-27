package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Follow{Target: "Hero", Ahead: 28, Haste: 6} })
}

// The size of the screen, which a script cannot ask for.
const (
	screenWidth  = 320
	screenHeight = 180
)

// Follow keeps the camera at its target, and inside of the map.
type Follow struct {
	Target string
	Ahead  float64 // how far it looks to where the target faces, in pixels
	Haste  float64 // how soon it is there

	state followState
}

type followState struct {
	At    script.Vec2 // more exact than the position, which is on whole pixels
	Ahead float64
}

func (f *Follow) ScriptName() string { return "ClimbFollow" }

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
	f.state.At = script.MixVec2(f.state.At, to, 1-math.Exp(-f.Haste*dt))
	f.place(ctx)
}

// place puts the camera on a whole pixel. Otherwise the target and the map are
// rounded differently, and the target trembles.
func (f *Follow) place(ctx script.Context) {
	ground, ok := ctx.Find("Map")
	if !ok {
		return
	}
	tiles, ok := ground.Map()
	if !ok {
		return
	}
	columns, rows := tiles.Size()
	size := 2 * half(tiles)
	f.state.At = script.Vec2{
		X: min(max(f.state.At.X, screenWidth/2), float64(columns)*size-screenWidth/2),
		Y: min(max(f.state.At.Y, screenHeight/2), float64(rows)*size-screenHeight/2),
	}
	ctx.SetPosition(script.Vec2{X: math.Round(f.state.At.X), Y: math.Round(f.state.At.Y)})
}

func (f *Follow) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Follow) LoadState(data []byte) error { return script.Decode(data, &f.state) }
