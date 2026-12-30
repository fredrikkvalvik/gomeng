package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Walker writes down what it finds out about the map it is on.
type Walker struct {
	Trees script.EntityRef `optional:"true"` // with a map that is also in the way
	Heard []string
}

func (w *Walker) ScriptName() string { return "Walker" }

func (w *Walker) hear(what ...any) { w.Heard = append(w.Heard, fmt.Sprint(what...)) }

func (w *Walker) Start(ctx script.Context) {
	tiles, ok := ctx.Map()
	if !ok {
		w.hear("no map")
		return
	}
	from, to := script.Cell{}, script.Cell{X: 2}
	wet := script.PathRules{Walls: []string{"wall"}, Costs: map[string]float64{"water": 5}}
	path, ok := tiles.Path(from, to, wet)
	w.hear(path, ok)
	_, ok = tiles.Path(from, to, script.PathRules{Walls: []string{"wall", "water"}})
	w.hear(ok)
	blocked := wet
	blocked.Blocked = []script.Cell{{X: 1, Y: 1}}
	_, ok = tiles.Path(from, to, blocked)
	w.hear(ok)
	w.hear(tiles.Reach(from, 1, wet), tiles.InGroup(script.Cell{X: 1}, "wall"))
	tiles.SetTile(script.Cell{X: 1}, 0)
	path, _ = tiles.Path(from, to, wet)
	w.hear(path)
	w.hear(tiles.CellAt(script.Vec2{X: 9, Y: -1}), tiles.Center(to))
	tiles.SetTile(from, 99)
	if trees, ok := ctx.Entity(w.Trees); ok {
		more, _ := trees.Map()
		wet.Maps = []script.Map{more}
		path, ok = tiles.Path(from, to, wet)
		w.hear(path, ok)
		w.hear(more.InGroup(script.Cell{X: 1}, "wall"), more.InGroup(script.Cell{}, "wall"))
	}
}

func (w *Walker) Update(ctx script.Context, dt float64) {}
