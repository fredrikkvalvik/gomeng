package editortest

import (
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Table is an open table of data.
type Table struct {
	*Scope
	name string
}

// Table is a table by its name. It is opened first if it is not in view.
func (e *Editor) Table(name string, test func(table *Table)) {
	e.t.Helper()
	in := e.part(name, isPart)
	if _, closed := in.inside(); closed != "" {
		if e.Sees(named("Show the project")) {
			e.Click("Show the project")
		}
		e.Panel("Project", func(project *Scope) { project.Click(name) })
	}
	e.enter(name, func() {
		e.t.Helper()
		in.nodes()
		test(&Table{in, name})
	})
}

// Entry is an entry by its key.
func (t *Table) Entry(key string, test func(entry *Entry)) {
	t.e.t.Helper()
	if keys := t.InGame(); !slices.Contains(keys, key) {
		t.e.fail("there is no entry %q: the game has %q", key, keys)
	}
	t.e.enter(key, func() { test(&Entry{table: t, key: key}) })
}

// Columns returns the titles of the columns in view, from left to right.
func (t *Table) Columns() (titles []string) {
	t.e.t.Helper()
	for _, n := range t.nodes() {
		if n.Role == fluidui.AccessibilityColumnHeader {
			titles = append(titles, n.Name)
		}
	}
	return titles
}

// Width returns how wide a column is, in points.
func (t *Table) Width(column string) float64 {
	t.e.t.Helper()
	return t.find(column).at.Bounds.W
}

// InGame returns the keys of the entries that the game has, in the order of the file.
func (t *Table) InGame() (keys []string) {
	t.e.t.Helper()
	t.e.Game.now(func(r *run) {
		for _, table := range r.data {
			if string(table.Name) == t.name {
				for _, e := range table.Entries {
					keys = append(keys, string(e.Key))
				}
			}
		}
	})
	return keys
}

// Entry is an entry of a table.
type Entry struct {
	table *Table
	key   string
	alone bool // it has the window that the test is in, which has no table
}

// Select clicks on it in the table.
func (y *Entry) Select() {
	y.table.e.t.Helper()
	if y.alone {
		return
	}
	y.table.Click(cell(y.key, "Key"))
}

// Choose picks something in its menu, such as Duplicate.
func (y *Entry) Choose(item string) {
	y.table.e.t.Helper()
	y.table.RightClick(cell(y.key, "Key"))
	y.table.Click(item)
}

// Rename types another key for it. The editor asks first if something uses it.
func (y *Entry) Rename(key string) {
	y.table.e.t.Helper()
	y.table.Fill(cell(y.key, "Key"), key)
}

// Cell is a cell of it in the table, by the title of the column.
func (y *Entry) Cell(column string, test func(cell *Field)) {
	y.table.e.t.Helper()
	y.table.e.enter(column, func() {
		test(&Field{y.table.Scope, column, cell(y.key, column), func() any { return y.value(column) }})
	})
}

// Field is a field in the inspector, which it selects the entry for.
func (y *Entry) Field(name string, test func(field *Field)) {
	y.table.e.t.Helper()
	y.Select()
	y.table.e.inspectorField(name, func() any { return y.value(name) }, test)
}

// List is a list in the inspector, of structs or of references, which it selects the entry for.
func (y *Entry) List(field string, test func(list *List)) {
	e := y.table.e
	e.t.Helper()
	y.Select()
	e.scrollTo(e.inspector(), field)
	in := e.part(field, func(n node) bool { return isPart(n) && isIn(e.inView(), n, e.inspector().nodes()[0].ID) })
	e.enter(field, func() {
		e.t.Helper()
		in.nodes()
		test(&List{in})
	})
}

// InGame returns a field as the game has it, as Field.InGame does.
func (y *Entry) InGame(field string) any {
	y.table.e.t.Helper()
	return y.value(field)
}

func (y *Entry) value(field string) (v any) {
	y.table.e.t.Helper()
	found := false
	y.table.e.Game.now(func(r *run) {
		for _, t := range r.data {
			for _, e := range t.Entries {
				if string(t.Name) == y.table.name && string(e.Key) == y.key {
					v, found = plain(valueIn(e.Fields, field)), true
				}
			}
		}
	})
	if !found {
		y.table.e.fail("the game has no entry %s", y.key)
	}
	return v
}

// cell is a cell by the key of its row and the title of its column.
func cell(row, column string) Target {
	return Target{text: fmt.Sprintf("the cell %s of %s", column, row), find: func(_ *Editor, nodes []node) (spot, string) {
		var titles, keys []node
		for _, n := range nodes {
			switch {
			case n.Role == fluidui.AccessibilityColumnHeader && n.Name == column:
				titles = append(titles, n)
			case n.Role == fluidui.AccessibilityCell && n.ColumnIndex == keyColumn && n.Name == row:
				keys = append(keys, n)
			}
		}
		if len(titles) != 1 || len(keys) != 1 {
			return spot{}, fmt.Sprintf("%d columns in view have that title, and %d rows that key", len(titles), len(keys))
		}
		for _, n := range nodes {
			if n.Role == fluidui.AccessibilityCell && n.RowIndex == keys[0].RowIndex && n.ColumnIndex == titles[0].ColumnIndex {
				return middleOf(n)
			}
		}
		return spot{}, "it is not in view"
	}}
}

const keyColumn = 0
