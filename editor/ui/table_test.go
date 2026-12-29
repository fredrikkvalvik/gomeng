package ui

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const cellEditor = gridID + "::cell-editor"

func (s *screen) shown(id string) bool {
	s.t.Helper()
	for ; id != ""; id = s.widget(id).Parent {
		if s.widget(id).Hidden {
			return false
		}
	}
	return true
}

// cells returns the texts of a row of the open table.
func (s *screen) cells(row int) []string { return s.m.data.grid.Visible()[row].Cells }

// editCell opens a cell of the open table, as a double click does.
func (s *screen) editCell(entry, column string) {
	s.t.Helper()
	require.NoError(s.t, s.m.data.grid.EditCell(entry, column))
	s.frame()
}

// typeInCell does so too, replaces the text and presses Enter.
func (s *screen) typeInCell(entry, column, text string) {
	s.t.Helper()
	s.editCell(entry, column)
	s.typeOver(cellEditor, text)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
}

func TestOpeningATable(t *testing.T) {
	s := newScreen(t)
	s.show(towersView())
	s.m.selected.Set("a")
	s.frame()

	s.m.panel.askedFor.Space = image.Pt(100, 100) // as if the scene had been painted
	s.r.space = image.Pt(100, 100)
	s.m.visit(session.Place{Table: "towers"})
	s.frame()
	assert.True(t, s.shown("table-pane"))
	assert.Zero(t, s.r.space, "nobody sees the pictures of the game")
	assert.Equal(t, "archer", s.m.data.grid.Selected(), "one is selected, so that there is a form")
	assert.Equal(t, []string{"archer", "Archer", "2", "2.5", "yes", "shoots", "wall", "fast, wood", "1, 2", "2 levels"}, s.cells(0))
	assert.Equal(t, []string{"wall", "", "", "", "", "", "", "", "", ""}, s.cells(1))
	assert.True(t, s.widget(gridID+"::footer").Hidden)

	s.press("back")
	assert.False(t, s.shown("table-pane"))
	s.m.openTable("cards")
	s.frame()
	assert.Equal(t, "Read-only: cards.toml cannot be read", s.widget("table-read-only").Text)
	assert.Error(t, s.m.data.grid.EditCell("shot", "Title"))
	s.m.tree.choose("a")
	s.frame()
	assert.False(t, s.shown("table-pane"), "choosing an entity shows the scene, also the one that is selected")
}

func TestEditingCells(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.typeInCell("archer", "Range", "4")
	s.typeInCell("archer", "Title", "Bow")
	s.typeInCell("wall", "Tags", "stone, wide")
	s.editCell("archer", "Damage")
	s.typeOver(cellEditor, "") // selects it all
	s.ui.KeyDown(fluidui.KeyBackspace, false)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	s.editCell("archer", "Rare")
	s.editCell("wall", "Rare")
	s.typeInCell("archer", "key", "bow")
	assert.Equal(t, []data.Edit{
		setTower("archer", "Range", float(4)),
		setTower("archer", "Title", text("Bow")),
		setTower("wall", "Tags", list(text("stone"), text("wide"))),
		setTower("archer", "Damage", api.Value{}),
		setTower("archer", "Rare", turned(false)),
		setTower("wall", "Rare", turned(true)),
	}, s.r.data)
	assert.Equal(t, []string{"rename towers archer bow"}, s.r.calls)
	assert.Error(t, s.m.data.grid.EditCell("archer", "Size"), "that is for the form")
}

func TestACellThatNobodyChanged(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	for _, column := range []string{"Range", "Title", "Tags", "key", "Does"} {
		for _, entry := range []string{"archer", "wall"} {
			s.editCell(entry, column)
			require.NoError(t, s.ui.Focus(projectListID))
			s.frame()
		}
	}
	assert.Empty(t, s.r.data)
	assert.Empty(t, s.r.calls)
}

func TestARefusedEditLeavesTheCell(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.typeInCell("archer", "Range", "far")
	assert.Contains(t, s.m.problem.Get(), "Range must be a number")
	assert.True(t, s.m.data.typing(), "the text stays, to repair it")
	s.shortcut(fluidui.KeyS, false)
	assert.Empty(t, s.r.calls, "nothing is saved while a text does not fit")
	require.NoError(t, s.ui.Focus(cellEditor))
	s.ui.KeyDown(fluidui.KeyEscape, false)
	s.frame()

	s.r.dataError = errors.New("the game says no")
	s.typeInCell("archer", "Range", "4")
	assert.Contains(t, s.m.problem.Get(), "the game says no")
	assert.Equal(t, "2.5", s.cells(0)[3])
}

func TestChoosingInACell(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.editCell("archer", "Next")
	assert.True(t, s.ui.SelectOpen(cellEditor), "one double click is enough")
	s.ui.KeyDown(fluidui.KeyUp, false)
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.Equal(t, []data.Edit{setTower("archer", "Next", text("archer"))}, s.r.data)
	assert.False(t, s.m.data.typing())
}

func TestSavingCountsTheCellBeingEdited(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.editCell("archer", "Range")
	s.typeOver(cellEditor, "4")
	s.shortcut(fluidui.KeyZ, false)
	assert.Empty(t, s.r.calls, "undo is for the text")
	s.typeOver(cellEditor, "5")
	s.shortcut(fluidui.KeyS, false)
	assert.Equal(t, []data.Edit{setTower("archer", "Range", float(5))}, s.r.data)
	assert.Equal(t, []string{"save false"}, s.r.calls)
}

