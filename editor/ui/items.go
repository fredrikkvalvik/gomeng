package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// The columns of a list that are no fields of what is in it. No field has these names,
// because theirs have no spaces and a capital.
const (
	refersColumn api.FieldName = "Refers to"
	sharedColumn api.FieldName = "Also used by"
	valueColumn  api.FieldName = "value" // for what has no fields, such as a number
)

// itemList shows what a list has as rows of a table that can be edited: structs, or the
// entries that it refers to. What does not fit in a cell of the selected row is below the
// table. The key of a row is its place, from 1. It is for the UI thread, except for its
// properties.
type itemList struct {
	*entryGrid
	of    target
	path  api.FieldPath // to the list
	item  api.Shape
	start []api.Value // what a new list has in it
	field string
	mark  *field                           // of the list in the inspector
	table *fluidui.Property[session.Table] // what the grid shows
	below *fluidui.Property[[]row]         // what is below that
}

// isItems says if an itemList shows the values of a shape.
func isItems(shape api.Shape) bool {
	if shape.Kind != api.KindList || shape.Item == nil || shape.Item.Kind == 0 || shape.Curve || shape.Item.Block > 0 {
		return false
	}
	return !isWords(shape)
}

// isWords says if the values of a shape are lists of plain texts.
func isWords(shape api.Shape) bool {
	return shape.Kind == api.KindList && shape.Item != nil && shape.Item.Kind == api.KindString && shape.Item.Refers == api.RefKind{} && !shape.Item.Color
}

// addItems adds a list, and updates what it shows.
func (f *form) addItems(of target, path api.FieldPath, known data.Spot, as rowSpec) {
	items := known.Now().List
	as.kind, as.lines, as.value = itemsRow, len(items), known.Now()
	f.add(as)
	key := keyOfRow(as.key, itemsRow)
	l := f.m.lists[key]
	if l == nil {
		l = newItemList(f.m, key, of, path, inWords(known.Name))
		f.m.lists[key] = l
	}
	l.mark, l.item, l.start = f.m.fields[key], *known.Shape.Item, known.Start.List
	readOnly := ""
	if f.readOnly {
		readOnly = "it cannot be changed here"
	}
	if to := known.Shape.Item.Refers.Table; to.IsSet() && of.at.Table.IsSet() { // a script has no parts
		l.table.Set(refTable(f.m.tableNamed(to), items, of.at.Place, f.m.found.uses, readOnly))
		return
	}
	t := itemTable(of, path, known, readOnly)
	l.table.Set(t)
	below := &form{m: f.m, readOnly: f.readOnly}
	if at := data.EntryIndex(t.Entries, l.entry.Get()); at >= 0 {
		for _, inner := range t.Fields {
			if fitsCell(inner.Shape) {
				continue
			}
			deeper := l.pathOf(at, inner.Name)
			below.addField(of, deeper, rowSpec{key: key + "/" + elementID(deeper[len(path):].ID()), owner: as.owner, inside: true, optional: true})
		}
		if len(below.rows) > 0 {
			title := row{kind: groupRow, key: key + "/" + elementID(strconv.Itoa(at)), label: oneOf(inWords(known.Name)) + " " + strconv.Itoa(at+1), inside: as.inside}
			below.rows = slices.Insert(below.rows, 0, title)
		}
	}
	l.below.Set(below.rows)
}

func newItemList(m *workbench, id elementID, of target, path api.FieldPath, name string) *itemList {
	l := &itemList{of: of, path: path, field: name, table: fluidui.NewProperty(session.Table{}), below: fluidui.NewProperty([]row(nil))}
	l.entryGrid = &entryGrid{
		m: m, id: id, entry: fluidui.NewProperty(placeKey(0)), keyTitle: "#", keyWidth: 40,
		change: l.set, choose: func(api.EntryKey) { m.refresh() }, about: l.row, place: l.placeOf,
		widths: map[api.TableName][]fluidui.DataGridColumnLayout{},
	}
	return l
}

// itemTable makes the table for a list of anything but the parts of an entry.
func itemTable(of target, path api.FieldPath, list data.Spot, readOnly string) session.Table {
	item := *list.Shape.Item
	t := session.Table{Name: api.NewTableName(string(list.Name)), ReadOnly: readOnly, Fields: []api.FieldShape{{Name: valueColumn, Shape: item}}}
	if isGroup(item) {
		t.Fields = of.types.Structs[item.Struct].Fields
	}
	for _, f := range t.Fields {
		t.Fresh = append(t.Fresh, api.Field{Name: f.Name, Value: data.EmptyOf(f.Shape)})
	}
	for i, v := range list.Now().List {
		fields := v.Fields
		if !isGroup(item) {
			fields = []api.Field{{Name: valueColumn, Value: v}}
		}
		t.Entries = append(t.Entries, api.DataEntry{Key: placeKey(i), Fields: fields})
	}
	for _, p := range of.problems {
		if p.Key == of.at.Key {
			t.Problems = append(t.Problems, problemInItem(p, path)...)
		}
	}
	return t
}

