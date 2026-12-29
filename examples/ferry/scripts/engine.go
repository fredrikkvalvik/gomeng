package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Engine{File: "assets/engine.wav", Pace: 6.5} })
}

// Engine is what can be heard of a boat. It is louder and higher the faster that goes.
type Engine struct {
	File    string  `file:"sound"`
	Pace    float64 // the speed at which it is loudest
	Playing string  // the ID of the sound

	state engineState
}

type engineState struct {
	Last script.Vec2
	Pace float64
}

func (e *Engine) ScriptName() string { return "Engine" }

func (e *Engine) Start(ctx script.Context) { e.state.Last = flat(placeOf(ctx, ctx)) }

func (e *Engine) Update(ctx script.Context, dt float64) {
	if dt == 0 {
		return
	}
	at := flat(placeOf(ctx, ctx))
	now := distance(at, e.state.Last) / dt / e.Pace
	e.state = engineState{Last: at, Pace: script.Mix(e.state.Pace, now, 1-math.Exp(-4*dt))}
	volume, pitch := 0.12+0.3*min(e.state.Pace, 1), 0.8+0.7*min(e.state.Pace, 1)
	sound, ok := ctx.Sound(e.Playing)
	if !ok {
		e.Playing = ctx.PlaySound(script.Sound{File: e.File, Volume: volume, Pitch: pitch, Loop: true, Fade: 0.5})
		return
	}
	sound.Volume, sound.Pitch = volume, pitch
	ctx.SetSound(e.Playing, sound)
}

func (e *Engine) SaveState() ([]byte, error) { return script.Encode(e.state) }

func (e *Engine) LoadState(data []byte) error { return script.Decode(data, &e.state) }
