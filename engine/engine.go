// Package engine is the library a game's main function imports.
package engine

import (
	"cmp"
	"errors"
	"image"
	"image/color"
	"io/fs"
	"log/slog"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// Run runs the game with the scripts of its package scripts, until its window is closed.
// Everything else about the game is in the settings in game.toml. Unless its files are packed,
// a game must run from its own directory, because paths are relative to it.
func Run(host *script.Host) error {
	settings, noSettings := data.LoadSettings(gameFiles())
	g, err := newGame(settings, host)
	if err != nil {
		return errors.Join(noSettings, err)
	}
	if err := keepLog(g.disk.dir, settings); err != nil {
		slog.Warn("log not written to a file", "error", err)
	}
	// An editor has the data and the scenes, perhaps not saved yet, so the files do
	// not count. A broken one must not keep the game from starting either.
	g.editor, err = editorlink.Connect(g)
	if errors.Is(err, editorlink.ErrClosed) {
		return nil // it only wanted to know something about the game
	} else if err != nil {
		return err
	}
	g.scripts.LogProblems()
	if !g.editor.Connected() {
		if noSettings != nil {
			return noSettings
		}
		if err := g.open(g.settings.Start); err != nil {
			return err
		}
	}
	g.sounds.audible = !g.editor.Windowless()
	switch {
	case !g.editor.Connected():
		return window.Run(g, window.Options{Title: g.settings.Title, Size: g.windowSize})
	case g.editor.Windowless():
		return g.runWithoutWindow()
	}
	return g.runWithEditor()
}

// game is what runs in the window.
type game struct {
	settings  api.GameSettings
	adjust    func(*api.GameSettings) // what a test changes in them, or nil
	source    fs.FS                   // its files; paths in there have a /, on every system
	scripts   *scripting.Manager
	systems   []*system // in the order they run
	images    images
	models    models
	poses     map[*scene.Component]posed // of the models that were drawn last
	meshes    meshes
	textures  map[api.ImageRef]texture // of the images on meshes
	in3D      bool                     // something is in the 3D world
	pictures  pictures                 // of the systems
	overlays  overlays
	views     views
	files     changes
	sheets    sheets
	actions   *api.Actions
	fonts     fonts
	templates map[api.TemplateRef]*scene.Template // each loaded once
	editor    editorlink.Link
	global    *world // the scene that is always there; nil if the game has none
	current   *world
	editing   paths.InGame // the file of the scene that is open in the editor
	wishes    wishes
	promised  map[api.EntityID]bool // entities that wait to be made
	pointer   pointer
	focus     focus
	keys      map[api.Key]bool // those that are down
	sounds    *sounds
	disk      *disk
	speed     float64 // of the game's time; 0 is a pause
	plain     plainFrames
	clock     float64                       // how long tiles have been animated, in seconds of the game
	realClock float64                       // the same, whatever the speed of the game is
	arranged  bool                          // what arrange does is up to date
	stacked   map[*scene.Entity]api.Vec2    // the size of every Stack
	themes    []*scene.Theme                // those that count for the whole game
	warned    map[string]bool               // see warnOnce
	log       *slog.Logger                  // nil for the usual one
	alone     bool                          // it cannot go to other scenes or quit
	over      bool                          // a script has quit
	daylight  bool                          // the 3D world has a light if nothing in it is one
	dark      bool                          // the 3D world has a black sky if nothing in it has Surroundings
	cutout    bool                          // the eye of the editor sees neither the sky nor a grid
	previews  previews                      // for the editor
	scenery   scenery                       // for the editor
	makers    map[api.EntityID]api.EntityID // in the game of a scenery: the stand-in that an entity comes from
	canvas    *graphics.Target              // the SmallScreen before it is enlarged; nil until it is drawn

	components *scene.Catalogue // the types that there are
}

// newGame returns a game without anything in it yet: call open, or let an editor
// load it.
func newGame(settings api.GameSettings, host *script.Host) (*game, error) {
	scripts, err := scripting.NewManager(paths.Here, gameFiles(), host)
	if err != nil {
		return nil, err
	}
	disk, err := newDisk(settings.PlayerFolder)
	if err != nil {
		return nil, err
	}
	return newGameWith(settings, scripts, disk), nil
}

// newGameWith is newGame with scripts that are loaded already.
func newGameWith(settings api.GameSettings, scripts *scripting.Manager, disk *disk) *game {
	g := bareGame(settings, gameFiles(), disk)
	g.scripts = scripts
	scripts.WatchData(g.useData)
	scripts.WatchSystems(g.replaceSystems)
	return g
}

// bareGame returns a game that has no scripts yet.
func bareGame(settings api.GameSettings, source fs.FS, disk *disk) *game {
	g := &game{settings: settings, source: source, disk: disk, editor: editorlink.None, images: images{}, models: models{}, meshes: meshes{}, textures: map[api.ImageRef]texture{}, poses: map[*scene.Component]posed{}, files: newChanges(), fonts: newFonts(source, settings.SmallScreen), warned: map[string]bool{}, plain: plainFrames{}, sounds: newSounds(source), speed: 1, focus: newFocus(), templates: map[api.TemplateRef]*scene.Template{}, components: scene.EngineTypes().With(api.Components())}
	g.useActions(nil)
	return g
}

// open starts the game from its files, in the scene start.
func (g *game) open(start api.SceneRef) (err error) {
	if !start.IsSet() {
		return errNoStart
	}
	if err := g.scripts.FollowData(); err != nil {
		return err
	}
	if g.systems, err = newSystems(g.scripts.Systems()); err != nil {
		return err
	}
	if g.current, err = g.openWorld(start); err != nil {
		return err
	}
	if g.settings.Global.IsSet() {
		g.global, err = g.openWorld(g.settings.Global)
	}
	return err
}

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
	g.scenery.update(g)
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
	g.point(mouse)
	g.typed(keys)
	g.step(dt)
	g.hear()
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
		A: float64(part.Dx()) / float64(g.settings.Width), X: float64(part.Min.X),
		D: float64(part.Dy()) / float64(g.settings.Height), Y: float64(part.Min.Y),
	}
	if !g.overlays.wanted.HidePictures {
		g.renderScene(target, part, view)
	}
	g.drawOverlays(target.Part(part), view, g.lens(), false)
}

// renderScene is render without the overlays.
func (g *game) renderScene(target *graphics.Target, part image.Rectangle, view scene.Matrix) {
	if !g.settings.SmallScreen {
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
	size := fit(g.screen(), space, g.settings.WholeSteps)
	return image.Rectangle{Max: size}.Add(space.Sub(size).Div(2))
}

// screen is the size of what the player sees, in the game's own pixels.
func (g *game) screen() image.Point { return image.Pt(g.settings.Width, g.settings.Height) }
