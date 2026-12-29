package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// The columns of a list that are no fields of what is in it. No field has these names,
// because theirs have no spaces and a capital.
const (
	refersColumn = "Refers to"
	sharedColumn = "Also used by"
	valueColumn  = "value" // for what has no fields, such as a number
)

// itemList shows what a list has as rows of a table that can be edited: structs, or the
// entries that it refers to. What does not fit in a cell of the selected row is below the
// table. The key of a row is its place, from 1. It is for the UI thread, except for its
// properties.
type itemList struct {
	*entryGrid
	of    target
	path  []string // to the list
	item  api.Shape
	field string
	mark  *field                           // of the list in the inspector
	table *fluidui.Property[session.Table] // what the grid shows
	below *fluidui.Property[[]row]         // what is below that
}

// isItems says if an itemList shows the values of a shape. References are only shown as one
// if they are in an entry, which can have parts.
func isItems(shape api.Shape, inEntry bool) bool {
	if shape.Kind != api.KindList || shape.Item == nil || shape.Item.Kind == 0 || shape.Curve || shape.Item.Block > 0 {
		return false
	}
	if shape.Item.RefersTo != "" {
		return inEntry
	}
	return shape.Item.Kind != api.KindString // those are words
}

// addItems adds a list, and updates what it shows.
func (f *form) addItems(of target, path []string, known data.Spot, as rowSpec) {
	items := known.Now().List
	as.kind, as.lines, as.value = itemsRow, len(items), known.Now()
	f.add(as)
	key := keyOfRow(as.key, itemsRow)
	l := f.m.lists[key]
	if l == nil {
		l = newItemList(f.m, key, of, path, known.Name)
		f.m.lists[key] = l
	}
	l.mark, l.item = f.m.fields[key], *known.Shape.Item
	readOnly := ""
	if f.readOnly {
		readOnly = "it cannot be changed here"
	}
	if to := known.Shape.Item.RefersTo; to != "" {
		l.table.Set(refTable(f.m.tableNamed(to), items, of.at.Place, f.m.found.uses, readOnly))
		return
	}
	t := itemTable(of, path, known, readOnly)
	l.table.Set(t)
	below := &form{m: f.m, readOnly: f.readOnly}
	if at := entryIndex(t, l.entry.Get()); at >= 0 {
		for _, inner := range t.Fields {
			if fitsCell(inner.Shape) {
				continue
			}
			deeper := l.pathOf(at, inner.Name)
			below.addField(of, deeper, rowSpec{key: key + "/" + strings.Join(deeper[len(path):], "/"), owner: as.owner, inside: true, optional: true})
		}
		if len(below.rows) > 0 {
			title := row{kind: groupRow, key: key + "/" + strconv.Itoa(at), label: oneOf(known.Name) + " " + strconv.Itoa(at+1), inside: as.inside}
			below.rows = slices.Insert(below.rows, 0, title)
		}
	}
	l.below.Set(below.rows)
}

func newItemList(m *workbench, id string, of target, path []string, name string) *itemList {
	l := &itemList{of: of, path: path, field: name, table: fluidui.NewProperty(session.Table{}), below: fluidui.NewProperty([]row(nil))}
	l.entryGrid = &entryGrid{
		m: m, id: id, entry: fluidui.NewProperty(placeKey(0)), keyTitle: "#", keyWidth: 40,
		change: l.set, choose: func(string) { m.refresh() }, menu: l.options, act: l.do,
		widths: map[string][]fluidui.DataGridColumnLayout{},
	}
	return l
}

// itemTable makes the table for a list of anything but references.
func itemTable(of target, path []string, list data.Spot, readOnly string) session.Table {
	item := *list.Shape.Item
	t := session.Table{Name: list.Name, ReadOnly: readOnly, Fields: []api.FieldShape{{Name: valueColumn, Shape: item}}}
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
	in := data.InProblem(of.all, of.types, path)
	for _, p := range of.problems {
		if p.Key == of.at.Key && len(p.Path) > len(in) && slices.Equal(p.Path[:len(in)], in) {
			key := strings.TrimPrefix(p.Path[len(in)], data.ItemPrefix)
			t.Problems = append(t.Problems, data.Problem{Key: key, Path: p.Path[len(in)+1:], Text: p.Text})
		}
	}
	return t
}

