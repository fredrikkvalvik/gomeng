package engine

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/lacks"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// scenery is what the previews of scripts show in the scenes, for the editor, while the game does
// not play. They run in a second game with a copy of the scripts, like the previews of data. That
// has only a stand-in for each entity that they are on, and what they make. The real game draws
// its entities among its own.
type scenery struct {
	scriptCopy
	stale bool // something has changed, so the stand-ins may be others
	data  bool // it was the data

	standIns []scene.EntityData // with the entities above them
	game     *game              // nil if nothing is shown
	problem  error
}

// settling is how many updates the scripts of what is made get, to look like themselves. Hardly
// any time passes in them.
const settling = 2

// update shows the previews as they are now. Call it in every update.
func (s *scenery) update(real *game) {
	if !real.editor.Connected() {
		return
	}
	if real.editor.Playing() {
		s.hide(real)
		s.stale = true
		return
	}
	if real.scripts.Types() != s.types {
		s.stale = true
	}
	if !s.stale && s.copying == nil {
		return
	}
	wanted := s.standIns
	if s.stale {
		wanted = real.standIns()
	}
	if len(wanted) == 0 {
		s.hide(real)
		s.stale = false
		return
	}
	copied := s.follow(real)
	if s.scripts == nil || !s.stale && !copied {
		return // what is there stays until the new scripts have come
	}
	was := s.problem
	if !s.scripts.Within(previewLimit, func() { s.show(real, wanted, copied) }) {
		s.problem = fmt.Errorf("it was stopped, because it was not done after %v", previewLimit)
	}
	s.stale, s.data = false, false
	if s.problem != nil {
		s.end() // one that is only partly right misleads
		if was == nil || s.problem.Error() != was.Error() {
			real.logger().Error("preview of a script failed", "error", s.problem)
		}
	}
	real.arranged = false
	real.editor.Redraw()
}

// hide removes all that is shown.
func (s *scenery) hide(real *game) {
	if s.game != nil {
		s.end()
		real.arranged = false
		real.editor.Redraw()
	}
	s.standIns, s.problem = nil, nil
}

// end removes the scripts of the game, which is not used again.
func (s *scenery) end() {
	if s.game == nil {
		return
	}
	s.game.end(s.game.global)
	s.game.end(s.game.current)
	s.game = nil
}

// show makes what is wanted, or changes what is there.
func (s *scenery) show(real *game, wanted []scene.EntityData, copied bool) {
	if copied {
		s.game = nil // its scripts are gone
	}
	was := s.standIns
	s.standIns = wanted
	if s.data || s.game == nil {
		if err := s.scripts.SetData(real.scripts.Data()); err != nil {
			s.problem = err
			return
		}
	}
	if s.game == nil || !s.change(was) {
		s.end()
		s.problem, s.log.first = nil, ""
		if s.problem = s.start(real); s.problem != nil {
			return
		}
	}
	s.game.begin()
	for range settling {
		s.game.step(moment)
	}
	if problem := cmp.Or(s.game.ScriptProblem(), s.log.first); problem != "" {
		s.problem = errors.New(problem)
	}
}

// start makes a new game with the stand-ins.
func (s *scenery) start(real *game) (err error) {
	g := newGameWith(real.settings, s.scripts, noDisk())
	g.editor, g.log, g.alone, g.adjust = editorlink.None, slog.New(s.log), true, real.adjust
	g.images, g.models, g.files, g.fonts, g.plain = real.images, real.models, real.files, real.fonts, real.plain
	g.makers = map[api.EntityID]api.EntityID{}
	s.game = g
	if g.systems, err = newSystems(s.scripts.Systems()); err != nil {
		return err
	}
	if g.global, err = g.newWorld(scene.State{Document: lookOf(real.global)}); err != nil {
		return err
	}
	if g.current, err = g.newWorld(scene.State{Document: scene.Document{Format: scene.Format}}); err != nil {
		return err
	}
	g.current.standIns = map[api.EntityID]bool{}
	for _, e := range s.standIns {
		g.current.standIns[e.ID] = true
	}
	if err := g.add(g.current, s.standIns); err != nil {
		return err
	}
	s.log.first = "" // the real game has said what those entities lack
	return nil
}

