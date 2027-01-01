// Package gametest plays a game from a Go test, without a window. The test is in
// the game's own directory, next to its main.go:
//
//	func TestJump(t *testing.T) {
//		g := gametest.Start(t, scripts.Host())
//		g.Press("jump")
//		g.Wait(0.2)
//		assert.Less(t, g.Find("Hero").Position().Y, 100.0)
//	}
//
// With the build tag dev the scripts are interpreted, and without it compiled.
package gametest

import (
	"bytes"
	"image"
	"image/png"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// Game is a game that is being tested. Time only passes when a method says so.
type Game struct {
	t     testing.TB
	stage *engine.Stage
	input engine.Input
	logs  bytes.Buffer
	saves string // a directory
}

// loaded is the game of the last test. Loading scripts takes a while in a dev
// build, so the tests of a game share them.
var loaded struct {
	stage *engine.Stage
	dir   string
}

// Start starts the game with these scripts from its beginning. It saves in a new directory,
// so tests neither see nor change the player's own games. Tests that use it cannot run in
// parallel.
func Start(t testing.TB, host *script.Host) *Game {
	t.Helper()
	return StartAt(t, host, "")
}

// StartAt is like Start, but from another scene, by the name of its file without
// .toml.
func StartAt(t testing.TB, host *script.Host, scene string) *Game {
	t.Helper()
	return startWith(t, host, scene, nil)
}

// StartWith is like Start, but with other settings than those in game.toml: change makes
// them different.
func StartWith(t testing.TB, host *script.Host, change func(settings *api.GameSettings)) *Game {
	t.Helper()
	return startWith(t, host, "", change)
}

func startWith(t testing.TB, host *script.Host, scene string, change func(*api.GameSettings)) *Game {
	t.Helper()
	dir, err := os.Getwd()
	check(t, err)
	if loaded.stage == nil || loaded.dir != dir {
		stage, err := engine.NewStage(host)
		check(t, err)
		loaded.stage, loaded.dir = stage, dir
	}
	loaded.stage.Adjust = change
	g := &Game{t: t, stage: loaded.stage, saves: t.TempDir()}
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&g.logs, nil)))
	g.start(scene)
	return g
}

// Restart starts the game from its beginning once more, as if the player had
// closed it and come back later. What the game keeps on disk is still there.
func (g *Game) Restart() {
	g.t.Helper()
	g.start("")
}

// Reload lets the game go on after its scripts were loaded anew, as when they
// change in a dev build. What a script keeps must be in its fields or SaveState.
func (g *Game) Reload() {
	g.t.Helper()
	check(g.t, g.stage.Reload())
}

func (g *Game) start(scene string) {
	g.t.Helper()
	g.input = engine.Input{Pointer: script.Vec2{X: -1, Y: -1}}
	check(g.t, g.stage.Restart(api.RefTo[api.SceneRef](scene), paths.NewOnDisk(g.saves)))
}

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Logs returns what the game has logged so far. It is empty if nothing went
// wrong, unless a script logs something itself.
func (g *Game) Logs() string { return g.logs.String() }

// Step lets one update pass, a sixtieth of a second.
func (g *Game) Step() { g.StepBy(1. / 60) }

// StepBy lets one update of some seconds pass, to see what a game does on a slow
// computer.
func (g *Game) StepBy(seconds float64) { g.stage.Step(seconds, g.input) }

// Wait lets some seconds pass.
func (g *Game) Wait(seconds float64) {
	for range engine.Updates(seconds) {
		g.Step()
	}
}

// WaitUntil lets time pass until something is true. After too many seconds, the
// test fails.
func (g *Game) WaitUntil(what string, seconds float64, done func() bool) {
	g.t.Helper()
	for range engine.Updates(seconds) {
		if done() {
			return
		}
		g.Step()
	}
	if !done() {
		g.t.Fatalf("after %v seconds, this has not happened: %s\n%s", seconds, what, g.Logs())
	}
}

// Hold keeps exactly these inputs down from now on, and lets go of others. An input is an
// action of the game, such as "jump", or a key. Buttons of the mouse are keys too.
func (g *Game) Hold(inputs ...script.Key) {
	g.t.Helper()
	var keys []script.Key
	for _, input := range inputs {
		keys = append(keys, g.keyFor(input))
	}
	g.input.Keys = keys
}

