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

// Run runs the game until its window is closed. Games must run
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
	switch {
	case !g.editor.Connected():
		return ebiten.RunGame(g)
	case g.editor.Windowless():
		return g.runWithoutWindow()
	}
	return g.runWithEditor()
}

// game connects the engine to Ebitengine's loop.
type game struct {
	width, height int
	scripts       *scripting.Manager
	scriptIDs     map[*scene.Component]int // what the manager calls them
	scenePath     string
	scene         *scene.Scene
	images        images
	editor        editorlink.Link
}

func newGame(cfg Config) (*game, error) {
	s, warnings, err := scene.Load(cfg.Scene)
	if err != nil {
		return nil, err
	}
	logUnused(warnings)
	scripts, err := scripting.NewManager(".", cfg.Scripts)
	if err != nil {
		return nil, err
	}
	g := &game{width: cfg.Width, height: cfg.Height, scenePath: cfg.Scene, scripts: scripts, images: images{}}
	if err := g.setScene(s, nil); err != nil {
		return nil, err
	}
	return g, nil
}

func logUnused(warnings []string) {
	for _, w := range warnings {
		slog.Warn("scene content not used", "detail", w)
	}
}

// setScene replaces the running scene. Scripts that have a state continue from
// it. If it fails, the old scene stays.
func (g *game) setScene(s *scene.Scene, states []scene.ScriptState) error {
	ids := map[*scene.Component]int{}
	for _, e := range s.Entities() {
		if err := g.addEntity(e, ids); err != nil {
			g.removeScripts(ids)
			return fmt.Errorf("entity %s: %w", e, err)
		}
	}
	for _, state := range states {
		if e := s.Entity(state.Entity); e != nil && state.Component >= 0 && state.Component < len(e.Components) {
			if id, ok := ids[e.Components[state.Component]]; ok {
				g.scripts.Restore(id, state.Snapshot)
			}
		}
	}
	g.removeScripts(g.scriptIDs)
	g.scene, g.scriptIDs = s, ids
	return nil
}

func (g *game) removeScripts(ids map[*scene.Component]int) {
	for _, id := range ids {
		g.scripts.Remove(id)
	}
}

// addEntity loads what an entity's components need, and adds the scripts that
// are not in ids yet.
func (g *game) addEntity(e *scene.Entity, ids map[*scene.Component]int) error {
	for _, sprite := range scene.ComponentsOf[scene.Sprite](e) {
		if sprite.Image == "" {
			continue // it has not been chosen yet
		}
		if err := g.images.load(sprite.Image); err != nil {
			return err
		}
	}
	for _, c := range e.Components {
		s, ok := c.Data.(*scene.Script)
		if _, running := ids[c]; !ok || running {
			continue
		}
		id, err := g.scripts.Attach(s.Name, s.Fields.Fields, scriptContext{entity: e, script: s.Name})
		if err != nil {
			return fmt.Errorf("attach script: %w", err)
		}
		ids[c] = id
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

func (g *game) Draw(screen *ebiten.Image) { g.drawScene(screen, ebiten.GeoM{}) }

func (g *game) Layout(_, _ int) (int, int) { return g.width, g.height }
