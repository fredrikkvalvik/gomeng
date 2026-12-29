package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Ambience{Volume: 1} })
}

// Ambience is what can be heard in a place all the time, besides the music. Its
// entity is Realtime, so that it goes on while somebody talks.
type Ambience struct {
	File    string `file:"sound"`
	Volume  float64
	Playing string // the ID of the sound
}

func (a *Ambience) ScriptName() string { return "Ambience" }

func (a *Ambience) Update(ctx script.Context, dt float64) {
	if _, ok := ctx.Sound(a.Playing); !ok {
		a.Playing = ctx.PlaySound(script.Sound{File: a.File, Volume: a.Volume, Loop: true, Fade: 1.5})
	}
}
