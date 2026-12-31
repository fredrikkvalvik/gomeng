package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Beam{Speed: 40, From: 0.68} })
}

// Beam is the light of the lighthouse. It goes round, and can be seen in the evening.
type Beam struct {
	Speed float64 // how fast it turns, in degrees per second
	From  float64 // when it is lit: 0 is the start of the day, and 1 its end
}

func (b *Beam) ScriptName() string { return "Beam" }

func (b *Beam) Handlers() []script.Handler { return []script.Handler{script.On(b.Shine)} }

func (b *Beam) Shine(ctx script.Context, day DayChanged) {
	ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: script.Clamp((day.Part-b.From)/0.15, 0, 1)})
}

func (b *Beam) Update(ctx script.Context, dt float64) {
	place, _ := script.Get[script.Transform3D](ctx)
	place.Rotation.Y = script.Wrap(place.Rotation.Y+b.Speed*dt, -180, 180)
	script.Set(ctx, place)
}
