package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Level{} })
}

// Level is on the map. It puts things where they are painted, and goes on to the
// next scene when the goal is reached.
type Level struct {
	Title   string
	Next    script.SceneRef
	Planted []Plant

	Hud, PauseMenu, Banner script.TemplateRef
}

// Plant is a thing that is painted on the map.
type Plant struct {
	Group    string // of tiles, where the thing is to be
	Template script.TemplateRef
	Coin     bool // it counts as one of the coins in the level
}

func (l *Level) ScriptName() string { return "Level" }

func (l *Level) Handlers() []script.Handler {
	return []script.Handler{script.On(l.Wait), script.On(l.Leave)}
}

func (l *Level) Start(ctx script.Context) {
	tiles, ok := ctx.Map()
	if !ok {
		return
	}
	coins := 0
	columns, rows := tiles.Size()
	for y := range rows {
		for x := range columns {
			cell := script.Cell{X: x, Y: y}
			if tiles.Tile(cell) == 0 {
				continue
			}
			for _, plant := range l.Planted {
				if !tiles.InGroup(cell, plant.Group) {
					continue
				}
				tiles.SetTile(cell, 0)
				ctx.SpawnUnder(ctx.ID(), plant.Template, tiles.Center(cell))
				if plant.Coin {
					coins++
				}
				break
			}
		}
	}
	ctx.Spawn(l.Hud, script.Vec2{})
	ctx.Spawn(l.PauseMenu, script.Vec2{})
	ctx.Send(ctx.Spawn(l.Banner, script.Vec2{}), Said{Words: l.Title})
	ctx.Announce(LevelBegun{Coins: coins})
}

func (l *Level) Update(ctx script.Context, dt float64) {}

func (l *Level) Wait(ctx script.Context, reached GoalReached) { ctx.After(1.5, LeaveDue{}) }

func (l *Level) Leave(ctx script.Context, due LeaveDue) { ctx.Announce(SceneAsked{Scene: l.Next}) }
