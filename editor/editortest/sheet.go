package editortest

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Sheet is a sheet of images that is open, as the list of its animations. The picture next to
// that is "Sheet", see Point.
type Sheet struct {
	*List
	key string
}

// Sheet is a sheet by its key. It is opened first.
func (e *Editor) Sheet(key string, test func(sheet *Sheet)) {
	e.t.Helper()
	e.Table(string(api.SheetTable), func(sheets *Table) {
		sheets.Entry(key, func(sheet *Entry) { sheet.Select() })
	})
	in := e.part("Animations", isPart)
	e.enter("sheet "+key, func() {
		e.t.Helper()
		in.nodes()
		test(&Sheet{&List{in}, key})
	})
}

// InGame returns the animations that the game has.
func (s *Sheet) InGame() (animations []api.Animation) {
	s.e.t.Helper()
	s.e.Game.now(func(r *run) { animations = slices.Clone(r.sheet(api.NewEntryKey(s.key)).Animations) })
	return animations
}
