package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Road{Pause: 4} })
}

// Road is on the map. It knows where cards block the way, sends goblins down the
// road, and tells them how to get to the other end.
type Road struct {
	Pause  float64 // seconds between two goblins
	Goblin script.TemplateRef

	state roadState
}

type roadState struct{ Blocked []script.Cell }

func (r *Road) ScriptName() string { return "Road" }

func (r *Road) Handlers() []script.Handler {
	return []script.Handler{script.On(r.Send), script.On(r.Guide), script.On(r.Build)}
}

func (r *Road) Start(ctx script.Context) { ctx.After(1, GoblinDue{}) }

func (r *Road) Update(ctx script.Context, dt float64) {}

func (r *Road) Send(ctx script.Context, due GoblinDue) {
	ctx.After(r.Pause, GoblinDue{})
	if tiles, ok := ctx.Map(); ok {
		start, _ := ends(tiles)
		ctx.SpawnUnder(ctx.ID(), r.Goblin, tiles.Center(start))
	}
}

// Guide tells a goblin which way to go.
func (r *Road) Guide(ctx script.Context, asked WayAsked) {
	tiles, ok := ctx.Map()
	if !ok {
		return
	}
	_, end := ends(tiles)
	cells, ok := tiles.Path(tiles.CellAt(asked.From), end, onFoot(r.state.Blocked))
	if !ok {
		return
	}
	var way []script.Vec2
	for _, cell := range cells {
		way = append(way, tiles.Center(cell))
	}
	ctx.Send(asked.Goblin, WayFound{Way: way})
}

// Build puts a card on its field, unless that would block the only way.
func (r *Road) Build(ctx script.Context, asked BuildAsked) {
	tiles, ok := ctx.Map()
	field, there := ctx.Entity(asked.Card.Field)
	if !ok || !there {
		return
	}
	blocked := append([]script.Cell{}, r.state.Blocked...)
	middle := tiles.CellAt(field.Position()) // a field is three cells wide and two high
	for x := middle.X - 1; x <= middle.X+1; x++ {
		blocked = append(blocked, script.Cell{X: x, Y: middle.Y - 1}, script.Cell{X: x, Y: middle.Y})
	}
	start, end := ends(tiles)
	if _, ok := tiles.Path(start, end, onFoot(blocked)); !ok {
		return
	}
	r.state.Blocked = blocked
	ctx.Announce(Built{Card: asked.Card})
	ctx.Announce(RoadChanged{})
}

// onFoot is how goblins move: they like the road best.
func onFoot(blocked []script.Cell) script.PathRules {
	return script.PathRules{
		Walls:   []string{"wall", "water"},
		Costs:   map[string]float64{"grass": 3},
		Blocked: blocked,
	}
}

// ends returns where the road enters the map on the left, and leaves it on the
// right.
func ends(tiles script.Map) (start, end script.Cell) {
	columns, rows := tiles.Size()
	end.X = columns - 1
	for y := range rows {
		if tiles.InGroup(script.Cell{X: start.X, Y: y}, "road") {
			start.Y = y
		}
		if tiles.InGroup(script.Cell{X: end.X, Y: y}, "road") {
			end.Y = y
		}
	}
	return start, end
}

func (r *Road) SaveState() ([]byte, error) { return script.Encode(r.state) }

func (r *Road) LoadState(data []byte) error { return script.Decode(data, &r.state) }
