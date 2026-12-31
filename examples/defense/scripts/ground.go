package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Ground{} })
}

// Ground is on the map. It knows what is built where, decides what can be put on
// a cell, and finds the way to the castle.
type Ground struct {
	Play script.SoundRef // what it sounds like when a card is played

	Grass, Road, Gate, Wall, Water script.TileGroupRef

	state groundState
}

type groundState struct {
	Built []script.Cell // enemies walk around these
}

func (g *Ground) ScriptName() string { return "Ground" }

func (g *Ground) Handlers() []script.Handler {
	return []script.Handler{script.On(g.Mark), script.On(g.Unmark), script.On(g.Place), script.On(g.Guide)}
}

// Mark shows if the card that is held fits on the cell below it.
func (g *Ground) Mark(ctx script.Context, aiming Aiming) {
	tiles, ok := ctx.Map()
	card := cardOf(aiming.Kind)
	if !ok || !card.Tower.IsSet() {
		return
	}
	cell := tiles.CellAt(aiming.At)
	why := g.refusal(ctx, tiles, card, cell)
	ctx.Announce(Marked{Kind: aiming.Kind, At: tiles.Center(cell), Fits: why == ""})
	ctx.Announce(Hinted{Words: why})
}

// Unmark is here and not in the marker, because a card can be moved and dropped in
// one update. The answer to the first would then reach the marker after the drop.
func (g *Ground) Unmark(ctx script.Context, over AimingOver) {
	ctx.Announce(Unmarked{})
	ctx.Announce(Hinted{})
}

// Place lets a card do what it does, if it can be done there.
func (g *Ground) Place(ctx script.Context, asked PlaceAsked) {
	tiles, ok := ctx.Map()
	if !ok {
		return
	}
	card, cell := cardOf(asked.Card.Kind), tiles.CellAt(asked.Card.At)
	if why := g.refusal(ctx, tiles, card, cell); why != "" {
		ctx.Announce(Refused{Why: why})
		return
	}
	if kind, ok := card.Tower.Get(); ok {
		if kind.Does != bursts { // enemies step on those
			g.state.Built = append(g.state.Built, cell)
		}
		tower := ctx.SpawnUnder(ctx.Ref(), kind.Template, tiles.Center(cell))
		ctx.Send(tower, BeTower{Kind: card.Tower})
	}
	sound.Play(ctx, g.Play)
	ctx.Announce(Played{Card: asked.Card})
}

// refusal says why a card cannot be put on a cell. It is empty if it can.
func (g *Ground) refusal(ctx script.Context, tiles script.Map, card CardKind, cell script.Cell) string {
	if !card.Tower.IsSet() {
		return ""
	}
	for _, built := range g.state.Built {
		if built == cell {
			return "Something stands there already"
		}
	}
	for trap := range script.All[Trap](ctx) {
		if tiles.CellAt(trap.Position()) == cell {
			return "Something lies there already"
		}
	}
	if towerOf(card.Tower).Does == bursts {
		if !tiles.InGroup(cell, g.Grass) && !tiles.InGroup(cell, g.Road) {
			return "No enemy can step there"
		}
		return ""
	}
	if !tiles.InGroup(cell, g.Grass) {
		return "Build on free grass"
	}
	if _, open := g.way(tiles, append(append([]script.Cell{}, g.state.Built...), cell)); !open {
		return "That would close the last way to the castle"
	}
	return ""
}

func (g *Ground) Guide(ctx script.Context, asked WayAsked) {
	tiles, ok := ctx.Map()
	if !ok {
		return
	}
	cells, ok := g.way(tiles, g.state.Built)
	if !ok {
		return
	}
	start, _ := g.ends(tiles)
	places := []script.Vec2{tiles.Center(start).Sub(script.Vec2{X: 1}), tiles.Center(start)}
	for _, cell := range cells {
		places = append(places, tiles.Center(cell))
	}
	ctx.Announce(WayFound{Way: places})
}

// way returns the cells that enemies walk through. They like the road best.
func (g *Ground) way(tiles script.Map, built []script.Cell) (cells []script.Cell, open bool) {
	start, end := g.ends(tiles)
	return tiles.Path(start, end, script.PathRules{
		Walls:   []script.TileGroupRef{g.Wall, g.Water},
		Costs:   map[script.TileGroupRef]float64{g.Grass: 2},
		Blocked: built,
	})
}

// ends returns where the road enters the map on the left, and the gate of the
// castle.
func (g *Ground) ends(tiles script.Map) (start, end script.Cell) {
	columns, rows := tiles.Size()
	for y := range rows {
		if tiles.InGroup(script.Cell{Y: y}, g.Road) {
			start.Y = y
		}
		for x := range columns {
			if at := (script.Cell{X: x, Y: y}); tiles.InGroup(at, g.Gate) {
				end = at
			}
		}
	}
	return start, end
}

func (g *Ground) SaveState() ([]byte, error) { return script.Encode(g.state) }

func (g *Ground) LoadState(data []byte) error { return script.Decode(data, &g.state) }
