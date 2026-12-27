// Package engine is the library a game's main function imports.
package engine

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// Config describes a game.
type Config struct {
	Title         string
	Width, Height int
	Scripts       *script.Host // from the game's scripts package
	Entities      []Entity
}

// Run opens the window and runs the game until it is closed. Dev builds must
// run from the game's directory, because they read its scripts from there.
func Run(cfg Config) error {
	scripts, err := scripting.NewManager(".", cfg.Scripts)
	if err != nil {
		return err
	}
	g := &game{width: cfg.Width, height: cfg.Height, scripts: scripts}
	for _, spec := range cfg.Entities {
		e := newEntity(spec)
		g.entities = append(g.entities, e)
		if spec.Script == "" {
			continue
		}
		if err := scripts.Attach(spec.Script, e); err != nil {
			return fmt.Errorf("attach script: %w", err)
		}
	}
	ebiten.SetWindowTitle(cfg.Title)
	ebiten.SetWindowSize(cfg.Width, cfg.Height)
	return ebiten.RunGame(g)
}

// game connects the engine to Ebitengine's loop.
type game struct {
	width, height int
	scripts       *scripting.Manager
	entities      []*entity
}

func (g *game) Update() error {
	g.scripts.Update(1 / float64(ebiten.TPS()))
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	for _, e := range g.entities {
		e.draw(screen)
	}
}

func (g *game) Layout(_, _ int) (int, int) { return g.width, g.height }
