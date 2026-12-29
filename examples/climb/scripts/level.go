package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Level{Next: "won"} })
}

// planted are the things that are painted on the map. Each is a group of tiles
// and a template with the same name.
var planted = []string{"coin", "spring", "goblin", "checkpoint", "goal"}

// Level is on the map. It puts things where they are painted, and goes on to the
// next scene when the goal is reached.
type Level struct {
	Title string
	Next  script.SceneName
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
			for _, name := range planted {
				if !tiles.InGroup(cell, name) {
					continue
				}
				tiles.SetTile(cell, 0)
				ctx.SpawnUnder(ctx.ID(), script.TemplateName(name), tiles.Center(cell))
				if name == "coin" {
					coins++
				}
				break
			}
		}
	}
	ctx.Spawn("hud", script.Vec2{})
	ctx.Spawn("pausemenu", script.Vec2{})
	ctx.Send(ctx.Spawn("banner", script.Vec2{}), Said{Words: l.Title})
	ctx.Announce(LevelBegun{Coins: coins})
}

func (l *Level) Update(ctx script.Context, dt float64) {}

func (l *Level) Wait(ctx script.Context, reached GoalReached) { ctx.After(1.5, LeaveDue{}) }

func (l *Level) Leave(ctx script.Context, due LeaveDue) { ctx.Announce(SceneAsked{Name: l.Next}) }