func TestActionsAreForEntriesWhileATableIsOpen(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.shortcut(fluidui.KeyD, false)
	assert.Equal(t, "archer-2", s.m.entry.Get())
	s.shortcut(fluidui.KeyN, true) // an entry has no children
	s.shortcut(fluidui.KeyN, false)
	assert.Equal(t, "new", s.m.entry.Get())
	assert.Equal(t, []string{"duplicate in towers archer false", "add to towers"}, s.r.calls)
	s.r.calls = nil

	s.m.entry.Set("archer")
	s.frame()
	s.press("table-up") // it is the first one
	s.press("table-down")
	require.NoError(t, s.ui.Focus(s.m.data.rowsID()))
	s.ui.KeyDown(fluidui.KeyBackspace, false)
	assert.Equal(t, []data.Edit{
		data.Move{Table: "towers", Key: "archer", To: 1},
		data.Remove{Table: "towers", Key: "archer"},
	}, s.r.data)
	assert.Equal(t, "wall", s.m.entry.Get(), "the next one is selected")
	assert.Empty(t, s.r.edits, "the selected entity stays")

	s.m.data.grid.SetSort("Range", false)
	s.m.moveEntry(-1)
	assert.Len(t, s.r.data, 2)
	assert.Contains(t, s.m.problem.Get(), "sorted by Range")

	s.m.act("rename")
	s.frame()
	_, column, _ := s.m.data.grid.Editing()
	assert.Equal(t, keyColumn, column)
}

func TestSortingCountsStartingValues(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.m.data.grid.SetSort("Range", true)
	assert.Equal(t, "wall", s.cells(0)[0], "3 is what it starts with")
}

func TestUndoShowsWhatItChanged(t *testing.T) {
	s := newScreen(t)
	s.show(towersView())
	s.r.travelled = session.Place{Table: "towers", Key: "wall"}
	s.shortcut(fluidui.KeyZ, false)
	assert.True(t, s.shown("table-pane"))
	assert.Equal(t, "wall", s.m.data.grid.Selected())
	s.r.travelled = session.Place{}
	s.shortcut(fluidui.KeyZ, true)
	assert.False(t, s.shown("table-pane"))
}

func TestTheMenusOfATable(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	enabled := func() (ids []string) {
		for _, o := range s.m.entryMenu() {
			if !o.Disabled {
				ids = append(ids, o.Value)
			}
		}
		return ids
	}
	assert.Equal(t, []string{"add", "duplicate", "delete", "rename", "move-up", "move-down"}, enabled())
	s.m.entry.Set("")
	assert.Equal(t, []string{"add"}, enabled())
	s.m.openTable("cards")
	assert.Empty(t, enabled())
}

func TestColumnsKeepTheirOrder(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.m.data.keepOrder([]fluidui.DataGridColumnLayout{{ID: "Title", Width: 200}, {ID: keyColumn, Width: 50}})
	layout := s.m.data.grid.ColumnLayout()
	assert.Equal(t, keyColumn, layout[0].ID)
	assert.Equal(t, "Title", layout[1].ID)
	assert.Greater(t, layout[1].Width, layout[0].Width)
}

func TestAnotherTypeMakesAnotherGrid(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	v := towersView()
	v.Tables[1].Fields = []api.FieldShape{{Name: "Price", Shape: api.Shape{Kind: api.KindInt}}}
	s.show(v)
	assert.Len(t, s.cells(0), 2)
	s.typeInCell("archer", "Price", "3")
	assert.Equal(t, []data.Edit{setTower("archer", "Price", number(3))}, s.r.data)

	v.Tables = v.Tables[:1] // the file and its type are gone
	s.show(v)
	assert.False(t, s.shown("table-pane"))
}

// Programs such as a screen reader can ask what is in the window at any time.
func TestAGridCanBeReadBeforeItsFirstLayout(t *testing.T) {
	s := newScreen(t)
	s.show(towersView())
	s.m.openTable("towers")
	for i := 0; s.m.data.grid == nil; i++ {
		require.Less(t, i, 5, "the grid never came")
		require.NoError(t, s.ui.Layout(fluidui.Rect{W: 800, H: 600}))
		s.ui.Flush()
		s.ui.Update(16 * time.Millisecond)
	}
	assert.NotPanics(t, func() { s.ui.AccessibilityTree() })
}

func TestCellsWithProblems(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	v := towersView()
	v.Tables[1].Problems = []data.Problem{
		{Table: "towers", Key: "archer", Path: []string{"Levels", "item 1", "Cost"}},
		{Table: "towers", Key: "wall", Text: "there is no field Color"},
	}
	s.show(v)
	assert.True(t, s.m.data.hasProblem("archer", "Levels"))
	assert.False(t, s.m.data.hasProblem("archer", keyColumn))
	assert.True(t, s.m.data.hasProblem("wall", keyColumn), "no cell has it")
	assert.False(t, s.m.data.hasProblem("wall", "Levels"))
}

func TestAnotherTableForgetsWhatWasWrong(t *testing.T) {
	s := newTableScreen(t, "towers", "archer")
	s.m.report(errors.New("it is used"))
	s.m.openTable("towers")
	assert.Equal(t, "it is used", s.m.mistake.Get())
	s.m.openTable("cards")
	assert.Empty(t, s.m.mistake.Get())
	s.m.report(errors.New("it is used"))
	s.m.closeTable()
	assert.Empty(t, s.m.mistake.Get())
}

func TestTheEntityButtonsStayForEntities(t *testing.T) {
	s := newScreen(t)
	s.show(towersView())
	s.m.selected.Set("a")
	s.m.panels.choose(bottomPanel, tableViews+"towers")
	s.frame()
	s.m.panels.tables["towers"].pick("archer")
	s.frame()
	s.press("delete")
	assert.Equal(t, []scene.Edit{scene.RemoveEntity{Entity: "a"}}, s.r.edits)
	assert.Empty(t, s.r.data)
}
