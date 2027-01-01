package session

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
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
	about    []api.DataID // see partsIn
	made     int          // goes up with every step; 0 for one that is only just being made
	nudged   nudge        // if it is a small change out of several that are undone together
	at       Place        // where the user did it, if that is not what the edits are about
	// restarts means that the running scripts can still have what is gone now, so the
	// game starts over with the scene. It also does after a change to its settings.
	restarts bool
	// outdated means that a template has changed since, so the edits can have values of the
	// old one.
	outdated bool
}

// nudge says which small changes belong together. The zero value is for steps that are no nudge.
type nudge struct {
	first int       // made of the first one
	last  time.Time // when this one was
}

// nudgesWithin is how soon a nudge has to follow another one to belong to it.
const nudgesWithin = time.Second

// Nudge is for a small change that the user often makes several times after each other, such as
// with an arrow key. If do changes the same field as the nudge just before it, they are undone
// together.
func (w *Workbench) Nudge(do func()) {
	s := w.s
	s.mu.Lock()
	before := s.lastStep
	s.mu.Unlock()
	do()
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.past)
	if n == 0 || s.past[n-1].made <= before {
		return // it changed nothing
	}
	st := s.past[n-1]
	st.nudged = nudge{first: st.made, last: time.Now()}
	if n == 1 {
		return
	}
	previous := s.past[n-2]
	if previous.nudged.first > 0 && st.nudged.last.Sub(previous.nudged.last) <= nudgesWithin && sameField(previous, st) {
		st.nudged.first = previous.nudged.first
	}
}

// sameField says if two steps do nothing but set the same field.
func sameField(a, b *step) bool {
	field, ok := fieldOf(a)
	other, also := fieldOf(b)
	return ok && also && field == other
}

// fieldSet is a field that a step sets, in an entity or an entry.
type fieldSet struct {
	doc       document
	entity    api.EntityID
	component int
	key       api.EntryKey
	field     api.FieldName
	item      int // of the numbers of a vector, if only that changes
}

// fieldOf returns the only field that a step sets, if that is all it does.
func fieldOf(st *step) (f fieldSet, ok bool) {
	if len(st.do) != 1 {
		return f, false
	}
	switch made := st.do[0].(type) {
	case sceneEdit:
		if set, ok := made.edit.(scene.SetField); ok {
			return fieldSet{doc: made.document(), entity: set.Entity, component: set.Component, field: set.Field, item: set.Item}, true
		}
	case tableEdit:
		if set, ok := made.edit.(data.SetField); ok {
			return fieldSet{doc: made.document(), key: set.Key, field: set.Field}, true
		}
	}
	return f, false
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
	api.DataID              // without a Key, it is the whole table
	Scene      paths.InGame // or a template
	Entity     api.EntityID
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

// travel takes the last step of from that the workbench can take, with the nudges that belong
// to it, and moves them to to. Call it with mu held.
func (w *Workbench) travel(from, to *[]*step, undoing bool) (at Place, ok bool) {
	next := func() int {
		if i := w.last(*from, undoing); i >= 0 {
			return (*from)[i].nudged.first
		}
		return 0
	}
	for nudges := next(); ; {
		left := len(*from)
		at, ok = w.travelOne(from, to, undoing)
		if nudges == 0 || len(*from) == left || next() != nudges {
			return at, ok
		}
	}
}

// travelOne is travel for a single step.
func (w *Workbench) travelOne(from, to *[]*step, undoing bool) (at Place, ok bool) {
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
			gone = append(gone, TargetAt(Place{Scene: e.doc.path}))
		}
		made, ok := e.(tableEdit)
		if !ok {
			continue
		}
		id := api.DataID{Table: made.doc.Name}
		switch edit := made.edit.(type) {
		case data.Remove:
			id.Key = edit.Key
		case data.Rename:
			id.Key = edit.Key
		default:
			continue
		}
		if !hasEntry(made.doc.Entries, id.Key) {
			gone = append(gone, entryTarget(id))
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
				all = append(all, insideOf([]api.DataTable{made.doc.DataTable}, api.DataID{Table: set.Table, Key: set.Key})...)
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
