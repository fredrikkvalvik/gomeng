// Package engine is the library a game's main function imports.
package engine

import (
	"errors"
	"log/slog"
	"path/filepath"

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
	Global        string       // path of a scene that stays when others come and go, if the game has one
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
	config    Config
	scripts   *scripting.Manager
	images    images
	templates map[string]*scene.Template // by name, each loaded once
	editor    editorlink.Link
	global    *world // the scene that is always there; nil if the game has none
	current   *world
	editing   string // the file of the scene that is open in the editor
	wishes    wishes
}

func newGame(cfg Config) (*game, error) {
	scripts, err := scripting.NewManager(".", cfg.Scripts)
	if err != nil {
		return nil, err
	}
	g := &game{config: cfg, scripts: scripts, images: images{}, templates: map[string]*scene.Template{}}
	if g.current, err = g.openWorld(cfg.Scene); err != nil {
		return nil, err
	}
	if cfg.Global != "" {
		if g.global, err = g.openWorld(cfg.Global); err != nil {
			return nil, err
		}
	}
	return g, nil
}

// pathOf returns the file of a scene, by its name.
func (g *game) pathOf(name string) string {
	return filepath.Join(filepath.Dir(g.config.Scene), name+".toml")
}

func templatePath(name string) string { return filepath.Join(scene.TemplateDir, name+".toml") }

func logUnused(warnings []string) {
	for _, w := range warnings {
		slog.Warn("scene content not used", "detail", w)
	}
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
		g.step(1 / float64(ebiten.TPS()))
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { g.drawScene(screen, ebiten.GeoM{}) }

func (g *game) Layout(_, _ int) (int, int) { return g.config.Width, g.config.Height }
