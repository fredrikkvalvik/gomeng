package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Place{Entrance: "Start"} })
}

// Place is on the map of a scene that the hero can walk in. It brings the hero
// in at an entrance, which is an entity with that name.
type Place struct {
	Tune     string // one of the templates called music-…
	Entrance string // for when the scene runs by itself from the editor
}

func (p *Place) ScriptName() string { return "QuestPlace" }

func (p *Place) Handlers() []script.Handler { return []script.Handler{script.On(p.BringIn)} }

func (p *Place) Start(ctx script.Context) {
	ctx.Announce(TuneAsked{Name: p.Tune})
	ctx.Announce(PlaceStarted{})
}

func (p *Place) Update(ctx script.Context, dt float64) {}

func (p *Place) BringIn(ctx script.Context, came CameIn) {
	name := came.Entrance
	if name == "" {
		name = p.Entrance
	}
	entrance, ok := ctx.Child(name)
	if !ok {
		ctx.Log("there is no entrance named " + name)
		return
	}
	ctx.SpawnUnder(ctx.ID(), "hero", entrance.Position())
	ctx.Announce(Arrived{})
	ctx.Announce(TalkAsked{Who: name})
}
