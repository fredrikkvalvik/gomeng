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

func (g *Game) entity(r *run, name string) *scene.Entity {
	g.t.Helper()
	var found []*scene.Entity
	for _, e := range r.scene.Entities() {
		if e.Name == name {
			found = append(found, e)
		}
	}
	if len(found) != 1 {
		g.t.Fatalf("the game has %d entities named %q", len(found), name)
	}
	return found[0]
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

// Transform returns where an entity is, relative to its parent.
func (g *Game) Transform(entity string) (at scene.Transform) {
	g.t.Helper()
	g.now(func(r *run) { at = g.entity(r, entity).Transform })
	return at
}

// Parent returns the name of what an entity moves with, or nothing.
func (g *Game) Parent(entity string) (name string) {
	g.t.Helper()
	g.now(func(r *run) {
		if parent := g.entity(r, entity).Parent(); parent != nil {
			name = parent.Name
		}
	})
	return name
}

// Components returns the types of an entity's components. A script has its own name.
func (g *Game) Components(entity string) (types []string) {
	g.t.Helper()
	g.now(func(r *run) {
		for _, c := range g.entity(r, entity).Components {
			if s, ok := c.Data.(*scene.Script); ok {
				types = append(types, s.Name)
			} else {
				types = append(types, c.Type)
			}
		}
	})
	return types
}

// Field returns a field of an entity's components, by the name in the code. Only one of them
// can have it. A list in a script is an api.Value.
func (g *Game) Field(entity, field string) (v any) {
	g.t.Helper()
	g.now(func(r *run) {
		e, found := g.entity(r, entity), 0
		for _, c := range e.Components {
			var fields []api.Field
			var err error
			if c.Type == "Script" {
				fields, err = r.fields(c)
			} else {
				fields, err = c.Fields()
			}
			if err != nil {
				g.t.Fatalf("the fields of %s: %v", entity, err)
			}
			if slices.ContainsFunc(fields, func(f api.Field) bool { return f.Name == field }) {
				v = plain(valueIn(fields, field))
				if of := reflect.ValueOf(c.Data).Elem(); c.Type != "Script" && of.FieldByName(field).Kind() == reflect.Slice {
					v = of.FieldByName(field).Interface()
				}
				found++
			}
		}
		if found != 1 {
			g.t.Fatalf("%d components of %s have a field %s", found, entity, field)
		}
	})
	return v
}

// Entry returns a field of an entry of data, or nil if it is not set.
func (g *Game) Entry(table, key, field string) (v any) {
	g.t.Helper()
	g.now(func(r *run) {
		for _, t := range r.data {
			for _, e := range t.Entries {
				if t.Name == table && e.Key == key {
					v = plain(valueIn(e.Fields, field))
					return
				}
			}
		}
		g.t.Fatalf("the game has no entry %s in %s", key, table)
	})
	return v
}

// Entries returns the keys of a table.
func (g *Game) Entries(table string) (keys []string) {
	g.t.Helper()
	g.now(func(r *run) {
		for _, t := range r.data {
			if t.Name == table {
				for _, e := range t.Entries {
					keys = append(keys, e.Key)
				}
			}
		}
	})
	return keys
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
