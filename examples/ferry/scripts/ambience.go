package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Ambience{Volume: 1} })
}

// Ambience is what can be heard in a place all the time, besides the music. Its
// entity is Realtime, so that it goes on while somebody talks.
type Ambience struct {
	File    script.SoundRef // a WAV or OGG file, which plays over and over
	Volume  float64         // from 0, which is silent, to 1
	Playing string          // the ID of the sound, which the game sets
}

func (a *Ambience) ScriptName() string { return "Ambience" }

func (a *Ambience) Update(ctx script.Context, dt float64) {
	if _, ok := sound.Get(ctx, a.Playing); !ok {
		a.Playing = sound.Start(ctx, sound.Sound{File: a.File, Volume: a.Volume, Loop: true, Fade: 1.5})
	}
}