// refTable makes the table for a list of references to entries of another one. uses
// are all there are, to say which entries something else has too.
func refTable(to session.Table, items []api.Value, owner session.Place, uses []session.Use, readOnly string) session.Table {
	t := session.Table{Name: to.Name, ReadOnly: to.ReadOnly, Locked: map[api.EntryKey]string{}}
	if readOnly != "" {
		t.ReadOnly = readOnly
	}
	shared := false
	for i, item := range items {
		refers := to.Name.Kind().Entry(api.NewRefName(item.String))
		e := api.DataEntry{Key: placeKey(i), Fields: []api.Field{{Name: refersColumn, Value: item}}}
		var others []string
		for _, u := range uses {
			if u.To == session.TargetAt(session.Place{DataID: refers}) && u.At != owner && !slices.Contains(others, u.In) {
				others = append(others, u.In)
			}
		}
		if len(others) > 0 {
			shared = true
			e.Fields = append(e.Fields, api.Field{Name: sharedColumn, Value: api.Value{Kind: api.KindString, String: strings.Join(others, ", ")}})
		}
		if by := to.Locked[refers.Key]; by != "" {
			t.Locked[e.Key] = by
		}
		if at := data.EntryIndex(to.Entries, refers.Key); at >= 0 {
			e.Fields = append(e.Fields, to.Entries[at].Fields...)
		} else {
			t.Problems = append(t.Problems, data.Problem{Key: e.Key, Path: api.PathTo(refersColumn)})
		}
		for _, p := range to.Problems {
			if p.Key == refers.Key {
				p.Key = e.Key
				t.Problems = append(t.Problems, p)
			}
		}
		t.Entries = append(t.Entries, e)
	}
	t.Fields = []api.FieldShape{{Name: refersColumn, Shape: api.Shape{Kind: api.KindString, Refers: to.Name.Kind()}}}
	if shared {
		t.Fields = append(t.Fields, api.FieldShape{Name: sharedColumn}) // without a kind, it cannot be edited
	}
	t.Fields, t.Fresh = append(t.Fields, to.Fields...), to.Fresh
	return t
}

func (l *itemList) element(r row) fluidui.Element {
	const mostRows, header, around = 8, 26, 12 // around is a scrollbar and the line
	l.grid, l.shown = nil, session.Table{}     // the last one is gone
	parts := []fluidui.Element{
		wideName(l.m, fluidui.Text(l.field).Muted(), r.comment),
		gridButtons(l.entryGrid, l.id, l.table),
	}
	if l.refers() {
		parts = append(parts, buttonsFor(l.m, l.table, l.entry, l.row)(l.id+"-go", lucide.ArrowRight, "Go to the selected one", goToCommand))
	}
	if r.template.IsSet() {
		parts = append(parts, followButton(r, l.mark))
	}
	head := listHead(parts...)
	rows := min(max(len(l.table.Get().Entries), 1), mostRows)
	pane := fluidui.FlexColumn().ID(string(l.id + "-pane")).Height(fluidui.Px(float64(header + rows*rowHeight + around))).
		Width(fluidui.Percent(100)).NoShrink()
	belowID := l.id + "-below"
	below := withRows(l.m, fluidui.FlexColumn().ID(string(belowID)).Width(fluidui.Percent(100)).NoShrink(), belowID, l.below)
	list := fluidui.FlexColumn(head, line(), l.in(pane, l.table), line()).Width(fluidui.Percent(100)).NoShrink().AccessibleName(l.field)
	return fluidui.FlexColumn(list, below).Width(fluidui.Percent(100)).NoShrink()
}

// listHead is the line above a list, with its name first. In a narrow panel, the buttons go
// below the name.
func listHead(parts ...fluidui.Element) fluidui.Element {
	return fluidui.FlexRow(parts...).Gap(space).Padding(0, space, 0, 2*space).Align(fluidui.AlignCenter).Wrap().Width(fluidui.Percent(100)).MinHeight(fluidui.Px(rowHeight)).NoShrink()
}

// refers says if what is in the list are references.
func (l *itemList) refers() bool {
	fields := l.table.Get().Fields
	return len(fields) > 0 && fields[0].Name == refersColumn
}

