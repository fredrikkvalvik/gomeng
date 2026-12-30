package session

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

var errNotStarted = errors.New("the game has not started yet")

// documentEdit is one change to one document: a sceneEdit, a tableEdit or a fileEdit.
type documentEdit interface {
	document() document
	// apply makes it and returns the one that undoes it. If it fails, the document
	// is unchanged.
	apply() (undo documentEdit, err error)
}

// step is what the user did at once: edits that are undone together. They can be
// about several documents.
type step struct {
	do, undo []documentEdit
	about    []Part // see partsIn
	made     int    // goes up with every step; 0 for one that is only just being made
	at       Place  // where the user did it, if that is not what the edits are about
	// restarts means that the running scripts can still have what is gone now, so the
	// game starts over with the scene. It also does after a change to its settings.
	restarts bool
	// outdated means that a template has changed since, so the edits can have values of the
	// old one.
	outdated bool
}

// edits returns what does the step, or undoes it.
func (st *step) edits(undoing bool) []documentEdit {
	if undoing {
		return st.undo
	}
	return st.do
}

// apply does the step, or undoes it. If it fails, nothing has changed.
func (st *step) apply(undoing bool) error {
	defer func() {
		for _, e := range st.edits(undoing) {
			compareWithFile(e.document())
		}
	}()
	var back []documentEdit // in the order to make them
	for _, e := range st.edits(undoing) {
		undo, err := e.apply()
		if err != nil {
			for _, made := range back {
				_, _ = made.apply() // it cannot fail right after what it undoes
			}
			return err
		}
		back = slices.Insert(back, 0, undo)
	}
	if undoing {
		st.do = back
	} else {
		st.undo = back
	}
	return nil
}

// isAbout says if a step changes a document.
func (st *step) isAbout(doc document) bool {
	return slices.ContainsFunc(st.do, func(e documentEdit) bool { return e.document() == doc })
}

// scene returns the scene that a step is about, or nil if it is about data and scenes only
// follow that. It is current if that is one of several.
func (st *step) scene(undoing bool, current *sceneDocument) *sceneDocument {
	first := st.edits(undoing)[0]
	if _, ok := first.(fileEdit); ok || st.place(undoing) != (Place{}) || st.isAbout(current) {
		return nil // a fileEdit goes there itself
	}
	return first.document().(*sceneDocument)
}

// change is a step in the scene that the running game was told to do or undo. It
// may still refuse.
type change struct {
	id      int // of the message
	step    *step
	undoing bool
	edit    scene.Edit
	late    bool // the game that takes over has not seen it
}

// Edit changes the editor's scene, and the running game if there is one. The
// game can still refuse it: then it is undone, and the view says why.
func (s *Session) Edit(edit scene.Edit) error {
	return s.edit(func(*scene.Scene) (scene.Edit, error) { return edit, nil })
}

// Preview makes an edit in the running game only, to show what it would look
// like. Follow it with Edit, or with a Preview of how it was.
func (s *Session) Preview(edit scene.Edit) {
	s.update(func() {
		if s.game == nil || s.moving || s.behind {
			return
		}
		s.live = withEdit(s.live, edit)
		s.send(protocol.Change{Edit: edit}) // without an ID, because there is nothing to take back
	})
}

// New is an entity to add.
type New struct {
	Name string // empty for one that says nothing
	// Parent is the ID of what it moves with. If it is empty in a template, that is the one
	// that all others move with.
	Parent     string
	Components []scene.ComponentData // but no Transform3D, which it gets by itself
	// Template is the name of the file of a template, as the view has it, to place that
	// instead. Then Name and Components do not count.
	Template string
	Place    Spot // nil for that of its parent
}

// Spot is a place for a new entity: OnScreen, InWorld or Under.
type Spot interface{ isSpot() }

// OnScreen is a place on the game's screen, for something in 2D.
type OnScreen struct {
	At   api.Vec2
	View scene.Matrix // from the scene to the screen, for what is not fixed
	Step float64      // where its position stops; 0 for as close as anybody can see
	Unit float64      // of the scene, in pixels: what is fixed counts in those
}

// InWorld is a place in the 3D world.
type InWorld struct{ At api.Vec3 }

// Under is a place relative to the parent, in 2D or 3D like the template that is placed.
type Under struct{ At api.Vec3 }

