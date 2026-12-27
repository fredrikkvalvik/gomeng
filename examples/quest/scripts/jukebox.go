package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Jukebox{} })
}

// Jukebox plays the music. A script cannot change a Music component, so there is
// a template for every tune, and the jukebox has one of them as its child.
type Jukebox struct {
	Playing string // a tune
	Place   string // the tune of the place
	Child   string // the ID of the entity with the music
}

func (j *Jukebox) ScriptName() string { return "QuestJukebox" }

func (j *Jukebox) Handlers() []script.Handler { return []script.Handler{script.On(j.Play)} }

func (j *Jukebox) Update(ctx script.Context, dt float64) {}

func (j *Jukebox) Play(ctx script.Context, asked TuneAsked) {
	tune := asked.Name
	if tune == "" {
		tune = j.Place
	} else if tune != fightTune {
		j.Place = tune
	}
	if tune == j.Playing {
		return
	}
	if j.Child != "" {
		ctx.Destroy(j.Child)
	}
	j.Playing = tune
	j.Child = ctx.SpawnUnder(ctx.ID(), "music-"+tune, script.Vec2{})
}
