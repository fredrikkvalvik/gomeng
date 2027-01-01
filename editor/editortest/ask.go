package editortest

import (
	"errors"
	"image"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is what a test asks of the game, and does to it.

// now runs f on the game that runs, or ends the test if there is none.
func (g *Game) now(f func(*run)) {
	g.t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.run == nil || g.run.scene == nil {
		g.t.Fatal("no game runs")
	}
	f(g.run)
}

// Entities returns the names of all entities, in the order of the scene.
func (g *Game) Entities() (names []string) {
	g.t.Helper()
	g.now(func(r *run) {
		for _, e := range r.scene.Entities() {
			names = append(names, e.Name)
		}
	})
	return names
}

// valueOf returns a field of a component, if it has that.
func (r *run) valueOf(c *scene.Component, field string) (any, bool) {
	if c.Type == api.ScriptComponent {
		fields, _ := r.fields(c) // a script that is not there has none
		return plain(valueIn(fields, field)), hasField(fields, field)
	}
	fields, _ := c.Fields()
	if of := reflect.ValueOf(c.Data).Elem().FieldByNameFunc(func(name string) bool { return isField(api.NewFieldName(name), field) }); of.IsValid() && of.Kind() == reflect.Slice {
		return of.Interface(), true
	}
	return plain(valueIn(fields, field)), hasField(fields, field)
}

func hasField(fields []api.Field, shown string) bool {
	return slices.ContainsFunc(fields, func(f api.Field) bool { return isField(f.Name, shown) })
}

// isField says if the user reads the name of a field as this: "Size over Life" is SizeOverLife.
func isField(name api.FieldName, shown string) bool {
	return strings.EqualFold(string(name), strings.ReplaceAll(shown, " ", ""))
}

// Playing says if the game plays, or is paused.
func (g *Game) Playing() (playing bool) {
	g.t.Helper()
	g.now(func(r *run) { playing = r.playing })
	return playing
}

// Pictures returns how many pictures of the scene the game that runs has sent.
func (g *Game) Pictures() (count int) {
	g.t.Helper()
	g.now(func(r *run) { count = r.pictures })
	return count
}

// StandsStill says if the editor has asked for a scene and previews that do not move.
func (g *Game) StandsStill() (still bool) {
	g.t.Helper()
	g.now(func(r *run) { still = r.standsStill })
	return still
}

// Runs returns how many times a game has started.
func (g *Game) Runs() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.runs
}

// IsWatched says if the editor shows the scene.
func (g *Game) IsWatched() (is bool) {
	g.t.Helper()
	g.now(func(r *run) { is = r.show.Space.X > 0 })
	return is
}

// Overlays returns which overlays show over the game, and if it hides its pictures.
func (g *Game) Overlays() (names []string, hidePictures bool) {
	g.t.Helper()
	g.now(func(r *run) { names, hidePictures = r.overlays.Names, r.overlays.HidePictures })
	return names, hidePictures
}

// PictureSize returns how large the picture is that the editor shows. In a test, a pixel of it
// is a point on the screen.
func (g *Game) PictureSize() (size image.Point) {
	g.t.Helper()
	g.now(func(r *run) { size = r.show.Space })
	return size
}

// Look returns the part of the screen that the editor shows.
func (g *Game) Look() (look scene.Look) {
	g.t.Helper()
	g.now(func(r *run) {
		if look = scene.WholeScreen(screenSize, r.show.Space, false); r.show.Look != nil {
			look = *r.show.Look
		}
	})
	return look
}

// Eye returns where the editor looks at the 3D world from, or nil if it shows the screen.
func (g *Game) Eye() (eye *scene.Eye) {
	g.t.Helper()
	g.now(func(r *run) { eye = r.show.Eye })
	return eye
}

// Log makes the game log lines.
func (g *Game) Log(level slog.Level, lines ...string) {
	g.t.Helper()
	g.now(func(r *run) {
		for _, text := range lines {
			if err := r.conn.Send(protocol.Log{Time: time.Now(), Level: level, Text: text}); err != nil {
				g.t.Fatal("log: ", err)
			}
		}
	})
	time.Sleep(time.Second) // the editor gathers lines for a moment
	g.settle()
}

// Silent keeps the game from hearing the editor for as long as the test runs, as if it had
// something else to do. Then it answers everything, in order.
func (g *Game) Silent(test func()) {
	g.t.Helper()
	g.mu.Lock()
	g.silent = true
	g.mu.Unlock()
	test()
	g.now(func(r *run) {
		waiting := g.waiting
		g.silent, g.waiting = false, nil
		for _, m := range waiting {
			g.send(r, g.answer(r, m))
		}
	})
	g.settle()
}

// AnswerOne answers the oldest thing that a silent game has not answered yet.
func (g *Game) AnswerOne() {
	g.t.Helper()
	g.now(func(r *run) {
		if len(g.waiting) == 0 {
			g.t.Fatal("answer: nobody has asked a silent game anything")
		}
		m := g.waiting[0]
		g.waiting = g.waiting[1:]
		g.send(r, g.answer(r, m))
	})
	g.settle()
}

// Refuse makes the game refuse the next edit.
func (g *Game) Refuse(reason string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refusal = reason
}

// Rebuild changes the game's code, which then has a problem, or none if it is empty.
func (g *Game) Rebuild(problem string) {
	g.t.Helper()
	g.mu.Lock()
	g.problem = problem
	close(g.edited)
	g.edited = make(chan struct{})
	g.mu.Unlock()
	g.settle()
}

// ChangeTypes changes the types of data and scripts, as other code does.
func (g *Game) ChangeTypes(change func(types *api.Types)) {
	g.t.Helper()
	g.now(func(r *run) {
		types, err := r.types()
		if err != nil {
			g.t.Fatal("types: ", err)
		}
		change(&types)
		g.send(r, []protocol.Message{protocol.Types{Types: types}})
	})
	g.settle()
}

// CloseWindow closes the window that the game has while it plays, which pauses it.
func (g *Game) CloseWindow() {
	g.t.Helper()
	g.now(func(r *run) {
		r.playing = false
		g.send(r, append(g.look(r), protocol.Paused{}))
	})
	g.settle()
}

// Crash ends the game that runs.
func (g *Game) Crash(problem string) {
	g.t.Helper()
	g.now(func(r *run) { r.quit <- errors.New(problem) })
	g.settle()
}

// plain returns a value as Go code has it. Lists and structs stay as they are.
func plain(v api.Value) any {
	switch v.Kind {
	case 0:
		return nil
	case api.KindBool:
		return v.Bool
	case api.KindInt:
		return int(v.Int)
	case api.KindFloat:
		return v.Float
	case api.KindString, api.KindEntity:
		return v.String
	default:
	}
	return v
}

// inPicture returns where a place on the game's screen is in the picture that the editor shows.
func (g *Game) inPicture(where func(*run) (api.Vec2, bool)) (at api.Vec2, ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.run == nil || g.run.show.Space.X <= 0 {
		return at, false
	}
	if at, ok = where(g.run); !ok {
		return at, false
	}
	p := g.picture(g.run)
	return api.Vec2{X: (at.X - p.Corner.X) * p.Scale, Y: (at.Y - p.Corner.Y) * p.Scale}, true
}

func (g *Game) heard() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.messagesHeard
}

func (g *Game) messages() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.last)
}
