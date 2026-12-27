package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Drift{Share: 0.15} })
}

// Drift makes something far away move less than the map does. Its entity is
// Fixed, so its position is in pixels, and it is below the camera in the scene, so
// that the camera has moved before.
type Drift struct {
	Share float64 // how much of the camera's way it moves

	state driftState
}

// unitPixels is how many pixels a unit is, as in main.go.
const unitPixels = 16

type driftState struct{ Home, Camera script.Vec2 } // where both were at the start

func (d *Drift) ScriptName() string { return "Drift" }

func (d *Drift) Start(ctx script.Context) {
	if camera, ok := ctx.Find("Camera"); ok {
		d.state = driftState{Home: ctx.Position(), Camera: camera.Position()}
	}
}

func (d *Drift) Update(ctx script.Context, dt float64) {
	camera, ok := ctx.Find("Camera")
	if !ok {
		return
	}
	at := camera.Position()
	ctx.SetPosition(script.Vec2{
		X: d.state.Home.X - (at.X-d.state.Camera.X)*d.Share*unitPixels,
		Y: d.state.Home.Y - (at.Y-d.state.Camera.Y)*d.Share*unitPixels,
	})
}

func (d *Drift) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Drift) LoadState(data []byte) error { return script.Decode(data, &d.state) }
