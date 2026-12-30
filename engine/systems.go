package engine

import (
	"errors"
	"fmt"
	"iter"
	"reflect"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// system is one that runs in a game.
type system struct {
	api.System
	loader  api.Loader
	problem string // why it stands still until the scripts reload, if it does
}

// name is what the system is called in saved games.
func (s *system) name() string { return s.loader.Name() }

// newSystems makes the systems of a game, in the order they run.
func newSystems(loaders []api.Loader) ([]*system, error) {
	all := make([]*system, 0, len(loaders))
	names := map[string]bool{}
	for _, loader := range loaders {
		s := &system{loader: loader}
		if loader.Type() == nil {
			return nil, errors.New("script.NewHost got a system that script.NewLoader has not made")
		}
		if names[s.name()] {
			return nil, fmt.Errorf("the game loads the system %s twice", s.name())
		}
		names[s.name()] = true
		if err := s.make(); err != nil {
			return nil, err
		}
		all = append(all, s)
	}
	return all, nil
}

// make starts the system from its beginning.
func (s *system) make() error {
	return s.try(func() error {
		s.System = s.loader.Make()
		return nil
	})
}

// try runs code of the system, and turns a panic into an error.
func (s *system) try(run func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("system %s: panic: %v", s.name(), r)
		}
	}()
	scripting.Guard(func() { err = run() })
	if err != nil {
		return fmt.Errorf("system %s: %w", s.name(), err)
	}
	return nil
}

// save returns what the system wants to keep, or nil.
func (s *system) save() (state []byte, err error) {
	if st, ok := s.System.(script.Stateful); ok {
		err = s.try(func() error {
			state, err = st.SaveState()
			return err
		})
	}
	return state, err
}

func (s *system) load(state []byte) error {
	if st, ok := s.System.(script.Stateful); ok {
		return s.try(func() error { return st.LoadState(state) })
	}
	return nil
}

func (s *system) update(game api.Game, dt float64) error {
	return s.try(func() error {
		s.AfterScripts(game, dt)
		return nil
	})
}

// resume gives systems that have just been made what they saved. One that cannot use it
// starts from its beginning.
func (g *game) resume(systems []*system, saved map[string][]byte) {
	for _, s := range systems {
		state, ok := saved[s.name()]
		if !ok {
			continue
		}
		if err := s.load(state); err != nil {
			g.logger().Warn("state of a system not used", "error", err)
			if err := s.make(); err != nil {
				g.stopSystem(s, err)
			}
		}
	}
}

// stopSystem reports a system that has failed. It is skipped until the next reload.
func (g *game) stopSystem(s *system, err error) {
	s.problem = err.Error()
	g.logger().Error("system stopped", "error", err)
}

// saveSystems returns what the systems want to keep, by their names.
func (g *game) saveSystems() map[string][]byte {
	saved := map[string][]byte{}
	for _, s := range g.systems {
		state, err := s.save()
		if err != nil {
			g.logger().Warn("state of a system not saved", "error", err)
			continue
		}
		if state != nil {
			saved[s.name()] = state
		}
	}
	return saved
}

// replaceSystems is a scripting.SystemReplacer.
func (g *game) replaceSystems(loaders []api.Loader) (use func(), err error) {
	next, err := newSystems(loaders)
	if err != nil {
		return nil, err
	}
	return func() {
		g.resume(next, g.saveSystems())
		g.systems = next
	}, nil
}

// updateSystems lets dt seconds pass for the systems.
func (g *game) updateSystems(dt float64) {
	if dt == 0 || len(g.systems) == 0 {
		return
	}
	for _, s := range g.systems {
		if s.problem != "" {
			continue
		}
		if err := s.update(systemGame{g}, dt); err != nil {
			g.stopSystem(s, err)
		}
	}
	g.arranged = false // they change components without telling
}

// ScriptProblem says what is wrong with the scripts and the systems now, or nothing.
func (g *game) ScriptProblem() string {
	var problems []string
	if p := g.scripts.Problem(); p != "" {
		problems = append(problems, p)
	}
	for _, s := range g.systems {
		if s.problem != "" {
			problems = append(problems, s.problem)
		}
	}
	return strings.Join(problems, "\n")
}

// systemGame is the game as systems see it.
type systemGame struct{ game *game }

func (e scriptEntity) Game() api.Game { return systemGame{e.game} }

func (s systemGame) Game() api.Game { return s }

func (s systemGame) Entity(ref api.EntityRef) (api.Entity, bool) {
	return s.game.forScripts(s.game.Entity(ref.String()))
}

func (s systemGame) Each(wanted api.Wanted, do func(on api.Entity, component any) (more bool)) {
	for _, w := range s.game.searched() {
		for e, c := range with(w.scene, wanted) {
			var data any
			switch {
			case wanted.Script != "":
			case scene.EngineTypes().Has(c.Type): // a change has to be checked
				copied := reflect.New(reflect.TypeOf(wanted.Component))
				copied.Elem().Set(reflect.ValueOf(c.Data).Elem())
				data = copied.Interface()
			default:
				data = c.Data
			}
			if !do(scriptEntity{e, s.game}, data) {
				return
			}
		}
	}
}

func (s systemGame) One(wanted api.Wanted) (api.Entity, bool) {
	for _, w := range s.game.searched() {
		var found *scene.Entity
		for e := range with(w.scene, wanted) {
			if found != nil && e != found {
				what := wanted.Script
				if what == "" {
					what = reflect.TypeOf(wanted.Component).String()
				}
				s.game.warnOnce("a script looks for the one "+what+", but there are several", found)
				break
			}
			found = e
		}
		if found != nil {
			return s.game.forScripts(found) // it stands in for one in the global scene
		}
	}
	return nil, false
}

func (s systemGame) Add(script string, position api.Vec2) api.EntityRef {
	e := scene.EntityData{ID: s.game.newID(), Name: script, Transform: scene.NewTransform(), Components: []scene.ComponentData{{
		Type: "Script", Fields: []api.Field{{Name: "Name", Value: api.Value{Kind: api.KindString, String: script}}},
	}}}
	e.Transform.Position = position
	s.game.wishes.spawn = append(s.game.wishes.spawn, newborn{"", []scene.EntityData{e}})
	return entityRef(e.ID)
}

// with returns the entities of a scene that have what is wanted, and what they have, in the
// order of the scene.
func with(s *scene.Scene, wanted api.Wanted) iter.Seq2[*scene.Entity, *scene.Component] {
	return func(yield func(*scene.Entity, *scene.Component) bool) {
		var typ reflect.Type
		if wanted.Script == "" {
			typ = reflect.PointerTo(reflect.TypeOf(wanted.Component))
		}
		for _, e := range s.Entities() {
			for _, c := range e.Components {
				if typ == nil {
					if script, ok := c.Data.(*scene.Script); !ok || script.Name != wanted.Script {
						continue
					}
				} else if reflect.TypeOf(c.Data) != typ {
					continue
				}
				if !yield(e, c) {
					return
				}
			}
		}
	}
}

func (s systemGame) Send(to api.EntityRef, message any) {
	if to.IsSet() { // without one it would be for all scripts
		s.game.scripts.Post(to.String(), message)
	}
}

func (s systemGame) System(typ reflect.Type) api.System {
	for _, one := range s.game.systems {
		if one.loader.Type() == typ {
			return one.System
		}
	}
	return nil
}