func (OnScreen) isSpot() {}
func (InWorld) isSpot()  {}
func (Under) isSpot()    {}

// Add makes an entity and returns its ID.
func (s *Session) Add(what New) (id string, err error) {
	err = s.edit(func(current *scene.Scene) (edit scene.Edit, err error) {
		parent := current.Entity(what.Parent)
		if all := current.Entities(); what.Parent == "" && len(all) > 0 && s.isTemplate(s.scene.path) {
			parent = rootOf(all[0])
		}
		if what.Template != "" {
			edit, id, err = s.place(what, parent)
			return edit, err
		}
		name, under := cmp.Or(what.Name, "Entity"), what.Parent
		if parent != nil {
			under = parent.ID()
		}
		add, made := current.NewEntity(name, under)
		made3D, err := put(&add.Entities[0], parent, what.Place)
		if err != nil {
			return nil, err
		}
		add.Entities[0].Components = append(made3D, what.Components...)
		id = made
		return add, nil
	})
	return id, err
}

// put gives a new entity its place, relative to its parent if it has one. It returns the
// components that it needs for that.
func put(e *scene.EntityData, parent *scene.Entity, at Spot) ([]scene.ComponentData, error) {
	in3D := scene.ComponentData{Type: "Transform3D"}
	switch at := at.(type) {
	case OnScreen:
		onScreen(e, at, parent)
	case InWorld:
		v, err := value.Of(inWorld(at, parent))
		if err != nil {
			return nil, fmt.Errorf("store the place of a new entity: %w", err)
		}
		in3D.Fields = []api.Field{{Name: "Position", Value: v}}
		return []scene.ComponentData{in3D}, nil
	}
	if parent != nil && parent.Is3D() {
		// Or else it would be flat, and nothing 3D could move with it.
		return []scene.ComponentData{in3D}, nil
	}
	return nil, nil
}

// onScreen gives a new entity a place on the screen, relative to its parent if it has one.
func onScreen(e *scene.EntityData, at OnScreen, parent *scene.Entity) {
	view, step := at.View, at.Step
	if parent != nil {
		if parent.IsFixed() {
			view, step = scene.NewTransform().Matrix(), step*at.Unit
		}
		view = view.Mul(parent.Inside())
	}
	if back, ok := view.Inverse(); ok { // or else its parent has no size, and no place is better
		on := back.Apply(at.At)
		if step > 0 {
			on = api.Vec2{X: math.Round(on.X/step) * step, Y: math.Round(on.Y/step) * step}
		}
		e.Transform.Position = rounded(on)
	}
}

// round leaves out what nobody can see, so that scene files have short numbers.
func round(f float64) float64 { return math.Round(f*100)/100 + 0 } // plus 0 turns -0 into 0

func rounded(v api.Vec2) api.Vec2 { return api.Vec2{X: round(v.X), Y: round(v.Y)} }

func rounded3D(v api.Vec3) api.Vec3 { return api.Vec3{X: round(v.X), Y: round(v.Y), Z: round(v.Z)} }

func rootOf(e *scene.Entity) *scene.Entity {
	for e.Parent() != nil {
		e = e.Parent()
	}
	return e
}

// Duplicate copies an entity and everything that moves with it. It returns the
// ID of the copy.
func (s *Session) Duplicate(entity string) (id string, err error) {
	err = s.edit(func(current *scene.Scene) (edit scene.Edit, err error) {
		edit, id, err = current.Duplicate(entity)
		return edit, err
	})
	return id, err
}

// Move puts an entity under a parent, right before one that has the same
// parent. Both can be empty, for no parent and for the last place.
func (s *Session) Move(entity, parent, before string) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) { return current.Move(entity, parent, before) })
}

// edit makes a new step of what plan returns.
func (s *Session) edit(plan func(*scene.Scene) (scene.Edit, error)) error {
	return s.editAll(func(current *scene.Scene) ([]scene.Edit, error) {
		edit, err := plan(current)
		return []scene.Edit{edit}, err
	})
}

// editAll is edit for several edits that are undone together.
func (s *Session) editAll(plan func(*scene.Scene) ([]scene.Edit, error)) (err error) {
	s.update(func() {
		if s.scene == nil {
			err = errNotStarted
			return
		}
		var edits []scene.Edit
		if edits, err = plan(s.scene.Scene); err != nil {
			return
		}
		var st step
		for _, edit := range edits {
			st.do = append(st.do, sceneEdit{s.scene, edit})
		}
		err = s.do(&st)
	})
	return err
}

