// Package engine is the library a game's main function imports.
package engine

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// Config describes a game.
type Config struct {
	Title         string
	Width, Height int
	Scripts       *script.Host // from the game's scripts package
	Scene         string       // path of the scene file to start with
}

// Run opens the window and runs the game until it is closed. Games must run
// from their own directory, because paths are relative to it.
func Run(cfg Config) error {
	g, err := newGame(cfg)
	if err != nil {
		return err
	}
	if g.editor, err = editorlink.Connect(g); err != nil {
		return err
	}
	ebiten.SetWindowTitle(cfg.Title)
	ebiten.SetWindowSize(cfg.Width, cfg.Height)
	return ebiten.RunGame(g)
}

// game connects the engine to Ebitengine's loop.
type game struct {
	width, height int
	scripts       *scripting.Manager
	scriptIDs     map[*scene.Component]int // what the manager calls them
	scene         *scene.Scene
	images        images
	editor        editorlink.Link
}

func newGame(cfg Config) (*game, error) {
	s, warnings, err := scene.Load(cfg.Scene)
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		slog.Warn("scene content not used", "scene", cfg.Scene, "detail", w)
	}
	scripts, err := scripting.NewManager(".", cfg.Scripts)
	if err != nil {
		return nil, err
	}
	g := &game{width: cfg.Width, height: cfg.Height, scripts: scripts, scriptIDs: map[*scene.Component]int{}, scene: s, images: images{}}
	for _, e := range s.Entities() {
		if err := g.addEntity(e); err != nil {
			return nil, fmt.Errorf("entity %s: %w", e, err)
		}
	}
	return g, nil
}

// addEntity loads what an entity's components need.
func (g *game) addEntity(e *scene.Entity) error {
	for _, sprite := range scene.ComponentsOf[scene.Sprite](e) {
		if err := g.images.load(sprite.Image); err != nil {
			return err
		}
	}
	for _, c := range e.Components {
		s, ok := c.Data.(*scene.Script)
		if !ok {
			continue
		}
		id, err := g.scripts.Attach(s.Name, s.Fields.Fields, scriptContext{entity: e, script: s.Name})
		if err != nil {
			return fmt.Errorf("attach script: %w", err)
		}
		g.scriptIDs[c] = id
	}
	return nil
}

func (g *game) Update() error {
	if err := g.editor.Update(); errors.Is(err, editorlink.ErrClosed) {
		slog.Info("the editor is gone, so the game stops")
		return ebiten.Termination
	} else if err != nil {
		return err
	}
	g.scripts.Reload()
	if g.editor.Playing() {
		g.scripts.Update(1 / float64(ebiten.TPS()))
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	for _, e := range g.scene.Entities() {
		for _, sprite := range scene.ComponentsOf[scene.Sprite](e) {
			drawCentred(screen, g.images[sprite.Image], e.World())
		}
	}
}

func (g *game) Layout(_, _ int) (int, int) { return g.width, g.height }

func drawCentred(screen, img *ebiten.Image, m scene.Matrix) {
	size := img.Bounds().Size()
	var world ebiten.GeoM
	world.SetElement(0, 0, m.A)
	world.SetElement(0, 1, m.C)
	world.SetElement(0, 2, m.X)
	world.SetElement(1, 0, m.B)
	world.SetElement(1, 1, m.D)
	world.SetElement(1, 2, m.Y)

	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-float64(size.X)/2, -float64(size.Y)/2)
	op.GeoM.Concat(world)
	screen.DrawImage(img, &op)
}
