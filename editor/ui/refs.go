package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// The columns that a list of references has before those of the entries. No field has
// these names, because theirs have no spaces.
const (
	refersColumn = "Refers to"
	sharedColumn = "Also used by"
)

// refList shows the entries that a field has a list of references to, as rows that can
// be edited where the list is. The key of a row is its place, from 1, because an entry
// can be in a list twice. It is for the UI thread, except for its properties.
type refList struct {
	*entryGrid
	owner session.Place // the entry that has the list
	field string
	table *fluidui.Property[session.Table] // what the grid shows
}

func newRefList(m *model, id string, owner session.Place, field string) *refList {
	l := &refList{owner: owner, field: field, table: fluidui.NewProperty(session.Table{})}
	l.entryGrid = &entryGrid{
		m: m, id: id, entry: fluidui.NewProperty(placeKey(0)), keyTitle: "#", keyWidth: 40,
		change: l.set, menu: l.options, act: l.do,
		widths: map[string][]fluidui.DataGridColumnLayout{},
	}
	return l
}

// refTable makes the table for a list of references to entries of another one. uses
// are all there are, to say which entries something else has too.
func refTable(to session.Table, items []api.Value, owner session.Place, uses []session.Use, readOnly string) session.Table {
	t := session.Table{Name: to.Name, ReadOnly: to.ReadOnly}
	if readOnly != "" {
		t.ReadOnly = readOnly
	}
	shared := false
	for i, item := range items {
		e := api.DataEntry{Key: placeKey(i), Fields: []api.Field{{Name: refersColumn, Value: item}}}
		var others []string
		for _, u := range uses {
			if u.Table == to.Name && u.Key == item.String && u.At != owner && !slices.Contains(others, u.In) {
				others = append(others, u.In)
			}
		}
		if len(others) > 0 {
			shared = true
			e.Fields = append(e.Fields, api.Field{Name: sharedColumn, Value: api.Value{Kind: api.KindString, String: strings.Join(others, ", ")}})
		}
		if at := entryIndex(to, item.String); at >= 0 {
			e.Fields = append(e.Fields, to.Entries[at].Fields...)
		} else {
			t.Problems = append(t.Problems, data.Problem{Key: e.Key, Path: []string{refersColumn}})
		}
		for _, p := range to.Problems {
			if p.Key == item.String {
				p.Key = e.Key
				t.Problems = append(t.Problems, p)
			}
		}
		t.Entries = append(t.Entries, e)
	}
	t.Fields = []api.FieldShape{{Name: refersColumn, Shape: api.Shape{Kind: api.KindString, RefersTo: to.Name}}}
	if shared {
		t.Fields = append(t.Fields, api.FieldShape{Name: sharedColumn}) // without a kind, it cannot be edited
	}
	t.Fields, t.Fresh = append(t.Fields, to.Fields...), to.Fresh
	return t
}

