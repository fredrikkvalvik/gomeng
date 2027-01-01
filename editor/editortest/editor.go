// Package editortest runs the whole editor in a test: the real window, the real session and
// the real protocol. Only what is outside is replaced: the system's window and dialogs, and
// the game, which is a Game.
//
// A test says what the user does and sees:
//
//	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
//		e.Entity("Square", func(square *editortest.Entity) {
//			square.Field("Speed", func(speed *editortest.Field) {
//				speed.Fill("3")
//				assert.Equal(t, 3.0, speed.InGame())
//			})
//		})
//		e.Press("cmd+z")
//	})
//
// Everything is found by the name that the user sees or a screen reader says. Each step waits
// until the editor and the game have nothing left to do, on a clock that takes no real time.
package editortest

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const (
	frameTime = 16 * time.Millisecond
	// clickTime is how long after a click another one is not a double click.
	clickTime = 600 * time.Millisecond
)

// NewGameNote is what there is to say about every new game.
const NewGameNote = "this game has another engine"

// Editor is an editor with a project open. Its scope is the whole window that the test is in,
// which is the main one unless Window goes to another.
type Editor struct {
	*Scope
	Game    *Game
	Outside Outside
	Dir     paths.OnDisk // of the project

	t      testing.TB
	system string
	began  time.Time
	editor *ui.Window
	at     *window     // where the test is
	ui     *fluidui.UI // of that window
	steps  []string    // what the test has done
	path   []string    // the scopes that the test is in
	read   bool        // a screen reader is on

	mu      sync.Mutex
	windows []*window // the main one first
	front   *window   // the one with the focus, or nil if another program has it
	opened  int       // how many have opened besides the main one, for this project
	faults  []string  // see ExpectFault
}

// Outside is what the editor has asked of the computer, and what that answers.
type Outside struct {
	Folder  paths.OnDisk   // what the user chooses in a dialog for a folder, see OtherProject; empty to cancel
	Shown   []paths.OnDisk // folders that the editor has opened in the file manager
	Played  []paths.OnDisk // sounds
	Quit    bool           // the editor has closed
	Cache   paths.OnDisk   // the directory with builds of games
	GoFails string         // why Go can make or build no game and no releases, or nothing

	// How long a game takes to build, and then to start.
	BuildTakes, StartTakes time.Duration
}

// Run opens a copy of a project in an editor and runs a test in it. The test gets a t of its
// own, which it must use. Without a project, it begins at the start page. Tests that use it run
// side by side, so call it once in each.
func Run(t *testing.T, project Project, test func(t *testing.T, e *Editor)) {
	t.Helper()
	RunOn(t, runtime.GOOS, project, test)
}

// RunOn is Run with the keys of another system, by the name that Go has for that.
func RunOn(t *testing.T, system string, project Project, test func(t *testing.T, e *Editor)) {
	t.Helper()
	t.Parallel()
	// Outside the bubble, because removing it takes real time.
	temp := func() paths.OnDisk { return paths.NewOnDisk(t.TempDir()) }
	dir, cache := temp().Join(paths.NewOnDisk("game")), temp()
	folders := settings.Folders{Settings: temp(), State: temp()}
	project.writeTo(t, dir)
	synctest.Test(t, func(t *testing.T) {
		e := &Editor{t: t, system: system, began: time.Now()}
		e.Scope = &Scope{e: e, inside: func() ([]node, string) { return e.inView(), "" }}
		e.Outside.Cache = cache
		e.setProject(dir)
		e.editor = ui.NewWindow(ui.Outside{
			System:  system,
			Folders: folders, Cache: session.Cache{Dir: e.Outside.Cache},
			Games: func(dir paths.OnDisk, _ *session.Log) (session.Launcher, error) {
				if _, err := os.Stat(string(startScene.Folder().OnDisk(dir))); err != nil {
					return nil, fmt.Errorf("%s is not a game", dir)
				}
				if dir != e.Dir {
					e.setProject(dir)
				}
				e.mu.Lock()
				e.opened = 0
				e.mu.Unlock()
				return e.Game, nil
			},
			NewGame: func(_ context.Context, dir paths.OnDisk, _ string) (string, error) {
				if err := e.runGo(); err != nil {
					return "", err
				}
				Project{startScene: "format = 1\n"}.writeTo(t, dir)
				return NewGameNote, nil
			},
			Quit:       func() { e.Outside.Quit = true },
			PickFolder: func() (paths.OnDisk, error) { return e.Outside.Folder, nil },
			PickPlace:  func() (paths.OnDisk, error) { return e.Outside.Folder, nil },
			ShowFolder: func(dir paths.OnDisk) error { e.Outside.Shown = append(e.Outside.Shown, dir); return nil },
			PlaySound:  func(file paths.OnDisk) error { e.Outside.Played = append(e.Outside.Played, file); return nil },
			OpenWindow: e.openWindow,
			Fault:      e.fault,
		})
		t.Cleanup(e.editor.Close)
		t.Cleanup(e.explain) // before the window closes
		t.Cleanup(e.missFaults)
		e.editor.Show()
		if project != nil {
			e.editor.Open(dir)
		}
		e.settle()
		test(t, e)
	})
}

