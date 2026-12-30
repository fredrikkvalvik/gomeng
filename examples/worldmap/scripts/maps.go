package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("maps", func() WorldMap { return WorldMap{} })
	script.Register(func() script.Script { return &MapView{} })
	script.Register(func() script.Script { return &PlaceView{} })
	script.Register(func() script.Script { return &PathView{} })
}

// WorldMap is an entry of the table maps.
type WorldMap struct {
	PlaceTemplate script.TemplateRef // what each place is made of, with the script PlaceView
	PathTemplate  script.TemplateRef // the same for each path, with the script PathView

	Places []Place
	Paths  []Path
}

// Place is somewhere to go on a map.
type Place struct {
	Key  string // what paths call it
	Name string
	Kind PlaceKind
	At   script.Vec2
}

// PlaceKind is what waits at a place.
type PlaceKind string

func (PlaceKind) Choices() []string { return []string{"fight", "shop", "boss"} }

// Path connects two places, by their keys.
type Path struct{ From, To string }

// at returns where a place is.
func (m WorldMap) at(key string) (at script.Vec2, ok bool) {
	for _, p := range m.Places {
		if p.Key == key {
			return p.At, true
		}
	}
	return at, false
}

// MapView shows a map in the game.
type MapView struct{ Map script.Ref[WorldMap] }

func (v *MapView) ScriptName() string { return "MapView" }

func (v *MapView) Start(ctx script.Context) {
	m, _ := v.Map.Get()
	for _, path := range m.Paths {
		from, ok := m.at(path.From)
		to, too := m.at(path.To)
		if ok && too {
			ctx.Send(ctx.Spawn(m.PathTemplate, from), Connect{From: from, To: to})
		}
	}
	for _, p := range m.Places {
		ctx.Send(ctx.Spawn(m.PlaceTemplate, p.At), BePlace{Place: p})
	}
}

func (v *MapView) Update(ctx script.Context, dt float64) {}

// BePlace tells an entity which place it is.
type BePlace struct {
	Place    Place
	Selected bool // in the editor
}

// PlaceView is on the template place.
type PlaceView struct{}

func (v *PlaceView) ScriptName() string { return "PlaceView" }

func (v *PlaceView) Update(ctx script.Context, dt float64) {}

func (v *PlaceView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *PlaceView) be(ctx script.Context, m BePlace) {
	ctx.SetPosition(m.Place.At)
	if panel, ok := script.Get[script.Panel](ctx); ok {
		panel.Color = map[PlaceKind]string{"shop": "#3c8ac0", "boss": "#8a4cc0"}[m.Place.Kind]
		if panel.Color == "" {
			panel.Color = "#c0503c"
		}
		script.Set(ctx, panel)
	}
	if name, ok := ctx.Child("Name"); ok {
		name.SetText(m.Place.Name)
	}
	if ring, ok := ctx.Child("Ring"); ok {
		ring.SetHidden(!m.Selected)
	}
}

// Connect tells an entity which places it is the path between.
type Connect struct{ From, To script.Vec2 }

// PathView is on the template path.
type PathView struct{}

func (v *PathView) ScriptName() string { return "PathView" }

func (v *PathView) Update(ctx script.Context, dt float64) {}

func (v *PathView) Handlers() []script.Handler { return []script.Handler{script.On(v.be)} }

func (v *PathView) be(ctx script.Context, m Connect) {
	way := m.To.Sub(m.From)
	ctx.SetPosition(m.From.Mix(m.To, 0.5))
	ctx.SetRotation(math.Atan2(way.Y, way.X) * 180 / math.Pi)
	if panel, ok := script.Get[script.Panel](ctx); ok {
		panel.Size.X = way.Length()
		script.Set(ctx, panel)
	}
}