// Press presses an action or a key for one update and lets go of it in the next.
func (g *Game) Press(input script.Key) {
	g.t.Helper()
	held := g.input.Keys
	g.input.Keys = append(slices.Clone(held), g.keyFor(input))
	g.Step()
	g.input.Keys = held
	g.Step()
}

// keyFor returns the key for an action, or the key itself. The game cannot tell that from
// a player who presses it.
func (g *Game) keyFor(input script.Key) script.Key {
	g.t.Helper()
	key, ok := g.stage.KeyFor(input)
	if !ok {
		g.t.Fatalf("%q is neither a key nor an action with a key", input)
	}
	return key
}

// MoveTo moves the mouse to a place on the game's screen, in pixels.
func (g *Game) MoveTo(at script.Vec2) {
	g.input.Pointer = at
	g.Step()
}

// ClickAt clicks a place on the game's screen.
func (g *Game) ClickAt(at script.Vec2) {
	g.MoveTo(at)
	g.HoldMouse(true)
	g.HoldMouse(false)
}

// HoldMouse presses the mouse button where the mouse is, or lets go of it.
func (g *Game) HoldMouse(down bool) {
	g.input.Down = down
	g.Step()
}

// Scroll turns the wheel of the mouse, down if the number is above 0.
func (g *Game) Scroll(by float64) {
	g.input.Scroll = script.Vec2{Y: by}
	g.Step()
	g.input.Scroll = script.Vec2{}
}

// Click clicks the entity with a name, where it is on the screen. What covers it
// gets the click instead.
func (g *Game) Click(name string) {
	g.t.Helper()
	g.ClickAt(g.OnScreen(g.Find(name)))
}

// Drag presses the mouse button at one place, moves to another in a few steps,
// and lets go.
func (g *Game) Drag(from, to script.Vec2) {
	g.MoveTo(from)
	g.HoldMouse(true)
	const steps = 4
	for i := 1; i <= steps; i++ {
		part := float64(i) / steps
		g.MoveTo(script.Vec2{X: from.X + (to.X-from.X)*part, Y: from.Y + (to.Y-from.Y)*part})
	}
	g.HoldMouse(false)
}

// SaveDir returns the directory that the game saves in, during this test.
func (g *Game) SaveDir() string { return g.saves }

// Spawn adds the entities of a template to the current scene, to try something out,
// and returns the first of them.
func (g *Game) Spawn(template string, at script.Vec2) script.Entity {
	g.t.Helper()
	e, err := g.stage.Spawn(api.RefTo[api.TemplateRef](template), at)
	check(g.t, err)
	return e
}

// Spawn3D is Spawn for a template that has a Transform3D.
func (g *Game) Spawn3D(template string, place script.Vec3) script.Entity {
	g.t.Helper()
	e, err := g.stage.Spawn3D(api.RefTo[api.TemplateRef](template), place)
	check(g.t, err)
	return e
}

// Scene returns the name of the current scene.
func (g *Game) Scene() string { return g.stage.Scene().String() }

// Over says whether a script has ended the game. Nothing happens in it after that.
func (g *Game) Over() bool { return g.stage.Over() }

// Entities returns everything that is there, also what is hidden.
func (g *Game) Entities() []script.Entity { return g.stage.Entities() }

// Find returns the first entity with a name. If there is none, the test fails.
func (g *Game) Find(name string) script.Entity {
	g.t.Helper()
	all := g.All(name)
	if len(all) == 0 {
		g.t.Fatalf("there is no entity %q in %s\n%s", name, g.Scene(), g.Logs())
	}
	return all[0]
}

// All returns all entities with a name.
func (g *Game) All(name string) []script.Entity {
	return slices.DeleteFunc(g.Entities(), func(e script.Entity) bool { return g.Name(e) != name })
}

// Child returns the first entity with a name that moves with another. If there is none, the
// test fails.
func (g *Game) Child(of script.Entity, name string) script.Entity {
	g.t.Helper()
	child, ok := g.stage.Child(of.Ref().ID(), name)
	if !ok {
		g.t.Fatalf("there is no %q in %s\n%s", name, g.Name(of), g.Logs())
	}
	return child
}

