package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Whale{Radius: 6, Speed: 1.8} })
}

// Whale swims in a circle, around the place where it is at first.
type Whale struct {
	Radius float64 // how large the circle is that it swims in, in metres
	Speed  float64 // how fast it swims, in metres per second; below 0, it goes the other way
	Turn   float64 // where on the circle it is, in degrees

	state whaleState
}

type whaleState struct {
	Middle script.Vec2
	Known  bool
}

func (w *Whale) ScriptName() string { return "Whale" }

func (w *Whale) Update(ctx script.Context, dt float64) {
	place, _ := script.Get[script.Transform3D](ctx)
	if !w.state.Known {
		w.state = whaleState{Middle: flat(place.Position), Known: true}
	}
	w.Turn = script.Wrap(w.Turn+w.Speed/w.Radius*dt*180/math.Pi, -180, 180)
	out := script.Transform3D{Rotation: script.Vec3{Y: w.Turn}}.Front()
	at := w.state.Middle.Add(flat(out).Mul(w.Radius))
	place.Position = up(at, 0.12*math.Sin(3*w.Turn*math.Pi/180))
	place.Rotation.Y = w.Turn + math.Copysign(90, w.Speed)
	script.Set(ctx, place)
}

func (w *Whale) SaveState() ([]byte, error) { return script.Encode(w.state) }

func (w *Whale) LoadState(data []byte) error { return script.Decode(data, &w.state) }
