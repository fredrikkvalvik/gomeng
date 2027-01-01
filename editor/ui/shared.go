package ui

import (
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// shared is what there is one of, however many windows the editor has: the open project, and
// what the editor needs from the rest of the program.
type shared struct {
	system  string                   // see Outside
	current atomic.Pointer[controls] // see session

	open           func(dir paths.OnDisk) (controls, error)
	recentProjects func() []paths.OnDisk
	pickFolder     func() (paths.OnDisk, error) // paths.Nowhere if the user has cancelled
	pickPlace      func() (paths.OnDisk, error) // the same for where a new game goes
	newGamesIn     func() paths.OnDisk          // where the last one went
	makeGame       func(parent paths.OnDisk, name string) (dir paths.OnDisk, note string, err error)
	showFolder     func(dir paths.OnDisk) error // outside the editor
	settingsOf     func(dir paths.OnDisk) settings.Settings
	note           func(text string) // puts a line in the log
	fault          func(text string) // the same for what is wrong in the editor itself
	cache          session.Cache
	playSound      func(file paths.OnDisk) error // see Outside

	openWindow func(Content) SystemWindow
	toFront    func()      // the main window
	showMenu   func()      // the menu bar of the window with the focus
	unfocused  atomic.Bool // no window has it

	chosenUpdates *fluidui.Property[bool] // what the dialog has for updateUnfocused

	switching sync.Mutex // held while a project is opened
	quit      func()
	left      atomic.Bool // the user has decided to close the editor

	noProject  *fluidui.Property[bool]
	hasProject fluidui.Ref[bool]
	recent     *fluidui.Property[[]paths.OnDisk] // directories

	// The running game.
	status   *fluidui.Property[string]
	since    *fluidui.Property[time.Time] // see session.View, like failed
	failed   *fluidui.Property[string]
	running  *fluidui.Property[bool]
	stopped  *fluidui.Property[bool]
	playing  *fluidui.Property[bool]
	canPlay  fluidui.Ref[bool]
	entities *fluidui.Property[[]session.Entity]

	overlays     *fluidui.Property[session.Overlays]  // which of them the game draws
	overlayTypes *fluidui.Property[[]api.OverlayType] // all there are

	// The files of the project.
	dir           *fluidui.Property[paths.OnDisk] // the whole path
	projectName   fluidui.Ref[string]
	project       *fluidui.Property[contents]
	scenes        *fluidui.Property[[]paths.InGame]
	templates     *fluidui.Property[[]paths.InGame]
	scripts       *fluidui.Property[[]api.ScriptName]
	addable       *fluidui.Property[[]addable]
	files         *fluidui.Property[[]session.File]
	hasScene      *fluidui.Property[bool]
	sceneFile     *fluidui.Property[paths.InGame]   // or a template
	unsaved       *fluidui.Property[bool]           // something is
	unsavedScenes *fluidui.Property[[]paths.InGame] // and templates

	written    atomic.Pointer[map[paths.InGame]time.Time] // see writtenAt
	thumbnails *thumbnails
	code       *codeOpener
	colorWay   *chosenColorWay
	log        *shownLog
}

func newShared() *shared {
	s := &shared{
		noProject:     fluidui.NewProperty(true),
		recent:        fluidui.NewProperty([]paths.OnDisk(nil)),
		status:        fluidui.NewProperty(""),
		since:         fluidui.NewProperty(time.Time{}),
		failed:        fluidui.NewProperty(""),
		running:       fluidui.NewProperty(false),
		stopped:       fluidui.NewProperty(false),
		playing:       fluidui.NewProperty(false),
		entities:      fluidui.NewProperty([]session.Entity(nil)),
		overlays:      fluidui.NewProperty(session.Overlays{}),
		overlayTypes:  fluidui.NewProperty([]api.OverlayType(nil)),
		dir:           fluidui.NewProperty(paths.Nowhere),
		project:       fluidui.NewProperty(contents{}),
		scenes:        fluidui.NewProperty([]paths.InGame(nil)),
		templates:     fluidui.NewProperty([]paths.InGame(nil)),
		scripts:       fluidui.NewProperty([]api.ScriptName(nil)),
		addable:       fluidui.NewProperty([]addable(nil)),
		files:         fluidui.NewProperty([]session.File(nil)),
		hasScene:      fluidui.NewProperty(false),
		sceneFile:     fluidui.NewProperty(paths.NoFile),
		unsaved:       fluidui.NewProperty(false),
		unsavedScenes: fluidui.NewProperty([]paths.InGame(nil)),
		code:          newCodeOpener(),
		colorWay:      newChosenColorWay(),
		log:           newShownLog(),
		toFront:       func() {},
		showMenu:      func() {},
		chosenUpdates: fluidui.NewProperty(false),
		settingsOf:    func(dir paths.OnDisk) settings.Settings { return settings.Of(paths.Nowhere, dir) },
	}
	s.hasProject = fluidui.Computed(s.noProject, func(none bool) bool { return !none })
	s.canPlay = fluidui.Computed(s.playing, func(playing bool) bool { return !playing })
	s.projectName = fluidui.Computed(s.dir, func(dir paths.OnDisk) string { return string(dir.Base()) })
	var none controls = noProject{}
	s.current.Store(&none)
	return s
}

// session is where the window sends what the user does.
func (s *shared) session() controls { return *s.current.Load() }

// connect makes a project the one that the editor works on.
func (s *shared) connect(c controls) {
	s.current.Store(&c)
	s.followFocus()
	s.noProject.Set(false)
}

// followFocus lets the scene and the previews stand still if the user looks at another program,
// or go on.
func (s *shared) followFocus() {
	s.session().StandStill(s.unfocused.Load() && !updateUnfocused.Get(s.ownSettings()))
}

// ownSettings are what the user has chosen for every game, without what a game says.
func (s *shared) ownSettings() settings.Settings { return s.settingsOf(paths.Nowhere) }

// writtenAt says when a file of the project was last written, as the session has seen it: see
// session.View.Changed. It is for any goroutine.
func (s *shared) writtenAt(file paths.InGame) time.Time {
	if times := s.written.Load(); times != nil {
		return (*times)[file]
	}
	return time.Time{}
}

// show takes over what a new view of the session says about the project.
func (s *shared) show(v session.View) {
	s.status.Set(statusOf(v))
	s.since.Set(v.Since)
	s.failed.Set(strings.ReplaceAll(v.Failed, "\t", "    ")) // the compiler indents with tabs, which FluidUI paints as an unknown sign
	s.running.Set(v.Phase == session.Running)
	s.stopped.Set(v.Phase == session.Stopped)
	s.playing.Set(v.Playing)
	s.hasScene.Set(v.SceneFile.IsSet()) // before what depends on it
	s.entities.Set(v.Entities)
	s.overlayTypes.Set(v.Types.Overlays)
	s.overlays.Set(v.Overlays)
	s.sceneFile.Set(v.SceneFile)
	s.project.Set(contentsOf(v))
	s.scenes.Set(v.Scenes)
	s.templates.Set(v.Templates)
	s.unsaved.Set(v.Unsaved)
	s.unsavedScenes.Set(v.UnsavedScenes)
	s.scripts.Set(v.Scripts)
	s.addable.Set(addablesOf(v))
	s.dir.Set(v.Dir)
	s.files.Set(v.Files)
	s.written.Store(&v.Changed)
	s.thumbnails.follow(v.Dir, v.Changed, sheetsIn(v.Tables))
}

func statusOf(v session.View) string {
	switch {
	case v.Rebuilding && v.Playing:
		return "Playing, building the new version…"
	case v.Rebuilding:
		return "Paused, building the new version…"
	case v.Phase == session.Building:
		return "Building the game…"
	case v.Phase == session.Starting:
		return "Starting the game…"
	case v.Phase == session.Stopped:
		return "The game has stopped"
	}
	status := "Paused"
	if v.Playing {
		status = "Playing"
	}
	if v.Elsewhere.IsSet() {
		status += " in " + session.SceneTitle(v.Elsewhere) + ". Stop goes back to " + session.SceneTitle(v.SceneFile)
	}
	return status
}
