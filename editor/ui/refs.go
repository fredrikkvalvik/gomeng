package ui

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// follow goes to a place that something refers to, or that refers to something. The
// button above it goes back.
func (m *workbench) follow(to session.Place) {
	if to.Table != "" && entryIndex(m.tableNamed(to.Table), to.Key) < 0 {
		return // nothing is chosen, or it is gone
	}
	m.visit(to)
}

// addReferred makes a new entry for a field that refers to one, and goes there.
func (m *workbench) addReferred(owner session.Place, path []string, table string) {
	key, err := m.session().AddPart(owner.Table, owner.Key, path...)
	m.report(err)
	if err == nil {
		m.follow(session.Place{Table: table, Key: key})
	}
}

// usesFound is what usesOf has found.
type usesFound struct {
	at     session.Place
	uses   []session.Use      // all there are
	inCode []session.CodeLine // of the key at that place
	err    error
}

// findUses finds out what refers to what, for the selected entry. It reads files, so
// it is only for when that entry or the data has changed. Call it with mu held.
func (m *workbench) findUses() {
	m.found = m.usesOf(session.Place{Table: m.table.Get(), Key: m.entry.Get()})
}

func (m *workbench) usesOf(entry session.Place) usesFound {
	found := usesFound{at: entry}
	if entry.Table == "" || entry.Key == "" {
		return found
	}
	if found.uses, found.err = m.session().Uses(); found.err == nil {
		found.inCode, found.err = m.session().UsesInCode(entry.Key)
	}
	return found
}

// ofEntry returns the uses of the entry that usesOf was about.
func (f usesFound) ofEntry() (uses []session.Use) {
	for _, u := range f.uses {
		if u.Table == f.at.Table && u.Key == f.at.Key {
			uses = append(uses, u)
		}
	}
	return uses
}

// showUses adds what refers to the entry.
func (m *workbench) showUses(f *form, place string) {
	f.header(row{label: "Used by", key: place + "/used", component: scene.TransformIndex})
	if f.folded {
		return
	}
	found := m.found
	if found.err != nil {
		f.rows = append(f.rows, row{kind: noteRow, key: place + "/used/problem", label: found.err.Error()})
		return
	}
	uses := found.ofEntry()
	for i, u := range uses {
		f.rows = append(f.rows, row{kind: useRow, key: place + "/used/" + strconv.Itoa(i), label: u.String(), to: u.At})
	}
	for _, u := range found.inCode {
		f.rows = append(f.rows, row{kind: noteRow, key: place + "/used/" + u.String(), label: "In code: " + u.String()})
	}
	if len(uses)+len(found.inCode) == 0 {
		f.rows = append(f.rows, row{kind: noteRow, key: place + "/used/none", label: "Nothing"})
	}
}
