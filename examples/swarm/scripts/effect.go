package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script {
		return &Effect{Seconds: 0.3, Size: script.Curve{{Value: 1}}, Fade: script.Curve{{Value: 1}}}
	})
}

// Effect is something to look at that is gone after a moment.
type Effect struct {
	Seconds float64
	Size    script.Curve // how large it is meanwhile; 1 is as large as it was made
	Fade    script.Curve // how much of it there is to see, from 0 to 1

	state effectState
}

type effectState struct{ Scale float64 }

func (e *Effect) ScriptName() string { return "Effect" }

func (e *Effect) Handlers() []script.Handler { return []script.Handler{script.On(e.Resize)} }

func (e *Effect) Start(ctx script.Context) {
	e.state.Scale = 1
	ctx.Animate("life", e.Seconds, script.Linear, func(ctx script.Context, t float64) {
		show(ctx, e.state.Scale*e.Size.At(t), e.Fade.At(t))
		if t == 1 {
			ctx.Destroy(ctx.ID())
		}
	})
}

func (e *Effect) Update(ctx script.Context, dt float64) {}

func (e *Effect) Resize(ctx script.Context, sized Sized) {
	e.state.Scale = sized.Scale
	show(ctx, e.state.Scale*e.Size.At(0), e.Fade.At(0))
}

func (e *Effect) SaveState() ([]byte, error) { return script.Encode(e.state) }

func (e *Effect) LoadState(data []byte) error { return script.Decode(data, &e.state) }