// Name returns the name of an entity, as the editor shows it, or nothing if it is gone.
func (g *Game) Name(e script.Entity) string { return g.stage.Name(e.Ref().ID()) }

// Game lets a test use script.Find and script.All, with the types of the game's scripts:
//
//	for enemy := range script.All[scripts.Enemy](g) {
func (g *Game) Game() script.Game { return g.stage.Game() }

// Shown says if an entity with this name can be seen: neither it nor what it
// moves with is hidden.
func (g *Game) Shown(name string) bool {
	return slices.ContainsFunc(g.All(name), func(e script.Entity) bool { return g.stage.Shown(e.Ref().ID()) })
}

// OnScreen returns where an entity is on the game's screen, in pixels.
func (g *Game) OnScreen(e script.Entity) script.Vec2 {
	g.t.Helper()
	at, ok := g.stage.OnScreen(e.Ref().ID())
	if !ok {
		g.t.Fatalf("%s is gone, or not where the 3D camera looks", g.Name(e))
	}
	return at
}

// Covers returns two corners of the area that an entity covers on the game's
// screen, in pixels: the top left and the bottom right. They are the same if there
// is nothing to see, such as an empty text.
func (g *Game) Covers(e script.Entity) (first, last script.Vec2) {
	g.t.Helper()
	first, last, ok := g.stage.Covers(e.Ref().ID())
	if !ok {
		g.t.Fatalf("the entity %s is gone", e.Ref())
	}
	return first, last
}

// Selected returns the name of the button that the keys are on in a Menu, or
// nothing.
func (g *Game) Selected() string {
	if e, ok := g.stage.Selected(); ok {
		return g.Name(e)
	}
	return ""
}

// Field puts an exported field of a script on an entity in what target points
// to.
func (g *Game) Field(e script.Entity, field api.FieldName, target any) {
	g.t.Helper()
	check(g.t, g.stage.Field(e.Ref().ID(), field, target))
}

// SetField changes an exported field of a script on an entity.
func (g *Game) SetField(e script.Entity, field api.FieldName, to any) {
	g.t.Helper()
	check(g.t, g.stage.SetField(e.Ref().ID(), field, to))
}

// Speed is that of the game's time, as a script sets it with SetSpeed. It is 0 in
// a pause.
func (g *Game) Speed() float64 { return g.stage.Speed() }

// Sounds returns what can be heard now, also music, as the systems of the game want it. The
// Volume is what it is heard at, with fades and the player's setting. Tests are silent, but
// sounds take as long as they would.
func (g *Game) Sounds() []script.Voice { return g.stage.Sounds() }

// Pictures returns what the systems of the game let the player see now, besides the entities.
func (g *Game) Pictures() []script.Picture { return g.stage.Pictures() }

// Pictures3D is Pictures for the 3D world.
func (g *Game) Pictures3D() []script.Picture3D { return g.stage.Pictures3D() }

// Overlay returns the lines that the overlay with a name draws now, one for each Path, Loop and
// Circle.
func (g *Game) Overlay(name string) []engine.OverlayLine {
	g.t.Helper()
	lines, ok := g.stage.Overlay(name)
	if !ok {
		g.t.Fatalf("there is no overlay %s, or it has failed: %s", name, g.Logs())
	}
	return lines
}

// ShowOverlays lets Picture show the overlays with these names from now on.
func (g *Game) ShowOverlays(names ...string) { g.stage.ShowOverlays(names...) }

// Problem says what is wrong with the scripts now, or nothing.
func (g *Game) Problem() string { return strings.TrimSpace(g.stage.Problem()) }

// Picture returns what the player sees now, enlarged as in a window. The tests need a TestMain that calls
// Main.
func (g *Game) Picture() image.Image {
	g.t.Helper()
	var picture image.Image
	var err error
	if !window.Do(func() { picture, err = g.stage.Picture() }) {
		g.t.Fatal("pictures need this in the tests of the game: func TestMain(m *testing.M) { gametest.Main(m) }")
	}
	check(g.t, err)
	return picture
}

// SavePicture writes what the player sees now to a PNG file, to look at it.
func (g *Game) SavePicture(path string) {
	g.t.Helper()
	picture := g.Picture()
	file, err := os.Create(path)
	check(g.t, err)
	check(g.t, png.Encode(file, picture))
	check(g.t, file.Close())
}
