package scripts

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Board is data whose preview is made with Show.
type Board struct {
	Tile  script.TemplateRef `optional:"true"` // what a tile is made of
	Crate script.TemplateRef `optional:"true"` // the same for one in the 3D world
	Tiles []BoardTile
	Wrong string // what the preview does wrong

	Around script.Vec3 // how much the preview shows at least
	Night  bool        // the preview is dark
}

// BoardTile is one thing on a Board.
type BoardTile struct {
	Name  script.MarkName
	Place script.Vec2
	Crate bool // it is in the 3D world
	Says  string
	Leave bool // it goes away when it hears that
}

func init() {
	script.RegisterData("boards", func() Board { return Board{} })
	script.RegisterPreview(func(p script.Preview, key script.Ref[Board]) {
		board, _ := key.Get()
		p.Around(board.Around)
		if board.Night {
			p.Dark()
		}
		for _, tile := range board.Tiles {
			if tile.Crate {
				p.Show3D(string(tile.Name), board.Crate, script.Vec3{X: tile.Place.X}, nil)
				continue
			}
			says := tile.Says
			if slices.Contains(p.Selected(), tile.Name) {
				says += " selected"
			}
			p.Show(string(tile.Name), board.Tile, tile.Place, Written{Text: says, Leave: tile.Leave})
		}
		switch board.Wrong {
		case "loop":
			for {
			}
		case "spawn":
			p.Spawn(board.Tile, script.Vec2{})
		}
		handle := p.Handle("Handle", script.Vec2{X: 5})
		p.Update(func(dt float64) {
			if handle.Place().X == 99 {
				p.Show("late", board.Tile, script.Vec2{}, nil)
			}
		})
	})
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
		ctx.Destroy(ctx.Ref())
	}
}

func (t *Tile) Update(ctx script.Context, dt float64) { t.Age += dt }
