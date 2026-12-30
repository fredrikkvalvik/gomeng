package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Jukebox{} })
	script.RegisterData("tunes", func() Tune { return Tune{Volume: 1} })
}

// Tune is a piece of music. They are in data/tunes.toml.
type Tune struct {
	File   script.SoundRef
	Volume float64
}

// Jukebox changes the music, which is on the same entity.
type Jukebox struct {
	Place script.Ref[Tune] `optional:"true"` // the tune of the place
}

func (j *Jukebox) ScriptName() string { return "Jukebox" }

func (j *Jukebox) Handlers() []script.Handler { return []script.Handler{script.On(j.Play)} }

func (j *Jukebox) Update(ctx script.Context, dt float64) {}

func (j *Jukebox) Play(ctx script.Context, asked TuneAsked) {
	chosen := asked.Tune
	if chosen == "" {
		chosen = j.Place
	} else if !asked.Briefly {
		j.Place = chosen
	}
	tune, _ := chosen.Get()
	script.Set(ctx, script.Music{File: tune.File, Volume: tune.Volume})
}
