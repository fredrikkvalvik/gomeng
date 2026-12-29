package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Jukebox{} })
}

// tunes are the volumes of the music files. The file of the tune cave is
// assets/music-cave.wav.
var tunes = map[string]float64{"village": 0.45, "cave": 0.6, fightTune: 0.45}

// Jukebox changes the music, which is on the same entity.
type Jukebox struct{ Place string } // the tune of the place

func (j *Jukebox) ScriptName() string { return "Jukebox" }

func (j *Jukebox) Handlers() []script.Handler { return []script.Handler{script.On(j.Play)} }

func (j *Jukebox) Update(ctx script.Context, dt float64) {}

func (j *Jukebox) Play(ctx script.Context, asked TuneAsked) {
	tune := asked.Name
	if tune == "" {
		tune = j.Place
	} else if tune != fightTune {
		j.Place = tune
	}
	script.Set(ctx, script.Music{File: script.SoundFile("assets/music-" + tune + ".wav"), Volume: tunes[tune]})
}