// setProject is for when another project is about to open.
func (e *Editor) setProject(dir paths.OnDisk) {
	e.Dir, e.Game = dir, newGame(e.t, dir)
	e.Game.settle, e.Game.runGo, e.Game.preview = e.settle, e.runGo, func() int { return e.at.preview }
	e.Game.takes = func() (build, start time.Duration) { return e.Outside.BuildTakes, e.Outside.StartTakes }
}

// ExpectFault is for a test that makes something go wrong in the editor itself, such as a listener
// that returns an error. Without it, that fails the test. The next fault that has the text is
// expected, and must come before the test ends.
func (e *Editor) ExpectFault(text string) {
	e.note("expect the fault %q", text)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.faults = append(e.faults, text)
}

// fault hears what is wrong in the editor itself, on any goroutine.
func (e *Editor) fault(text string) {
	e.mu.Lock()
	at := slices.IndexFunc(e.faults, func(expected string) bool { return strings.Contains(text, expected) })
	if at >= 0 {
		e.faults = slices.Delete(e.faults, at, at+1)
	}
	e.mu.Unlock()
	if at < 0 {
		e.t.Errorf("something is wrong in the editor itself: %s", text)
	}
}

// missFaults fails the test if a fault that it expected did not come.
func (e *Editor) missFaults() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, text := range e.faults {
		e.t.Errorf("the fault %q did not come", text)
	}
}

// runGo stands in for the Go tools.
func (e *Editor) runGo() error {
	if e.Outside.GoFails != "" {
		return errors.New(e.Outside.GoFails)
	}
	return nil
}

// OtherProject puts another project next to the open one, and returns its folder. Dir and Game
// are about it once it is open.
func (e *Editor) OtherProject(project Project) (dir paths.OnDisk) {
	e.t.Helper()
	dir = e.Dir.Folder().Join(paths.NewOnDisk("other"))
	project.writeTo(e.t, dir)
	return dir
}

// measure guesses how large a text is, because only a real window has fonts.
func measure(w *fluidui.Widget) (width, height float64) {
	const usual, letter, line, around = 13, 0.55, 1.4, 16
	size := w.Size
	if size == 0 {
		size = usual
	}
	width = float64(len([]rune(w.Text))) * size * letter
	if w.Kind != fluidui.TextKind {
		width += around
	}
	return math.Ceil(width), math.Ceil(size * line)
}

// settle goes on until neither the editor nor the game does anything.
func (e *Editor) settle() {
	e.t.Helper()
	const quietFrames, most = 3, 500
	for quiet, frames := 0, 0; quiet < quietFrames; frames++ {
		require.Less(e.t, frames, most, "the editor never comes to rest")
		if e.pass() {
			quiet = 0
		} else {
			quiet++
		}
	}
}

// frame is a frame after the user did something in the window.
func (e *Editor) frame() {
	e.t.Helper()
	e.at.due = max(e.at.due, 1)
	e.pass()
}

// pass lets a sixtieth of a second pass, in which the windows that have a reason draw a
// frame. It returns true if something happened.
func (e *Editor) pass() bool {
	e.t.Helper()
	synctest.Wait()
	before, busy := e.Game.heard(), false
	for _, w := range e.open() {
		busy = w.frame() || busy
	}
	time.Sleep(frameTime)
	synctest.Wait()
	return busy || e.Game.heard() != before
}

// Aloud runs a test while a screen reader is on, which asks what is in the window at any time.
func (e *Editor) Aloud(test func()) {
	e.read = true
	defer func() { e.read = false }()
	test()
}

// Wait lets time pass. Little needs it, such as a file that changes on disk, which takes the
// editor up to a second to notice.
func (e *Editor) Wait(d time.Duration) {
	e.t.Helper()
	e.note("wait %v", d)
	for end := time.Now().Add(d); time.Now().Before(end); {
		time.Sleep(5 * frameTime)
		e.pass()
	}
	e.settle()
}

// Write changes a file of the project, as another program would, and gives the editor the time
// to notice.
func (e *Editor) Write(file paths.InGame, content string) {
	e.t.Helper()
	e.step("write %s", file)
	write(e.t, e.Dir, file, content)
	e.Wait(1500 * time.Millisecond)
}

// Remove deletes a file of the project, as another program would, and gives the editor the time
// to notice.
func (e *Editor) Remove(file paths.InGame) {
	e.t.Helper()
	e.step("remove %s", file)
	require.NoError(e.t, os.Remove(string(file.OnDisk(e.Dir))))
	e.Wait(1500 * time.Millisecond)
}

// Read returns the contents of a file of the project.
func (e *Editor) Read(file paths.InGame) string {
	e.t.Helper()
	content, err := os.ReadFile(string(file.OnDisk(e.Dir)))
	require.NoError(e.t, err)
	return string(content)
}

// explain says what the test did and what was on the screen, if it has failed.
func (e *Editor) explain() {
	if !e.t.Failed() {
		return
	}
	var screen strings.Builder
	for _, w := range e.open() {
		e.at, e.ui = w, w.ui
		fmt.Fprintf(&screen, "%s\n%s\n", w.title, e.outline())
	}
	e.t.Logf("What the test did:\n  %s\n\nWhat was on the screen:\n%s\nThe last messages:\n  %s",
		strings.Join(e.steps, "\n  "), screen.String(), strings.Join(e.Game.messages(), "\n  "))
}