// do makes the edits of a new step. What they are about belongs to the workbench from then
// on. Call it with mu held.
func (w *Workbench) do(st *step) error {
	s := w.s
	st.about = partsIn(st.do)
	if err := w.mayChange(st.about, !w.isMain()); err != nil {
		return err
	}
	isRename := func(e documentEdit) bool {
		made, ok := e.(tableEdit)
		if ok {
			_, ok = made.edit.(data.Rename)
		}
		return ok
	}
	if !w.isMain() && slices.ContainsFunc(st.do, isRename) {
		return errKept
	}
	if err := w.take(st, false); err != nil {
		return err
	}
	if had := len(w.owns); !w.isMain() {
		if w.own(st.about); len(w.owns) > had {
			s.showTables()
		}
	}
	s.lastStep++
	st.made = s.lastStep
	s.past, s.future = append(s.past, st), w.withoutRedo(s.future)
	return nil
}

// Place is where something is: an entry of a table, or an entity in a scene. Without
// any of them, it is the scene that is shown.
type Place struct {
	Table, Key    string
	Scene, Entity string // the name of the scene, and an ID
}

// Undo takes back the last edit about something that the workbench owns, if there is one,
// and returns where that is. If it cannot be taken back now, the view says why.
func (w *Workbench) Undo() (at Place, ok bool) {
	w.s.update(func() { at, ok = w.travel(&w.s.past, &w.s.future, true) })
	return at, ok
}

// Redo makes the last undone edit again, as Undo takes it back.
func (w *Workbench) Redo() (at Place, ok bool) {
	w.s.update(func() { at, ok = w.travel(&w.s.future, &w.s.past, false) })
	return at, ok
}

// travel takes the last step of from that the workbench can take, and moves it to to. Call it
// with mu held.
func (w *Workbench) travel(from, to *[]*step, undoing bool) (at Place, ok bool) {
	s := w.s
	last := w.last(*from, undoing)
	if last < 0 {
		return at, false
	}
	st := (*from)[last]
	if err := w.mayChange(st.about, false); err != nil { // before anything else happens
		w.refused = err.Error()
		return at, false
	}
	if doc := st.scene(undoing, s.scene); doc != nil {
		if _, err := s.opened(doc.path); err != nil {
			w.refused = err.Error()
			return at, false
		}
		s.enter(doc)
		if !slices.Contains(*from, st) {
			return at, true // its template has changed too much
		}
	}
	err := w.take(st, undoing)
	switch {
	case err != nil:
		w.refused = err.Error() // the step stays, for when it is possible
		// An outdated one never is again, unless it waits for another workbench.
		if st.outdated && len(s.workbenches) == 0 {
			for _, e := range st.edits(undoing) {
				s.forgetEdits(e.document())
			}
		}
	case slices.Contains(*from, st): // or else its template has changed too much to go back again
		isIt := func(other *step) bool { return other == st }
		*from, *to = slices.DeleteFunc(*from, isIt), inOrder(*to, st, undoing)
	}
	return st.place(undoing), true
}

// inOrder puts a step in the list of those that are done, or undone. They stay in the order
// in which they were made, with the next one last.
func inOrder(steps []*step, st *step, undone bool) []*step {
	at := slices.IndexFunc(steps, func(other *step) bool { return (other.made > st.made) != undone })
	if at < 0 {
		at = len(steps)
	}
	return slices.Insert(steps, at, st)
}

// place returns where to look for what a step has done, or its undoing.
func (st *step) place(undoing bool) Place {
	if st.at != (Place{}) {
		return st.at
	}
	edits := st.edits(undoing)
	for _, e := range edits {
		if made, ok := e.(tableEdit); ok {
			if _, ok := made.edit.(data.Rename); ok {
				return placeOf(e) // the others only follow it
			}
		}
	}
	return placeOf(edits[0])
}