// refTable makes the table for a list of references to entries of another one. uses
// are all there are, to say which entries something else has too.
func refTable(to session.Table, items []api.Value, owner session.Place, uses []session.Use, readOnly string) session.Table {
	t := session.Table{Name: to.Name, ReadOnly: to.ReadOnly, Locked: map[string]string{}}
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
		if by := to.Locked[item.String]; by != "" {
			t.Locked[e.Key] = by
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

func (l *itemList) element(r row) fluidui.Element {
	const mostRows, header, around = 8, 26, 12 // around is a scrollbar and the line
	l.grid, l.shown = nil, session.Table{}     // the last one is gone
	canAdd := fluidui.Computed(l.table, func(t session.Table) bool { return t.ReadOnly == "" })
	hasOne := fluidui.Computed2(l.table, l.entry, func(t session.Table, key string) bool {
		return t.ReadOnly == "" && entryIndex(t, key) >= 0
	})
	parts := []fluidui.Element{
		fluidui.Text(l.field).Muted().Truncate().Grow(1),
		gridButtons(l.id, canAdd, hasOne, l.add, l.duplicate, l.remove, l.move),
	}
	if l.refers() {
		parts = append(parts, iconButton(l.id+"-go", "arrow-right", "Go to the selected one", l.follow).BindEnabled(hasOne))
	}
	if r.template != "" {
		parts = append(parts, followButton(r, l.mark))
	}
	head := listHead(parts...)
	rows := min(max(len(l.table.Get().Entries), 1), mostRows)
	pane := fluidui.FlexColumn().ID(l.id + "-pane").Height(fluidui.Px(float64(header + rows*rowHeight + around))).
		Width(fluidui.Percent(100)).NoShrink()
	below := withRows(l.m, fluidui.FlexColumn().ID(l.id+"-below").Width(fluidui.Percent(100)).NoShrink(), l.id+"-below", l.below)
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
func (l *itemList) pathOf(at int, column string) []string {
	path := slices.Concat(l.path, []string{strconv.Itoa(at)})
	if column == valueColumn || column == refersColumn {
		return path
	}
	return append(path, column)
}

// selectedAt returns the place of the selected row, or -1.
func (l *itemList) selectedAt() int { return entryIndex(l.table.Get(), l.entry.Get()) }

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
func (l *itemList) set(key, field string, v api.Value) error {
	t := l.table.Get()
	at := entryIndex(t, key)
	if at < 0 {
		return nil
	}
	if l.refers() && field != refersColumn {
		to := valueIn(t.Entries[at].Fields, refersColumn).String
		return l.m.editDataAt(l.of.at.Place, data.SetField{Table: t.Name, Key: to, Field: field, Value: v})
	}
	return l.m.changeAt(l.of, l.pathOf(at, field), func(now data.Spot) api.Value {
		if v.Kind == 0 && (field == refersColumn || field == valueColumn) {
			return data.EmptyOf(now.Shape) // a list has no gaps
		}
		return v
	})
}

// add puts a copy of the last item at the end. For references, that is another entry.
func (l *itemList) add() {
	last := len(l.table.Get().Entries) // before there is one more
	if l.refers() {
		_, err := l.m.session().AddPart(l.of.at.Table, l.of.at.Key, l.path...)
		l.m.report(err)
		if err == nil {
			l.selectAt(last)
		}
		return
	}
	l.edit(last, func(items []api.Value) []api.Value {
		added := data.EmptyOf(l.item)
		if len(items) > 0 {
			added = items[len(items)-1]
		}
		return append(items, added)
	})
}

// duplicate puts the selected item there once more.
func (l *itemList) duplicate() {
	if at := l.selectedAt(); at >= 0 {
		l.edit(at+1, func(items []api.Value) []api.Value {
			if at < len(items) {
				items = slices.Insert(items, at, items[at])
			}
			return items
		})
	}
}

// remove takes the selected row off the list. An entry that it refers to stays.
func (l *itemList) remove() {
	at, t := l.selectedAt(), l.table.Get()
	if at < 0 || t.ReadOnly != "" {
		return
	}
	l.edit(max(min(at, len(t.Entries)-2), 0), func(items []api.Value) []api.Value {
		if at < len(items) {
			items = slices.Delete(items, at, at+1)
		}
		return items
	})
}

func (l *itemList) move(by int) {
	at := l.selectedAt()
	if to := at + by; at >= 0 && to >= 0 && to < len(l.table.Get().Entries) && l.mayMove() {
		l.edit(to, func(items []api.Value) []api.Value {
			if at < len(items) && to < len(items) {
				items[at], items[to] = items[to], items[at]
			}
			return items
		})
	}
}

// follow goes to the entry of the selected row.
func (l *itemList) follow() {
	if at, t := l.selectedAt(), l.table.Get(); at >= 0 {
		l.m.follow(session.Place{Table: t.Name, Key: valueIn(t.Entries[at].Fields, refersColumn).String})
	}
}

func (l *itemList) options() []fluidui.SelectOption {
	readOnly, none, remove := l.table.Get().ReadOnly != "", l.selectedAt() < 0, "Delete"
	var options []fluidui.SelectOption
	if l.refers() {
		remove = "Take off the List" // the entry stays
		options = []fluidui.SelectOption{{Value: "go", Label: "Go to It", Disabled: none}, {Kind: fluidui.MenuSeparator}}
	}
	return append(options, []fluidui.SelectOption{
		{Value: "add", Label: "Add", Disabled: readOnly},
		{Value: "duplicate", Label: "Duplicate", Disabled: readOnly || none},
		{Value: "delete", Label: remove, Disabled: readOnly || none},
		{Value: "move-up", Label: "Move Up", Disabled: readOnly || none},
		{Value: "move-down", Label: "Move Down", Disabled: readOnly || none},
	}...)
}

func (l *itemList) do(choice string) {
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
