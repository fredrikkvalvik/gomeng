package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Exit{Reach: script.Vec2{X: 8, Y: 8}} })
}

// Exit takes the hero to another scene.
type Exit struct {
	Scene    string
	Entrance string      // the name of an entity there
	Reach    script.Vec2 // how close the hero has to come, in pixels to each side
}

func (e *Exit) ScriptName() string { return "QuestExit" }

func (e *Exit) Update(ctx script.Context, dt float64) {
	hero, ok := ctx.Find(heroName)
	if !ok {
		return
	}
	at, p := ctx.Position(), hero.Position()
	if math.Abs(at.X-p.X) < e.Reach.X && math.Abs(at.Y-p.Y) < e.Reach.Y {
		ctx.Announce(TravelAsked{Scene: e.Scene, Entrance: e.Entrance})
	}
}