// placeOf returns where to look for what an edit has done. An entry that is not
// there has another key, or is gone.
func placeOf(e documentEdit) Place {
	made, ok := e.(tableEdit)
	if !ok {
		return Place{}
	}
	at := Place{Table: made.doc.Name}
	switch edit := made.edit.(type) {
	case data.SetField:
		at.Key = edit.Key
	case data.Add:
		at.Key = edit.Entry.Key
	case data.Remove:
		at.Key = edit.Key
	case data.Move:
		at.Key = edit.Key
	case data.Rename:
		at.Key = edit.To
		if !hasEntry(made.doc.Entries, edit.To) {
			at.Key = edit.Key // it was refused
		}
	}
	return at
}

// take does or undoes a step and tells the game. Call it with mu held.
func (w *Workbench) take(st *step, undoing bool) error {
	s := w.s
	for _, e := range st.edits(undoing) {
		if e, ok := e.(tableEdit); ok {
			if reason := s.whyReadOnly(e.doc); reason != "" {
				return errors.New(reason)
			}
		}
	}
	var missing []string
	if st.made > 0 {
		missing = w.missing()
	}
	var lost []string
	going := leaving(st.edits(undoing))
	if going != "" {
		var err error
		if lost, err = s.lost(); err != nil {
			return fmt.Errorf("cannot find out what uses %s: %w", going, err)
		}
	}
	inside := s.insideEdited(st.edits(undoing))
	if err := st.apply(undoing); err != nil {
		return err
	}
	// Only now, because one edit can take away what another one still needed.
	gone := goneBy(st.edits(undoing))
	if s.data.types != nil {
		gone = append(gone, notIn(s.insideEdited(st.edits(undoing)), inside)...)
	}
	err := s.unused(gone)
	if err == nil && going != "" {
		err = s.needed(going, lost)
	}
	if err == nil && st.made > 0 { // a new one has been checked already
		err = newIn(w.missing(), missing)
	}
	for _, e := range st.edits(undoing) {
		if e, ok := e.(fileEdit); ok && err == nil {
			err = e.finish()
		}
	}
	if err != nil {
		_ = st.apply(!undoing) // it cannot fail right after what it undoes
		return err
	}
	w.refused = ""
	s.forgetLacks()
	restarts := st.restarts
	if st.outdated {
		for _, e := range st.edits(undoing) {
			if e, ok := e.(sceneEdit); ok {
				s.refresh(e.doc)
				restarts = true
			}
		}
	}
	defer func() {
		if restarts {
			s.startOver()
		}
	}()
	var together []scene.Edit // the game does all of a step or nothing
	for _, e := range st.edits(undoing) {
		if e, ok := e.(tableEdit); ok && e.doc.Name == api.SettingsTable {
			restarts = true
		}
		switch e := e.(type) {
		case sceneEdit:
			if restarts || e.doc != s.scene {
				continue // the game gets the whole scene, now or when the user goes there
			}
			together = append(together, e.edit)
		case tableEdit:
			s.changeData(e.edit)
		}
	}
	switch len(together) {
	case 0:
	case 1:
		s.changeScene(change{step: st, undoing: undoing, edit: together[0]})
	default:
		s.changeScene(change{step: st, undoing: undoing, edit: scene.Together{Edits: together}})
	}
	return nil
}

// goneBy returns what is not there any more after some edits.
func goneBy(edits []documentEdit) (gone []data.Target) {
	for _, e := range edits {
		if e, ok := e.(fileEdit); ok && e.delete {
			gone = append(gone, TargetAt(Place{Scene: e.s.nameOf(e.doc.path)}))
		}
		made, ok := e.(tableEdit)
		if !ok {
			continue
		}
		var key string
		switch edit := made.edit.(type) {
		case data.Remove:
			key = edit.Key
		case data.Rename:
			key = edit.Key
		default:
			continue
		}
		if !hasEntry(made.doc.Entries, key) {
			gone = append(gone, entryTarget(made.doc.Name, key))
		}
	}
	return gone
}

// insideEdited returns what fields can refer to inside the entries that some edits set a field
// of. Call it with mu held.
func (s *Session) insideEdited(edits []documentEdit) (all []data.Target) {
	for _, e := range edits {
		if made, ok := e.(tableEdit); ok {
			if set, ok := made.edit.(data.SetField); ok {
				all = append(all, insideOf([]api.DataTable{made.doc.DataTable}, set.Table, set.Key)...)
			}
		}
	}
	return all
}

