package editortest

import (
	"errors"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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
	if c.Type == "Script" {
		fields, _ := r.fields(c) // a script that is not there has none
		return plain(valueIn(fields, field)), hasField(fields, field)
	}
	fields, _ := c.Fields()
	if of := reflect.ValueOf(c.Data).Elem().FieldByName(field); of.IsValid() && of.Kind() == reflect.Slice {
		return of.Interface(), true
	}
	return plain(valueIn(fields, field)), hasField(fields, field)
}

func hasField(fields []api.Field, name string) bool {
	return slices.ContainsFunc(fields, func(f api.Field) bool { return f.Name == name })
}

// Playing says if the game plays, or is paused.
func (g *Game) Playing() (playing bool) {
	g.t.Helper()
	g.now(func(r *run) { playing = r.playing })
	return playing
}

// Runs returns how many times a game has started.
func (g *Game) Runs() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.runs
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
	case api.KindString:
		return v.String
	}
	return v
}

// inPicture returns where a place in the scene is in the picture that the editor shows.
func (g *Game) inPicture(at api.Vec2) (api.Vec2, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.run == nil || g.run.show.Space.X <= 0 {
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
