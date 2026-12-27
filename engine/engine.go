// Package engine is the library a game's main function imports.
package engine

import (
	"errors"
	"image"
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
	fonts     fonts
	templates map[string]*scene.Template // by name, each loaded once
	editor    editorlink.Link
	global    *world // the scene that is always there; nil if the game has none
	current   *world
	editing   string // the file of the scene that is open in the editor
	wishes    wishes
	pointer   pointer
	textless  map[string]bool // IDs of entities without a Text that scripts have tried to set
	window    image.Point     // the size of what Draw draws on, in pixels; zero without a window
}

func newGame(cfg Config) (*game, error) {
	scripts, err := scripting.NewManager(".", cfg.Scripts)
	if err != nil {
		return nil, err
	}
	g := &game{config: cfg, scripts: scripts, images: images{}, fonts: fonts{}, textless: map[string]bool{}, templates: map[string]*scene.Template{}}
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
		g.point(g.readMouse())
		g.step(1 / float64(ebiten.TPS()))
	}
	return nil
}

// Draw draws the game as large as fits in the window, with black around it if
// the shape differs.
func (g *game) Draw(window *ebiten.Image) {
	shown := g.shownIn(window.Bounds().Size())
	target := window.SubImage(shown).(*ebiten.Image) // so that nothing sticks out
	view := scene.Matrix{
		A: float64(shown.Dx()) / float64(g.config.Width), X: float64(shown.Min.X),
		D: float64(shown.Dy()) / float64(g.config.Height), Y: float64(shown.Min.Y),
	}
	g.drawScene(target, view)
}

// shownIn returns where the game's screen is in a window of a size.
func (g *game) shownIn(window image.Point) image.Rectangle {
	size := fit(g.screen(), window)
	return image.Rectangle{Max: size}.Add(window.Sub(size).Div(2))
}

// screen is the size of what the player sees, in the game's own pixels.
func (g *game) screen() image.Point { return image.Pt(g.config.Width, g.config.Height) }

// Layout asks for as many pixels as the window has on the display, so that text
// is sharp.
func (g *game) Layout(width, height int) (int, int) {
	density := ebiten.Monitor().DeviceScaleFactor()
	g.window = image.Pt(int(float64(width)*density), int(float64(height)*density))
	return g.window.X, g.window.Y
}