// change gives the scripts other fields, if nothing else is new. Otherwise it returns false.
func (s *scenery) change(was []scene.EntityData) bool {
	if s.problem != nil || len(was) != len(s.standIns) {
		return false
	}
	type change struct {
		script int
		field  api.Field
	}
	var changes []change
	for i, e := range s.standIns {
		old := was[i]
		if old.ID != e.ID || old.Parent != e.Parent || old.Transform != e.Transform || len(old.Components) != len(e.Components) {
			return false
		}
		for j, c := range e.Components {
			if reflect.DeepEqual(old.Components[j], c) {
				continue
			}
			nameBefore, before, isScript := scriptIn(old.Components[j])
			name, now, stillIs := scriptIn(c)
			if !isScript || !stillIs || nameBefore != name {
				return false
			}
			for _, field := range before {
				if !slices.ContainsFunc(now, func(f api.Field) bool { return f.Name == field.Name }) {
					return false // it has its default again
				}
			}
			id := s.game.current.scripts[s.game.current.scene.Entity(e.ID).Components[j]]
			for _, field := range now {
				if !slices.ContainsFunc(before, func(f api.Field) bool { return reflect.DeepEqual(f, field) }) {
					changes = append(changes, change{id, field})
				}
			}
		}
	}
	for _, c := range changes {
		if err := s.scripts.SetField(c.script, c.field.Name, c.field.Value); err != nil {
			return false
		}
	}
	return true
}

// scriptIn returns the name and the fields of the script that a component is, or false.
func scriptIn(c scene.ComponentData) (name api.ScriptName, fields []api.Field, ok bool) {
	for _, f := range c.Fields {
		if f.Name == api.NameField {
			name = api.NewScriptName(f.Value.String)
		}
		if f.Name == api.FieldsField {
			fields = f.Value.Fields
		}
	}
	return name, fields, c.Type == api.ScriptComponent
}

// standIns returns what the previews of scripts need of the scenes: the entities that they are on,
// and those above them. A script that runs already has no preview, and neither has one with
// a field that lacks something.
func (g *game) standIns() (all []scene.EntityData) {
	types := g.scripts.Types()
	shown := func(c *scene.Component) bool {
		script, ok := c.Data.(*scene.Script)
		return ok && slices.ContainsFunc(types.Scripts, func(t api.ScriptType) bool { return t.Name == script.Name && t.Preview })
	}
	for _, w := range g.worlds() {
		if !slices.ContainsFunc(w.scene.Entities(), func(e *scene.Entity) bool { return slices.ContainsFunc(e.Components, shown) }) {
			continue
		}
		lacking := map[*scene.Component]bool{}
		for _, lack := range lacks.In(w.scene, *types, g.scripts.Has) {
			lacking[lack.On] = true
		}
		ready := func(c *scene.Component) bool {
			return shown(c) && !lacking[c] && !g.scripts.Started(w.scripts[c])
		}
		needed := map[*scene.Entity]bool{}
		for _, e := range w.scene.Entities() {
			if slices.ContainsFunc(e.Components, ready) {
				for up := e; up != nil; up = up.Parent() {
					needed[up] = true
				}
			}
		}
		for _, e := range w.scene.Entities() {
			if needed[e] {
				all = append(all, standIn(e, ready))
			}
		}
	}
	return all
}

// standIn returns a copy of an entity with only some of its scripts.
func standIn(e *scene.Entity, runs func(*scene.Component) bool) scene.EntityData {
	data := scene.EntityData{ID: e.ID(), Name: e.Name, Transform: e.Transform}
	if e.Parent() != nil {
		data.Parent = e.Parent().ID()
	}
	for _, c := range e.Components {
		if _, isScript := c.Data.(*scene.Script); isScript && !runs(c) {
			continue
		}
		if fields, err := c.Fields(); err == nil { // or it cannot be saved either, which says what is wrong
			data.Components = append(data.Components, scene.ComponentData{Type: c.Type, Fields: fields})
		}
	}
	return data
}

// shown returns the entities of the scenery, without the stand-ins.
func (s *scenery) shown() (all []*scene.Entity) {
	if s.game == nil {
		return nil
	}
	for _, e := range s.game.current.scene.Entities() {
		if !s.game.current.standIns[e.ID()] {
			all = append(all, e)
		}
	}
	return all
}

// maker returns the entity whose script has made an entity for its preview. It is empty for
// one that is not in the scenery.
func (s *scenery) maker(e *scene.Entity) api.EntityID {
	if s.game == nil || s.game.current.scene.Entity(e.ID()) != e {
		return api.NoEntity
	}
	return s.game.makerOf(e)
}

// makerOf returns the stand-in that an entity comes from, which can be the entity itself.
func (g *game) makerOf(e *scene.Entity) api.EntityID {
	for ; e != nil; e = e.Parent() {
		if g.current.standIns[e.ID()] {
			return e.ID()
		}
		if maker, ok := g.makers[e.ID()]; ok {
			return maker
		}
	}
	return api.NoEntity
}
