package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Zoom{Close: 2, Seconds: 0.5} })
}

// Zoom is a button that brings the camera closer, and back again.
type Zoom struct {
	Close   float64
	Seconds float64
}

func (z *Zoom) ScriptName() string { return "LooksZoom" }

func (z *Zoom) Handlers() []script.Handler { return []script.Handler{script.On(z.Press)} }

func (z *Zoom) Update(ctx script.Context, dt float64) {}

func (z *Zoom) Press(ctx script.Context, pressed script.Pressed) {
	eye, ok := ctx.Find("Camera")
	if !ok {
		return
	}
	lens, _ := script.Get[script.Camera](eye)
	from, to, words := lens.Zoom, z.Close, "Further"
	if from > 1 {
		to, words = 1, "Closer"
	}
	ctx.SetText(words)
	ctx.Animate("zoom", z.Seconds, script.EaseOut, func(ctx script.Context, t float64) {
		if eye, ok := ctx.Find("Camera"); ok {
			script.Set(eye, script.Camera{Zoom: script.Mix(from, to, t)})
		}
	})
}
