package editortest

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// List is a table whose rows are numbered from 1, such as the references in a field or the
// animations of a sheet.
type List struct{ *Scope }

// Row is a row by its number.
func (l *List) Row(number int, test func(row *Row)) {
	l.e.t.Helper()
	key := strconv.Itoa(number)
	if numbers := l.Column(numberTitle); !slices.Contains(numbers, key) {
		l.e.fail("there is no row %d: there are %d", number, len(numbers))
	}
	l.e.enter("row "+key, func() { test(&Row{l, key}) })
}

const numberTitle = "#"

// Row is a row of a List.
type Row struct {
	list *List
	key  string
}

// Select clicks on it.
func (r *Row) Select() {
	r.list.e.t.Helper()
	r.list.Click(cell(r.key, numberTitle))
}

// Pick chooses something in its menu, such as Duplicate.
func (r *Row) Pick(item string) {
	r.list.e.t.Helper()
	r.list.RightClick(cell(r.key, numberTitle))
	r.list.Click(item)
}

// Cell is one of its cells, by the title of the column. What the game has is in the whole list.
func (r *Row) Cell(column string, test func(cell *Field)) {
	e := r.list.e
	e.t.Helper()
	e.enter(column, func() {
		test(&Field{r.list.Scope, column, cell(r.key, column), func() any {
			e.t.Helper()
			e.fail("ask the entry for the whole list")
			return nil
		}})
	})
}

// Fill types in one of its cells, by the title of the column.
func (r *Row) Fill(column, text string) {
	r.list.e.t.Helper()
	r.list.Fill(cell(r.key, column), text)
}

// Choose picks a choice in one of its cells.
func (r *Row) Choose(column, choice string) {
	r.list.e.t.Helper()
	r.list.Choose(cell(r.key, column), choice)
}

// Column returns what is in a column of the table in a scope, from top to bottom.
func (s *Scope) Column(title string) (cells []string) {
	s.e.t.Helper()
	nodes := s.nodes()
	header := slices.IndexFunc(nodes, func(n node) bool { return n.Role == fluidui.AccessibilityColumnHeader && n.Name == title })
	if header < 0 {
		s.e.fail("there is no column %q", title)
	}
	for _, n := range nodes {
		if n.Role == fluidui.AccessibilityCell && n.ColumnIndex == nodes[header].ColumnIndex {
			cells = append(cells, n.Name)
		}
	}
	return cells
}

// Tree returns the items of the list in a scope that are in view, from top to bottom. What is
// under another begins with two spaces for each level.
func (s *Scope) Tree() (items []string) {
	s.e.t.Helper()
	for _, n := range s.nodes() {
		if n.Role == fluidui.AccessibilityTreeItem {
			items = append(items, strings.Repeat("  ", max(n.Level-1, 0))+n.Name)
		}
	}
	return items
}
