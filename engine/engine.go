// Package engine is the library a game's main function imports.
package engine

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"log/slog"
	"path"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// Config describes a game.
type Config struct {
	// ID names the directory where the game saves. It has only the letters a to z,
	// digits, - and _. Never change it, or players lose what they have saved.
	ID    string
	Title string
	// Version is a number to raise with every version that players get. It is in the log
	// and in every saved game, and an older version refuses the games of a newer one.
	Version       int
	Width, Height int // of the game's screen, in its own pixels
	// UnitPixels is how many pixels make one unit in the world: 1 if it is left
	// out. Positions are in units, except on what is Fixed. Sizes in components
	// are in pixels, like those of images.
	UnitPixels float64
	// Filter is how images are drawn larger than they are: Crisp if it is left out.
	// A Sheet can have another one.
	Filter Filter
	// SmallScreen draws the game on a screen of exactly Width by Height pixels, and
	// then enlarges that. Everything is moved to its pixels. If it is left out, the
	// game is drawn with all the pixels of the window.
	SmallScreen bool
	// WholeSteps enlarges the game only by whole numbers to fill the window, with
	// black around it.
	WholeSteps bool
	Scripts    *script.Host // from the game's scripts package
	// Scene is the scene to start with, by its name: "menu" is scenes/menu.toml.
	Scene api.SceneName
	// Global is a scene that stays when others come and go, if the game has one.
	Global api.SceneName
}

// Filter is how an image is drawn larger than it is.
type Filter = api.Filter

const (
	Crisp  = api.Crisp  // keeps its pixels, for pixel art
	Smooth = api.Smooth // blends them, for detailed pictures
)

// Run runs the game until its window is closed. Unless its files are packed, a game
// must run from its own directory, because paths are relative to it.
func Run(cfg Config) error {
	g, err := newGame(cfg)
	if err != nil {
		return err
	}
	if err := keepLog(g.saves.dir, cfg); err != nil {
		slog.Warn("log not written to a file", "error", err)
	}
	// An editor has the data and the scenes, perhaps not saved yet, so the files do
	// not count. A broken one must not keep the game from starting either.
	if g.editor, err = editorlink.Connect(g); err != nil {
		return err
	}
	g.scripts.LogProblems()
	if !g.editor.Connected() {
		if err := g.open(); err != nil {
			return err
		}
	}
	g.sounds.audible = !g.editor.Windowless()
	switch {
	case !g.editor.Connected():
		return window.Run(g, window.Options{Title: cfg.Title, Size: g.windowSize})
	case g.editor.Windowless():
		return g.runWithoutWindow()
	}
	return g.runWithEditor()
}

// game is what runs in the window.
type game struct {
	config    Config
	source    fs.FS // its files; paths in there have a /, on every system
	scripts   *scripting.Manager
	systems   []*system // in the order they run
	images    images
	models    models
	poses     map[*scene.Component]posed // of the models that were drawn last
	in3D      bool                       // something is in the 3D world
	views     views
	files     changes
	sheets    sheets
	actions   *api.Actions
	fonts     fonts
	templates map[string]*scene.Template // by name, each loaded once
	editor    editorlink.Link
	global    *world // the scene that is always there; nil if the game has none
	current   *world
	editing   string // the file of the scene that is open in the editor
	wishes    wishes
	promised  map[string]bool // IDs of entities that wait to be made
	pointer   pointer
	focus     focus
	keys      map[api.Key]bool // those that are down
	sounds    *sounds
	saves     *saves
	music     *scene.Music // what should play, or nil
	speed     float64      // of the game's time; 0 is a pause
	plain     plainFrames
	clock     float64                    // how long tiles have been animated, in seconds of the game
	realClock float64                    // the same, whatever the speed of the game is
	arranged  bool                       // what arrange does is up to date
	stacked   map[*scene.Entity]api.Vec2 // the size of every Stack
	themes    []*scene.Theme             // those that count for the whole game
	warned    map[string]bool            // see warnOnce
	log       *slog.Logger               // nil for the usual one
	alone     bool                       // it cannot go to other scenes or to saved games, or quit
	over      bool                       // a script has quit
	daylight  bool                       // the 3D world has a light if nothing in it is one
	cutout    bool                       // the eye of the editor sees neither the sky nor a grid
	previews  previews                   // for the editor
	canvas    *graphics.Target           // the SmallScreen before it is enlarged; nil until it is drawn

	components *scene.Catalogue // the types that there are
}

// checkScenes says what to write if a scene is named by its path.
func (cfg Config) checkScenes() error {
	for _, scene := range []api.SceneName{cfg.Scene, cfg.Global} {
		name := strings.TrimSuffix(strings.TrimPrefix(path.Clean(string(scene)), "scenes/"), ".toml")
		if scene != "" && name != string(scene) {
			return fmt.Errorf("engine.Config has the path of a scene, %q: write its name, %q", scene, name)
		}
	}
	return nil
}

// newGame returns a game without anything in it yet: call open, or let an editor
// load it.
func newGame(cfg Config) (*game, error) {
	if cfg.UnitPixels < 0 {
		return nil, fmt.Errorf("UnitPixels cannot be negative, but is %v", cfg.UnitPixels)
	}
	if err := cfg.checkScenes(); err != nil {
		return nil, err
	}
	scripts, err := scripting.NewManager(".", gameFiles(), cfg.Scripts)
	if err != nil {
		return nil, err
	}
	saves, err := newSaves(cfg.ID)
	if err != nil {
		return nil, err
	}
	return newGameWith(cfg, scripts, saves), nil
}

