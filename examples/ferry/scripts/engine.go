package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Engine{Pace: 6.5} })
}

// Engine is what can be heard of a boat. It is louder and higher the faster that goes.
type Engine struct {
	File    script.SoundRef // a WAV or OGG file, which plays over and over
	Pace    float64         // the speed at which it is loudest, in metres per second
	Playing string          // the ID of the sound, which the game sets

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
	now := at.Distance(e.state.Last) / dt / e.Pace
	e.state = engineState{Last: at, Pace: script.Mix(e.state.Pace, now, script.Closer(4, dt))}
	volume, pitch := 0.12+0.3*min(e.state.Pace, 1), 0.8+0.7*min(e.state.Pace, 1)
	playing, ok := sound.Get(ctx, e.Playing)
	if !ok {
		e.Playing = sound.Start(ctx, sound.Sound{File: e.File, Volume: volume, Pitch: pitch, Loop: true, Fade: 0.5})
		return
	}
	playing.Volume, playing.Pitch = volume, pitch
	sound.Set(ctx, e.Playing, playing)
}

func (e *Engine) SaveState() ([]byte, error) { return script.Encode(e.state) }

func (e *Engine) LoadState(data []byte) error { return script.Decode(data, &e.state) }