// changeScene tells the game about an edit to the scene. Call it with mu held.
func (s *Session) changeScene(c change) {
	s.live = withEdit(s.live, c.edit)
	if s.behind {
		s.loadScene() // this may be the edit that lets the game load it
		return
	}
	if s.game != nil || s.moving {
		s.lastID++
		c.id, c.late = s.lastID, s.moving
		s.changes = append(s.changes, c)
		s.send(protocol.Change{ID: c.id, Edit: c.edit})
	}
}

// takeBack makes the scene what it would be without a change that the game
// refused. Call it with mu held.
func (s *Session) takeBack(refused protocol.Refused) {
	at := slices.IndexFunc(s.changes, func(c change) bool { return c.id == refused.ID })
	if at < 0 {
		return // it depended on one that was refused before, so it is gone already
	}
	s.refused = refused.Reason
	bad := s.changes[at].step
	// Later changes may build on this one, so they are taken back first and
	// then made again where that is possible.
	later := slices.Clone(s.changes[at:])
	s.changes = s.changes[:at]
	for _, c := range slices.Backward(later) {
		if err := c.step.apply(!c.undoing); err != nil {
			slog.Error("refused edit not taken back", "error", err)
			return
		}
	}
	for _, c := range later[1:] {
		if c.step == bad {
			continue
		}
		if err := c.step.apply(c.undoing); err != nil {
			s.forget(c.step)
			continue
		}
		s.changes = append(s.changes, c)
	}
	s.forget(bad)
	if slices.ContainsFunc(bad.do, func(e documentEdit) bool { _, ok := e.(tableEdit); return ok }) {
		s.data.late = true
		s.send(protocol.LoadData{Tables: s.allData()}) // it made the part that is about data
		s.checkData()
	}
	s.live = nil
	s.forgetLacks()
	for _, doc := range s.documents() {
		compareWithFile(doc)
	}
}

// forget removes a step from the history. Call it with mu held.
func (s *Session) forget(st *step) {
	isIt := func(other *step) bool { return other == st }
	s.past, s.future = slices.DeleteFunc(s.past, isIt), slices.DeleteFunc(s.future, isIt)
}

// forgetEdits removes the steps about a document, because it has been replaced.
// What one of them did to other documents stays, so steps that come after it on the
// way back or forward do not fit those any more and are removed too. Call it with mu
// held.
func (s *Session) forgetEdits(doc document) {
	s.past, s.future = without(s.past, doc), without(s.future, doc)
}

// without returns steps, of which the last one is the next, without those that need
// one about a document.
func without(steps []*step, doc document) (left []*step) {
	replaced := []document{doc}
	for _, st := range slices.Backward(steps) {
		if !slices.ContainsFunc(replaced, st.isAbout) {
			left = append(left, st)
			continue
		}
		for _, e := range st.do {
			replaced = append(replaced, e.document())
		}
	}
	slices.Reverse(left)
	return left
}

// withEdit returns the state as it will be when the game has made the edit, so
// the old value does not come back until then. It returns nil if only the scene
// can tell. Views share states, so it makes a new one.
func withEdit(state *protocol.EntityState, edit scene.Edit) *protocol.EntityState {
	switch edit := edit.(type) {
	case scene.SetField:
		return withField(state, edit)
	case scene.Together:
		for _, e := range edit.Edits {
			state = withEdit(state, e)
		}
		return state
	case scene.Rename:
		return state // it has no name in it
	}
	return nil
}

func withField(state *protocol.EntityState, edit scene.SetField) *protocol.EntityState {
	if state == nil || state.ID != edit.Entity {
		return state
	}
	if edit.Value.Kind == 0 {
		return nil // only the game knows the default that comes back
	}
	edited := *state
	if edit.Component == scene.TransformIndex {
		fields, err := value.Fields(&edited.Transform)
		if err != nil {
			return state
		}
		for _, f := range fields {
			if f.Name == edit.Field {
				edit.Value = edit.Over(f.Value)
			}
		}
		if err := value.SetField(&edited.Transform, edit.Field, edit.Value); err != nil {
			return state
		}
		return &edited
	}
	if edit.Component >= len(state.Components) {
		return state
	}
	edited.Components = slices.Clone(state.Components)
	c := &edited.Components[edit.Component]
	c.Fields = slices.Clone(c.Fields)
	for i := range c.Fields {
		if c.Fields[i].Name == edit.Field {
			c.Fields[i].Value = edit.Over(c.Fields[i].Value)
		}
	}
	return &edited
}
