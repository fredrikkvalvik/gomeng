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
	Radius float64
	Speed  float64 // metres per second; below 0, it goes the other way
	Turn   float64 // how far around it is, in degrees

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
	w.Turn = math.Remainder(w.Turn+w.Speed/w.Radius*dt*180/math.Pi, 360)
	out := direction(w.Turn)
	at := script.Vec2{X: w.state.Middle.X + w.Radius*out.X, Y: w.state.Middle.Y + w.Radius*out.Y}
	place.Position = up(at, 0.12*math.Sin(3*w.Turn*math.Pi/180))
	place.Rotation.Y = w.Turn + math.Copysign(90, w.Speed)
	script.Set(ctx, place)
}

func (w *Whale) SaveState() ([]byte, error) { return script.Encode(w.state) }

func (w *Whale) LoadState(data []byte) error { return script.Decode(data, &w.state) }