// pathOf returns the path to a column of a row.
func (l *itemList) pathOf(at int, column api.FieldName) api.FieldPath {
	path := l.path.At(at)
	if column == valueColumn || column == refersColumn {
		return path
	}
	return path.Into(column)
}

// placeOf returns the entry that a cell is in, and what leads there from it. In a script, that
// is no entry.
func (l *itemList) placeOf(key api.EntryKey, column api.FieldName) (session.Place, api.FieldPath) {
	t := l.table.Get()
	at := data.EntryIndex(t.Entries, key)
	if at >= 0 && l.refers() && column != refersColumn {
		return session.Place{DataID: referredBy(t, at)}, api.PathTo(column)
	}
	return l.of.at.Place, l.pathOf(at, column)
}

// referredBy returns the entry that a row of a refTable refers to.
func referredBy(t session.Table, at int) api.DataID {
	return t.Name.Kind().Entry(api.NewRefName(data.ValueIn(t.Entries[at].Fields, refersColumn).String))
}

// row returns the thing for a row.
func (l *itemList) row(key api.EntryKey) thing {
	of, t := thing{kind: aRow, list: l}, l.table.Get()
	if l.refers() {
		of.kind = aReference
	}
	if at := data.EntryIndex(t.Entries, key); at >= 0 {
		of.row = key
		if l.refers() {
			of.at = session.Place{DataID: referredBy(t, at)}
		}
	}
	return of
}

func (l *itemList) whyReadOnly() string { return l.table.Get().ReadOnly }

// edit changes the list, in one step, and selects a row. change gets a copy of it as it is
// now, and can change it in place.
func (l *itemList) edit(selected int, change func(items []api.Value) []api.Value) {
	if l.m.changeAt(l.of, l.path, func(now data.Spot) api.Value {
		return api.Value{Kind: api.KindList, List: change(slices.Clone(now.Now().List))}
	}) == nil {
		l.selectAt(selected)
	}
}

func (l *itemList) selectAt(at int) {
	l.entry.Set(placeKey(at))
	l.m.refresh() // what is below is that of another row
}

// set changes a cell: something in the list, or in an entry that it refers to.
func (l *itemList) set(key api.EntryKey, field api.FieldName, v api.Value) error {
	t := l.table.Get()
	at := data.EntryIndex(t.Entries, key)
	if at < 0 {
		return nil
	}
	if l.refers() && field != refersColumn {
		to := referredBy(t, at)
		return l.m.editDataAt(l.of.at.Place, data.SetField{Table: to.Table, Key: to.Key, Field: field, Value: v})
	}
	return l.m.changeAt(l.of, l.pathOf(at, field), func(now data.Spot) api.Value {
		if v.Kind == 0 && (field == refersColumn || field == valueColumn) {
			return data.EmptyOf(now.Shape) // a list has no gaps
		}
		return v
	})
}

// add puts a copy of the last item at the end, or of the last one that a new list has if there is
// none. For references, that is another entry.
func (l *itemList) add() {
	last := len(l.table.Get().Entries) // before there is one more
	if l.refers() {
		_, err := l.m.session().AddPart(l.of.at.DataID, l.path)
		l.m.report(err)
		if err == nil {
			l.selectAt(last)
		}
		return
	}
	l.edit(last, func(items []api.Value) []api.Value {
		added := data.EmptyOf(l.item)
		for _, like := range [][]api.Value{items, l.start} {
			if len(like) > 0 {
				added = like[len(like)-1]
				break
			}
		}
		return append(items, added)
	})
}

// duplicate puts an item there once more.
func (l *itemList) duplicate(key api.EntryKey) {
	if at := data.EntryIndex(l.table.Get().Entries, key); at >= 0 {
		l.edit(at+1, func(items []api.Value) []api.Value {
			if at < len(items) {
				items = slices.Insert(items, at, items[at])
			}
			return items
		})
	}
}

// remove takes a row off the list. An entry that it refers to stays.
func (l *itemList) remove(key api.EntryKey) {
	t := l.table.Get()
	at := data.EntryIndex(t.Entries, key)
	if at < 0 {
		return
	}
	l.edit(max(min(at, len(t.Entries)-2), 0), func(items []api.Value) []api.Value {
		if at < len(items) {
			items = slices.Delete(items, at, at+1)
		}
		return items
	})
}

func (l *itemList) move(key api.EntryKey, by int) {
	at := data.EntryIndex(l.table.Get().Entries, key)
	if to := at + by; at >= 0 && to >= 0 && to < len(l.table.Get().Entries) && l.mayMove() {
		l.edit(to, func(items []api.Value) []api.Value {
			if at < len(items) && to < len(items) {
				items[at], items[to] = items[to], items[at]
			}
			return items
		})
	}
}
