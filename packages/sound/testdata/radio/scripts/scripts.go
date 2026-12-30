// Package scripts holds a script for the tests of sound.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

// Host returns the scripts of the game.
func Host() *script.Host { return script.NewHost(sound.New()) }

func init() {
	script.Register(func() script.Script { return &Speaker{Volume: 1} })
	script.Register(func() script.Script { return &Boss{Speed: 1} })
}

// Speaker plays its File over and over, as loud as Volume says.
type Speaker struct {
	File   script.SoundRef `optional:"true"`
	Volume float64

	Playing string // the ID of the sound
}

func (s *Speaker) ScriptName() string { return "Speaker" }

func (s *Speaker) Update(ctx script.Context, dt float64) {
	playing, ok := sound.Get(ctx, s.Playing)
	if !ok {
		s.Playing = sound.Start(ctx, sound.Sound{File: s.File, Volume: s.Volume, Loop: true, Fade: 0.5})
		return
	}
	playing.Volume = s.Volume
	sound.Set(ctx, s.Playing, playing)
}

// Boss does what its fields say, also in a pause.
type Boss struct {
	Speed float64          // of the game
	Gone  script.EntityRef `optional:"true"` // to destroy
	Next  script.SceneRef  `optional:"true"` // to go to
}

func (b *Boss) ScriptName() string { return "Boss" }

func (b *Boss) Update(ctx script.Context, dt float64) {
	ctx.SetSpeed(b.Speed)
	if b.Gone.IsSet() {
		ctx.Destroy(b.Gone)
	}
	if b.Next.IsSet() {
		ctx.SwitchScene(b.Next)
	}
}