func (l *refList) element() fluidui.Element {
	const mostRows, header, around = 8, 26, 12 // around is a scrollbar and the line
	l.grid, l.shown = nil, session.Table{}     // the last one is gone
	canAdd := fluidui.Computed(l.table, func(t session.Table) bool { return t.ReadOnly == "" })
	hasOne := fluidui.Computed2(l.table, l.entry, func(t session.Table, key string) bool {
		return t.ReadOnly == "" && entryIndex(t, key) >= 0
	})
	head := fluidui.FlexRow(
		fluidui.Text(l.field).Muted().Truncate().Grow(1),
		gridButtons(l.id, canAdd, hasOne, l.add, l.duplicate, l.remove, l.move),
		iconButton(l.id+"-go", "arrow-right", "Go to the selected one", l.follow).BindEnabled(hasOne),
	).Gap(space).Padding(0, space, 0, 2*space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink()
	rows := min(max(len(l.table.Get().Entries), 1), mostRows)
	pane := fluidui.FlexColumn().ID(l.id + "-pane").Height(fluidui.Px(float64(header + rows*rowHeight + around))).
		Width(fluidui.Percent(100)).NoShrink()
	return fluidui.FlexColumn(head, line(), l.in(pane, l.table), line()).Width(fluidui.Percent(100)).NoShrink()
}

// keys returns the keys that the list has.
func (l *refList) keys() (keys []api.Value) {
	for _, e := range l.table.Get().Entries {
		keys = append(keys, valueIn(e.Fields, refersColumn))
	}
	return keys
}

// selectedAt returns the place of the selected row, or -1.
func (l *refList) selectedAt() int { return entryIndex(l.table.Get(), l.entry.Get()) }

// setKeys gives the owner another list, and selects a row.
func (l *refList) setKeys(keys []api.Value, selected int) {
	v := api.Value{Kind: api.KindList, List: keys}
	if l.m.editDataAt(l.owner, data.SetField{Table: l.owner.Table, Key: l.owner.Key, Field: l.field, Value: v}) == nil {
		l.entry.Set(placeKey(selected))
	}
}

// set changes a cell: which entry a row refers to, or something in that entry.
func (l *refList) set(key, field string, v api.Value) error {
	t := l.table.Get()
	at := entryIndex(t, key)
	if at < 0 {
		return nil
	}
	if field == refersColumn {
		keys := l.keys()
		keys[at] = api.Value{Kind: api.KindString, String: v.String}
		l.setKeys(keys, at)
		return nil
	}
	return l.m.editDataAt(l.owner, data.SetField{Table: t.Name, Key: l.keys()[at].String, Field: field, Value: v})
}

func (l *refList) add() {
	last := len(l.keys()) // before there is one more
	_, err := l.m.session().AddPart(l.owner.Table, l.owner.Key, l.field)
	l.m.report(err)
	if err == nil {
		l.entry.Set(placeKey(last))
	}
}

// duplicate lets the list refer to the same entry once more. The user can then choose
// another one for it.
func (l *refList) duplicate() {
	if at := l.selectedAt(); at >= 0 {
		l.setKeys(slices.Insert(l.keys(), at, l.keys()[at]), at+1)
	}
}

// remove takes the selected row off the list. The entry stays.
func (l *refList) remove() {
	if at := l.selectedAt(); at >= 0 && l.table.Get().ReadOnly == "" {
		keys := slices.Delete(l.keys(), at, at+1)
		l.setKeys(keys, max(min(at, len(keys)-1), 0))
	}
}

func (l *refList) move(by int) {
	keys, at := l.keys(), l.selectedAt()
	if to := at + by; at >= 0 && to >= 0 && to < len(keys) && l.mayMove() {
		keys[at], keys[to] = keys[to], keys[at]
		l.setKeys(keys, to)
	}
}

// follow goes to the entry of the selected row.
func (l *refList) follow() {
	if at := l.selectedAt(); at >= 0 {
		l.m.follow(session.Place{Table: l.table.Get().Name, Key: l.keys()[at].String})
	}
}

func (l *refList) options() []fluidui.SelectOption {
	readOnly, none := l.table.Get().ReadOnly != "", l.selectedAt() < 0
	return []fluidui.SelectOption{
		{Value: "go", Label: "Go to It", Disabled: none},
		{Kind: fluidui.MenuSeparator},
		{Value: "add", Label: "Add", Disabled: readOnly},
		{Value: "duplicate", Label: "Duplicate", Disabled: readOnly || none},
		{Value: "delete", Label: "Take off the List", Disabled: readOnly || none},
		{Value: "move-up", Label: "Move Up", Disabled: readOnly || none},
		{Value: "move-down", Label: "Move Down", Disabled: readOnly || none},
	}
}

func (l *refList) do(choice string) {
	switch choice {
	case "go":
		l.follow()
	case "add":
		l.add()
	case "duplicate":
		l.duplicate()
	case "delete":
		l.remove()
	case "move-up":
		l.move(-1)
	case "move-down":
		l.move(1)
	}
}

// follow goes to a place that something refers to, or that refers to something. The
// button above the table goes back.
func (m *model) follow(to session.Place) {
	from := session.Place{Scene: m.sceneFile.Get(), Entity: m.selected.Get()}
	if m.hasTable.Get() {
		from = session.Place{Table: m.table.Get(), Key: m.entry.Get()}
	}
	if to.Table != "" && entryIndex(m.tableNamed(to.Table), to.Key) < 0 {
		return // nothing is chosen, or it is gone
	}
	m.goTo(to)
	if to.Table != "" {
		m.visited = append(m.visited, from)
	}
}

// goBack returns to where the user came from, which is the scene if they have followed
// nothing.
func (m *model) goBack() {
	last := len(m.visited) - 1
	if last < 0 {
		m.closeTable()
		return
	}
	to, left := m.visited[last], m.visited[:last]
	m.goTo(to)
	if to.Table != "" {
		m.visited = left // going to the scene forgets all of them
	}
}

// addReferred makes a new entry for a field that refers to one, and goes there.
func (m *model) addReferred(owner session.Place, field, table string) {
	key, err := m.session().AddPart(owner.Table, owner.Key, field)
	m.report(err)
	if err == nil {
		m.follow(session.Place{Table: table, Key: key})
	}
}

// usesFound is what findUses has found.
type usesFound struct {
	at     session.Place
	uses   []session.Use     // all there are
	inCode []session.CodeUse // of the key at that place
	err    error
}

// findUses finds out what refers to what, for the selected entry. It reads files, so
// it is only for when that entry or the data has changed. Call it with mu held.
func (m *model) findUses() {
	at := session.Place{Table: m.table.Get(), Key: m.entry.Get()}
	m.found = usesFound{at: at}
	if at.Table == "" || at.Key == "" {
		return
	}
	if m.found.uses, m.found.err = m.session().Uses(); m.found.err == nil {
		m.found.inCode, m.found.err = m.session().UsesInCode(at.Key)
	}
}

// ofEntry returns the uses of the entry that findUses was about.
func (f usesFound) ofEntry() (uses []session.Use) {
	for _, u := range f.uses {
		if u.Table == f.at.Table && u.Key == f.at.Key {
			uses = append(uses, u)
		}
	}
	return uses
}

// showUses adds what refers to the entry.
func (m *model) showUses(f *form, place string) {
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
		f.rows = append(f.rows, row{kind: noteRow, key: place + "/used/" + u.String(), label: "The code has this key in " + u.String()})
	}
	if len(uses)+len(found.inCode) == 0 {
		f.rows = append(f.rows, row{kind: noteRow, key: place + "/used/none", label: "Nothing"})
	}
}
