package session

import (
	"errors"
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// Workbench is a window's side of a session: what it owns, and undo for that. Only the owner
// of a thing changes it. The main one owns all that no other does, and always the scenes. A
// Session has the methods of its main one.
type Workbench struct {
	s       *Session
	of      api.DataID   // the entry that it is for; empty for the main one
	owns    []api.DataID // one without a Key is a whole table; the main one has none
	out     Output
	tables  []Table // the data as its view has it
	refused string  // why its last edit was not made

	id       int                             // of its preview, for the game
	preview  protocol.ShowPreview            // the pictures of it that the window wants
	toolUsed map[int]func(protocol.ToolUsed) // wait for the answer to a UseTool, by its ID
	touched  map[int]func([]api.Vec3)        // the same for a Touch and a TouchPreview
}

// all returns the main workbench and the others. Call it with mu held.
func (s *Session) all() []*Workbench { return append([]*Workbench{s.Workbench}, s.workbenches...) }

// errKept is what every other workbench than the main one says about new keys.
var errKept = errors.New("an entry can only be renamed in the main window")

// OpenEntry makes a workbench for an entry. It owns that and the parts of it, apart from
// those that another one has. out gets what there is to show, but no log and no thumbnails.
func (s *Session) OpenEntry(of api.DataID, out Output) (w *Workbench, err error) {
	s.update(func() {
		if err = s.Workbench.mayChange([]api.DataID{of}, false); err != nil {
			return
		}
		var t *table
		if t, err = s.editable(of.Table); err != nil {
			return
		}
		var parts []api.DataID
		if parts, err = s.partsOf(t, of.Key); err != nil {
			return
		}
		s.lastOpened++
		w = &Workbench{s: s, of: of, out: out, id: s.lastOpened}
		w.own([]api.DataID{of})
		w.own(slices.DeleteFunc(parts, func(p api.DataID) bool { return s.ownerOf(p) != s.Workbench }))
		s.workbenches = append(s.workbenches, w)
		s.showTables()
	})
	return w, err
}

// Close gives everything that a workbench owns back to the main one, with the steps about it.
func (w *Workbench) Close() {
	w.s.update(func() { w.s.closeWorkbench(w) })
}

func (s *Session) closeWorkbench(w *Workbench) {
	s.workbenches = slices.DeleteFunc(s.workbenches, func(other *Workbench) bool { return other == w })
	w.toolUsed, w.touched = nil, nil
	if w.preview.Space != (image.Point{}) {
		w.preview = protocol.ShowPreview{ID: w.id}
		s.send(w.preview)
	}
	s.showTables()
}

func (w *Workbench) isOpen() bool { return slices.Contains(w.s.all(), w) }

// closeGone closes the workbenches whose entry is not there any more, and returns them. Call
// it with mu held.
func (s *Session) closeGone() (gone []*Workbench) {
	for _, w := range slices.Clone(s.workbenches) {
		if !s.has(w.of) {
			s.closeWorkbench(w)
			gone = append(gone, w)
		}
	}
	return gone
}

// OwnerOf returns the workbench that owns an entry.
func (s *Session) OwnerOf(id api.DataID) *Workbench {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ownerOf(id)
}

// ownerOf returns the workbench that owns something. The empty DataID stands for the scenes.
// Call it with mu held.
func (s *Session) ownerOf(p api.DataID) *Workbench {
	for _, w := range s.workbenches {
		if slices.Contains(w.owns, p) || slices.Contains(w.owns, api.DataID{Table: p.Table}) {
			return w
		}
	}
	return s.Workbench
}

func (w *Workbench) isMain() bool { return w == w.s.Workbench }

// own takes what is not owned already. Call it with mu held.
func (w *Workbench) own(parts []api.DataID) {
	for _, p := range parts {
		if w.s.ownerOf(p) != w {
			w.owns = append(w.owns, p)
		}
	}
}

// String says where something is that this one owns.
func (w *Workbench) String() string {
	if w.isMain() {
		return "the main window"
	}
	return "the workbench of " + w.of.Title()
}

// mayChange says why a workbench cannot change all of some things, if it cannot. With taking,
// what only the main one owns will be its own. Call it with mu held.
func (w *Workbench) mayChange(parts []api.DataID, taking bool) error {
	if !w.isOpen() {
		return errors.New("the window is closed")
	}
	for _, p := range parts {
		owner := w.s.ownerOf(p)
		switch {
		case owner == w || taking && owner.isMain() && p != (api.DataID{}):
		case p == (api.DataID{}):
			return errors.New("a scene can only be changed in the main window")
		case p == owner.of:
			return fmt.Errorf("%s is open in its workbench", p.Title())
		default:
			return fmt.Errorf("%s belongs to %s", p.Title(), owner)
		}
	}
	return nil
}

// partsIn returns what edits are about: entries, and the empty DataID for a scene.
func partsIn(edits []documentEdit) (parts []api.DataID) {
	for _, e := range edits {
		about := []api.DataID{{}}
		if made, ok := e.(tableEdit); ok {
			about = partsInData(made.edit)
		}
		for _, p := range about {
			if !slices.Contains(parts, p) {
				parts = append(parts, p)
			}
		}
	}
	return parts
}

// partsInData returns the entries that an edit is about.
func partsInData(edit data.Edit) []api.DataID {
	in := func(keys ...api.EntryKey) (all []api.DataID) {
		for _, key := range keys {
			all = append(all, api.DataID{Table: data.TableOf(edit), Key: key})
		}
		return all
	}
	switch edit := edit.(type) {
	case data.SetField:
		return in(edit.Key)
	case data.Add:
		return in(edit.Entry.Key)
	case data.Remove:
		return in(edit.Key)
	case data.Move:
		return in(edit.Key)
	case data.Rename:
		return in(edit.Key, edit.To)
	case data.Together:
		var all []api.DataID
		for _, one := range edit.Edits {
			all = append(all, partsInData(one)...)
		}
		return all
	}
	return nil
}

// last returns the place of the step that a workbench takes next from a list: the last one
// that is about something it owns. It returns -1 if there is none, or if that would take away
// the entry that the window is for, such as undoing the step that made it: only the main one
// does that, after the window is closed. Call it with mu held.
func (w *Workbench) last(steps []*step, undoing bool) int {
	for i, st := range slices.Backward(steps) {
		if !w.isAbout(st) {
			continue
		}
		if !w.isMain() && slices.ContainsFunc(st.edits(undoing), w.removes) {
			return -1
		}
		return i
	}
	return -1
}

// removes says if an edit takes away the entry that the workbench is for.
func (w *Workbench) removes(e documentEdit) bool {
	made, ok := e.(tableEdit)
	if !ok {
		return false
	}
	edit, ok := made.edit.(data.Remove)
	return ok && w.of == api.DataID{Table: edit.Table, Key: edit.Key}
}

func (w *Workbench) isAbout(st *step) bool {
	return slices.ContainsFunc(st.about, func(p api.DataID) bool { return w.s.ownerOf(p) == w })
}

// withoutRedo returns the undone steps that stay after a new edit: those that the workbench
// could not redo, and that need none of the ones it could. Call it with mu held.
func (w *Workbench) withoutRedo(future []*step) (left []*step) {
	var lost []api.DataID
	for _, st := range slices.Backward(future) {
		if w.isAbout(st) || slices.ContainsFunc(st.about, func(p api.DataID) bool { return slices.Contains(lost, p) }) {
			lost = append(lost, st.about...)
			continue
		}
		left = append(left, st)
	}
	slices.Reverse(left)
	return left
}

// missing returns what refers to an entry that is gone and belongs to another workbench. A
// step cannot bring back such a thing, because only that one can bring back the entry. Call
// it with mu held.
func (w *Workbench) missing() (all []string) {
	if len(w.s.workbenches) == 0 || w.s.data.types == nil {
		return nil
	}
	uses, _ := w.s.uses() // a scene that cannot be read is reported elsewhere
	for _, u := range uses {
		if u.To.Kind.What != api.RefData {
			continue // no workbench owns a file
		}
		p := u.To.Kind.Entry(u.To.Name)
		if owner := w.s.ownerOf(p); owner != w && !w.s.has(p) {
			all = append(all, fmt.Sprintf("%s needs %s, which is gone and belongs to %s", u, p.Title(), owner))
		}
	}
	return all
}

// newIn returns the lines that are not in others.
func newIn(lines, others []string) error {
	lines = slices.DeleteFunc(lines, func(line string) bool { return slices.Contains(others, line) })
	if len(lines) == 0 {
		return nil
	}
	return errors.New(strings.Join(lines, "\n"))
}

// showTables works out the data that each workbench shows. Call it with mu held when the data
// has changed, or who owns it.
func (s *Session) showTables() {
	for _, w := range s.all() {
		w.tables = s.data.shown
		if len(s.workbenches) == 0 {
			continue
		}
		w.tables = slices.Clone(w.tables)
		for i, t := range w.tables {
			locked := map[api.EntryKey]string{}
			for _, e := range t.Entries {
				if owner := s.ownerOf(api.DataID{Table: t.Name, Key: e.Key}); owner != w && !owner.isMain() {
					locked[e.Key] = owner.String()
				}
			}
			w.tables[i].Locked = locked
		}
	}
}

// complete adds to what all workbenches show what is its own. Call it with mu held.
func (w *Workbench) complete(shared View) View {
	shared.Tables = w.tables
	shared.CanUndo, shared.CanRedo = w.last(w.s.past, true) >= 0, w.last(w.s.future, false) >= 0
	shared.Problem = w.s.problem(w)
	return shared
}
