package ui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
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
