package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about the window that a game has for its entries: see Gate in
// testprojects_test.go.

// atGate opens the workbench of the gate north.
func atGate(t *testing.T, test func(t *testing.T, e *editortest.Editor, north *editortest.Entry)) {
	t.Helper()
	inWorkbench(t, fenced, "gates", "north", test)
}

func panelSees(e *editortest.Editor, panel, text string) (sees bool) {
	e.Panel(panel, func(p *editortest.Scope) { sees = p.Sees(text) })
	return sees
}

func TestAWorkbenchOfTheGame(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, north *editortest.Entry) {
		assert.True(t, e.Game.Preview().Surface, "it may be empty")
		assert.True(t, panelSees(e, "Sums", "north covers 12"))
		e.Panel("Shape", func(shape *editortest.Scope) { shape.Fill("Wide", "5") })
		assert.Equal(t, 5, north.InGame("Wide"))
		assert.True(t, panelSees(e, "Sums", "north covers 15"), "all panels see it")
		assert.False(t, e.Sees("Inspector"), "the panels of the game have the fields")
		e.Command("Bottom Panel")
		north.Field("High", func(high *editortest.Field) { high.Fill("2") })
		assert.True(t, panelSees(e, "Sums", "north covers 10"), "also from the panel with all fields")

		e.Panel("Shape", func(shape *editortest.Scope) { shape.Click("Double") })
		assert.Equal(t, 10, north.InGame("Wide"))
		assert.Equal(t, 4, north.InGame("High"))
		e.Press("cmd+z")
		assert.Equal(t, []any{5, 2}, []any{north.InGame("Wide"), north.InGame("High")}, "a click is one step")
	})
}

func TestTheToolOfAFieldBesideAWorkbench(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, north *editortest.Entry) {
		e.Panel("Shape", func(shape *editortest.Scope) { shape.Click("Open") })
		e.Drag(editortest.InPreview(1, 0), editortest.InPreview(3, 0))
		assert.Contains(t, e.Read("data/gates.toml"), "wide = 4", "nothing is saved yet")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/gates.toml"), "swing = { far = 3.0 }")

		e.Panel("Shape", func(shape *editortest.Scope) { shape.Fill("Wide", "3") })
		assert.True(t, panelSees(e, "Sums", "north covers 9"))
		e.Drag(editortest.InPreview(3, 0), editortest.InPreview(2, 0))
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/gates.toml"), "swing = { far = 2.0 }", "both are still open")
	})
}

func TestAWorkbenchRemembers(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, north *editortest.Entry) {
		e.Panel("Shape", func(shape *editortest.Scope) { shape.Click("Open") })
		carts := func() int64 {
			remembered := e.Game.Preview().Remembered
			if assert.Len(t, remembered, 1) {
				return remembered[0].Value.Fields[0].Value.Int
			}
			return 0
		}
		assert.Empty(t, e.Game.Preview().Remembered)
		e.Panel("Sums", func(sums *editortest.Scope) {
			sums.Fill("Carts", "4")
			assert.Equal(t, int64(4), carts())
			sums.Choose("Who", "archer")
			sums.Click("Another cart")
			assert.Equal(t, "5", sums.Value("Carts"))
			assert.Equal(t, "archer", sums.Value("Who"))
		})
		assert.Equal(t, int64(5), carts())
		assert.True(t, panelSees(e, "Shape", "Before 5 carts"), "all tools of the entry have the same")
		e.Press("cmd+z")
		e.Press("cmd+s")
		assert.Equal(t, int64(5), carts(), "it is not in the history")
		assert.Equal(t, fenced["data/gates.toml"], e.Read("data/gates.toml"), "or in the data")
	})
}

func TestToolsSeeOtherDataChange(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, north *editortest.Entry) {
		assert.True(t, panelSees(e, "Sums", "north covers 12"))
		var used int
		e.Window("main", func() {
			e.Table("towers", func(towers *editortest.Table) {
				towers.Entry("archer", func(archer *editortest.Entry) {
					archer.Select()
					used = e.Game.ToolsUsed()
					archer.Field("Cost", func(cost *editortest.Field) { cost.Fill("7") })
				})
			})
		})
		assert.Equal(t, used+1, e.Game.ToolsUsed(), "a panel can say something about any data")
	})
}

func TestAMistakeInAPanel(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, north *editortest.Entry) {
		e.Panel("Shape", func(shape *editortest.Scope) { shape.Fill("Wide", "10") })
		assert.True(t, panelSees(e, "Shape", "no hinge can hold that"))
		assert.False(t, panelSees(e, "Shape", "Double"))
		assert.True(t, panelSees(e, "Sums", "north covers 30"), "the rest goes on")
		e.Panel("Sums", func(sums *editortest.Scope) { sums.Click("Make it square") })
		assert.Equal(t, 10, north.InGame("High"))
		e.Panel("Shape", func(shape *editortest.Scope) { shape.Fill("Wide", "2") })
		assert.False(t, panelSees(e, "Shape", "no hinge can hold that"))
	})
}

func TestTypingInOnePanelWhileAnotherChanges(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, north *editortest.Entry) {
		e.Panel("Shape", func(shape *editortest.Scope) { shape.Fill("Wide", "10") })
		e.Command("Bottom Panel")
		north.Field("High", func(high *editortest.Field) { high.Click() })
		e.Press("cmd+a")
		e.Type("7")
		e.Window("main", func() { e.Press("cmd+z") })
		assert.True(t, e.IsTyping())
		e.Press("enter")
		assert.Equal(t, 7, north.InGame("High"))
	})
}

func TestAWorkbenchKeepsItsPanels(t *testing.T) {
	editortest.Run(t, fenced, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "gates", "north")
		e.Workbench("gates", "north", func(*editortest.Entry) {
			e.Panel("Sums", func(sums *editortest.Scope) { sums.Choose("Sums", "Files") })
			e.StretchPanel("Shape", 100)
			e.Close()
		})
		openEntry(e, "gates", "north")
		e.Workbench("gates", "north", func(*editortest.Entry) {
			assert.True(t, panelSees(e, "Files", "Search for a file"))
			assert.False(t, e.Sees("Make it square"))
			e.Panel("Shape", func(shape *editortest.Scope) {
				width, _ := shape.Size()
				assert.InDelta(t, 1180*0.25+100, width, 2)
			})
			e.Command("Reset the Panels")
			assert.True(t, e.Sees("Make it square"))
			e.Command("Bottom Panel")
			e.Panel("Inspector", func(inspector *editortest.Scope) { inspector.Choose("Inspector", "Log") })
			assert.True(t, e.Sees("Clear the log"))
		})
		e.Panel("Inspector", func(*editortest.Scope) {}) // the main window has its own
	})
}

func TestAWorkbenchWithoutAPreview(t *testing.T) {
	inWorkbench(t, flagged, "flags", "hero", func(t *testing.T, e *editortest.Editor, hero *editortest.Entry) {
		assert.False(t, e.Sees("Preview picture"))
		assert.True(t, panelSees(e, "Cloth", "Frame 5"))
		assert.True(t, panelSees(e, "Inspector", "hero 5"))
	})
}
