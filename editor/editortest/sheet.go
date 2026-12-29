package editortest

import (
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Sheet is a sheet of images that is open. Its scope is the list of its animations. The
// picture next to that is "Sheet", see Point.
type Sheet struct {
	*Scope
	key string
}

// Sheet is a sheet by its key. It is opened first.
func (e *Editor) Sheet(key string, test func(sheet *Sheet)) {
	e.t.Helper()
	e.Table(api.SheetTable, func(sheets *Table) {
		sheets.Entry(key, func(sheet *Entry) { sheet.Select() })
	})
	in := e.part("Animations", isPart)
	e.enter("sheet "+key, func() {
		e.t.Helper()
		in.nodes()
		test(&Sheet{in, key})
	})
}

// InGame returns the animations that the game has.
func (s *Sheet) InGame() (animations []api.Animation) {
	s.e.t.Helper()
	s.e.Game.now(func(r *run) { animations = slices.Clone(r.sheet(s.key).Animations) })
	return animations
}

// Animation is one by its place in the list, from 1.
func (s *Sheet) Animation(place int, test func(animation *Animation)) {
	s.e.t.Helper()
	if has := len(s.InGame()); place < 1 || place > has {
		s.e.fail("there is no animation %d: the sheet has %d", place, has)
	}
	s.e.enter("animation "+strconv.Itoa(place), func() { test(&Animation{s, place}) })
}

// Animation is a row in the list of a sheet.
type Animation struct {
	sheet *Sheet
	place int
}

// Select clicks on it.
func (a *Animation) Select() {
	a.sheet.e.t.Helper()
	a.sheet.Click(cell(strconv.Itoa(a.place), "#"))
}

// Fill types in one of its cells, by the title of the column.
func (a *Animation) Fill(column, text string) {
	a.sheet.e.t.Helper()
	a.sheet.Fill(cell(strconv.Itoa(a.place), column), text)
}