// newGameWith is newGame with scripts that are loaded already.
func newGameWith(cfg Config, scripts *scripting.Manager, saves *saves) *game {
	g := bareGame(cfg, gameFiles(), saves)
	g.scripts = scripts
	scripts.WatchData(g.useData)
	scripts.WatchSystems(g.replaceSystems)
	return g
}

// bareGame returns a game that has no scripts yet.
func bareGame(cfg Config, source fs.FS, saves *saves) *game {
	g := &game{config: cfg, source: source, saves: saves, editor: editorlink.None, images: images{}, models: models{}, poses: map[*scene.Component]posed{}, files: newChanges(), fonts: newFonts(source, cfg.SmallScreen), warned: map[string]bool{}, plain: plainFrames{}, sounds: newSounds(source), speed: 1, focus: newFocus(), templates: map[string]*scene.Template{}, components: scene.EngineTypes().With(api.Components())}
	volume := saves.loadVolume()
	g.sounds.setVolume(volume.Sounds, volume.Music)
	g.useActions(nil)
	return g
}

// open starts the game from its files.
func (g *game) open() (err error) {
	if err := g.scripts.FollowData(); err != nil {
		return err
	}
	if g.systems, err = newSystems(g.scripts.Systems()); err != nil {
		return err
	}
	if g.current, err = g.openWorld(scenePath(g.config.Scene)); err != nil {
		return err
	}
	if g.config.Global != "" {
		g.global, err = g.openWorld(scenePath(g.config.Global))
	}
	return err
}

// scenePath returns the file of a scene, by its name.
func scenePath(name api.SceneName) string { return filekind.Path(api.FileScene, string(name)) }

func templatePath(name string) string { return path.Join(scene.TemplateDir, name+".toml") }

func (g *game) logUnused(warnings []string) {
	for _, w := range warnings {
		g.logger().Warn("scene content not used", "detail", w)
	}
}

func (g *game) logger() *slog.Logger { return cmp.Or(g.log, slog.Default()) }

// Update lets one update of the window pass.
func (g *game) Update() error {
	if err := g.editor.Update(); errors.Is(err, editorlink.ErrClosed) {
		slog.Info("the editor is gone, so the game stops")
		return window.ErrOver
	} else if err != nil {
		return err
	}
	g.scripts.Reload(g.spawnWished)
	g.reloadImages()
	g.previews.update(g)
	playing := g.editor.Playing()
	g.sounds.pause(!playing)
	if !playing {
		return nil
	}
	input := window.Now()
	g.play(1/window.UpdatesPerSecond, g.readMouse(input), typing{pressed: input.Pressed, held: input.Held, scrolled: input.Scrolled})
	if !g.over {
		return nil
	}
	if !g.editor.Connected() {
		return window.ErrOver
	}
	g.over = false
	return g.editor.Pause() // as when the user closes the window
}

// play lets dt seconds of the game pass, with what the player does meanwhile.
func (g *game) play(dt float64, mouse pointing, keys typing) {
	g.begin() // before the player can do anything to it
	g.refocus()
	g.saves.keepVolume(volume{g.sounds.soundVolume, g.sounds.musicVolume}, dt)
	g.point(mouse)
	g.typed(keys)
	g.step(dt)
	g.hear(dt)
}

// Draw draws the game as large as fits in the window, with black around it if
// the shape differs.
func (g *game) Draw(target *graphics.Target) {
	g.render(target, g.shownIn(target.Bounds().Size()))
}

// render draws the game's screen in a part of target.
func (g *game) render(target *graphics.Target, part image.Rectangle) {
	g.views.forget()
	view := scene.Matrix{
		A: float64(part.Dx()) / float64(g.config.Width), X: float64(part.Min.X),
		D: float64(part.Dy()) / float64(g.config.Height), Y: float64(part.Min.Y),
	}
	if !g.config.SmallScreen {
		g.drawScene(target.Part(part), view, g.lens()) // so that nothing sticks out
		return
	}
	if g.canvas == nil {
		g.canvas = graphics.NewTarget(g.screen())
	}
	g.canvas.Fill(color.Black)
	g.drawScene(g.canvas, scene.NewTransform().Matrix(), g.lens())
	shown := g.canvas.Image()
	draw.Image(target, shown, view, graphics.White, draw.Crisp, draw.Whole(shown)...)
}

// maxWindow is how much of the display a new window takes at most, in
// each direction.
const maxWindow = 0.75

// windowSize returns how large the window begins on a display of a size: enlarged as
// often as there is space for, or in the size of the game.
func (g *game) windowSize(display image.Point) image.Point {
	size := g.screen()
	space := image.Pt(int(float64(display.X)*maxWindow), int(float64(display.Y)*maxWindow))
	if larger := fit(size, space, true); larger.X > size.X {
		size = larger
	}
	return size
}

// shownIn returns where the game's screen is in a window of a size.
func (g *game) shownIn(space image.Point) image.Rectangle {
	size := fit(g.screen(), space, g.config.WholeSteps)
	return image.Rectangle{Max: size}.Add(space.Sub(size).Div(2))
}

// screen is the size of what the player sees, in the game's own pixels.
func (g *game) screen() image.Point { return image.Pt(g.config.Width, g.config.Height) }
