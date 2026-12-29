package scripts

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Board is data whose workbench shows it with Show.
type Board struct {
	Tiles []BoardTile
	Wrong string // what the surface does wrong
}

// BoardTile is one thing on a Board.
type BoardTile struct {
	Name  string
	Place script.Vec2
	Crate bool // it is in the 3D world
	Says  string
	Leave bool // it goes away when it hears that
}

func init() {
	script.RegisterData("boards", func() Board { return Board{} })
	show := func(p script.Preview, key script.Ref[Board]) {
		board, _ := key.Get()
		for _, tile := range board.Tiles {
			if tile.Crate {
				p.Show3D(tile.Name, "crate", script.Vec3{X: tile.Place.X}, nil)
				continue
			}
			says := tile.Says
			if slices.Contains(p.Selected(), tile.Name) {
				says += " selected"
			}
			p.Show(tile.Name, "tile", tile.Place, Written{Text: says, Leave: tile.Leave})
		}
		switch board.Wrong {
		case "loop":
			for {
			}
		case "spawn":
			p.Spawn("tile", script.Vec2{})
		}
		handle := p.Handle("Handle", script.Vec2{X: 5})
		p.Update(func(dt float64) {
			if handle.Place().X == 99 {
				p.Show("late", "tile", script.Vec2{}, nil)
			}
		})
	}
	script.RegisterPreview(show)
	script.RegisterWorkbench("Board", func(w *script.Workbench[Board]) { w.Surface(show) })
}

// Written is a message to a Tile.
type Written struct {
	Text  string
	Leave bool
}

// Tile keeps what it hears.
type Tile struct {
	Text  string
	Heard int
	Age   float64
}

func (t *Tile) ScriptName() string { return "Tile" }

func (t *Tile) Handlers() []script.Handler { return []script.Handler{script.On(t.Hear)} }

func (t *Tile) Hear(ctx script.Context, w Written) {
	t.Text = w.Text
	t.Heard++
	if w.Leave {
		ctx.Destroy(ctx.ID())
	}
}

func (t *Tile) Update(ctx script.Context, dt float64) { t.Age += dt }
