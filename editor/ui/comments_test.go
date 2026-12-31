package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about what the editor says about fields: the comments in the code.

// saying returns a project whose code has comments for some types of these tests.
func saying(project editortest.Project, types string) editortest.Project {
	return project.With("scripts/said.go", "package scripts\n\n"+types)
}

const walkerSays = `type Walker struct {
	Speed float64 // steps in a second
	Steps int
	// Sight is how far he sees,
	// in units.
	//nolint:unused
	Sight  float64
	Builds script.Ref[Tower] // what he makes
	Fade   script.Curve      // how he goes away
}
`

func TestAComment(t *testing.T) {
	editortest.Run(t, saying(yard, walkerSays), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			for name, want := range map[string]string{
				"Speed": "steps in a second", "Steps": "", "Sight": "Sight is how far he sees, in units.",
				"Builds": "what he makes", "Fade": "how he goes away",
			} {
				square.Field(name, func(field *editortest.Field) { assert.Equal(t, want, field.Comment(), name) })
			}
			square.Component("Walker", func(walker *editortest.Scope) {
				assert.Equal(t, "steps in a second", walker.Description("Speed"), "a screen reader says it too")
				assert.Empty(t, walker.Description("Steps"))
				assert.Empty(t, walker.Tooltip("Speed"), "it is for the name, not for the control")
			})
			e.Write("scripts/said.go", "package scripts\n\ntype Walker struct {\n\tSpeed float64 // now something else\n}\n")
			e.Game.Reload("")
			square.Field("Speed", func(speed *editortest.Field) { assert.Equal(t, "now something else", speed.Comment()) })
			square.Field("Sight", func(sight *editortest.Field) { assert.Empty(t, sight.Comment()) })
		})
	})
}

func TestTheMouseOnANameWithAComment(t *testing.T) {
	card(t, saying(deck, "type Card struct {\n\tCopies int // how many there are\n}\n"), "shot", func(t *testing.T, e *editortest.Editor, _ *editortest.Scope, shot *editortest.Entry) {
		shot.Field("Title", func(title *editortest.Field) { title.Click() })
		assert.True(t, e.IsTyping())
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			inspector.Click(editortest.Label("Copies"))
			assert.False(t, e.IsTyping(), "a click there ends typing, as it does beside a name")
			assert.Empty(t, e.Focus())
			inspector.RightClick(editortest.Label("Copies"))
		})
		e.Click("Clear")
		assert.Nil(t, shot.InGame("Copies"), "it has the menu of the field")
	})
}

func TestCommentsInData(t *testing.T) {
	says := `type Card struct {
	Levels  []Level // what it gets better at
	Effects []Effect // what it does
	Size    script.Vec2 // of the picture
}

type Level struct{
	Damage int // in points
	Wait int
}

type Push struct {
	Far int // in steps
}
`
	card(t, saying(deck, says), "shot", func(t *testing.T, e *editortest.Editor, _ *editortest.Scope, shot *editortest.Entry) {
		for name, want := range map[string]string{"Effects": "what it does", "Size": "of the picture", "Far": "in steps"} {
			shot.Field(name, func(field *editortest.Field) { assert.Equal(t, want, field.Comment(), name) })
		}
		shot.List("Levels", func(levels *editortest.List) {
			assert.Equal(t, "what it gets better at", levels.Tooltip(editortest.Label("Levels")))
			assert.Equal(t, "in points", levels.Tooltip(editortest.Label("Damage")))
			assert.Empty(t, levels.Tooltip(editortest.Label("Wait")))
			assert.Equal(t, []string{"1", "2"}, levels.Column("Damage"))
			levels.Click(editortest.Label("Damage"))
			levels.Click(editortest.Label("Damage"))
			assert.Equal(t, []string{"2", "1"}, levels.Column("Damage"), "a click on the title still sorts")
		})
	})
}

func TestTheTitleOfAColumnCanBeDragged(t *testing.T) {
	editortest.Run(t, saying(yard, "type Tower struct {\n\tCost int // in coins\n\tRange float64 // in tiles\n}\n"), func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			before, columns := towers.Width("Cost"), towers.Columns()
			assert.Equal(t, "in coins", towers.Tooltip(editortest.Label("Cost")))
			edge := editortest.Beside(editortest.Label("Cost"), before/2, 0)
			towers.Drag(edge, editortest.Beside(edge, 30, 0))
			assert.InDelta(t, before+30, towers.Width("Cost"), 1)
			assert.Equal(t, "in tiles", towers.Tooltip(editortest.Label("Range")), "it moved along")
			towers.Drag(editortest.Label("Cost"), editortest.Label("Range"))
			assert.Equal(t, columns, towers.Columns(), "columns keep their order")
		})
	})
}

func TestCommentsOfTools(t *testing.T) {
	says := `type Gate struct {
	Wide, High int // in metres
	Swing Swing // how it opens
}

type traffic struct {
	Carts int // that pass in an hour
}
`
	inWorkbench(t, saying(fenced, says), "gates", "north", func(t *testing.T, e *editortest.Editor, _ *editortest.Entry) {
		e.Panel("Shape", func(shape *editortest.Scope) {
			assert.Equal(t, "in metres", shape.Tooltip(editortest.Label("Wide")))
			assert.Equal(t, "how it opens", shape.Tooltip(editortest.Label("Swing")), "it has a tool instead of its value")
		})
		e.Panel("Sums", func(sums *editortest.Scope) {
			assert.Equal(t, "that pass in an hour", sums.Tooltip(editortest.Label("Carts")))
			assert.Empty(t, sums.Tooltip(editortest.Label("Who")))
		})
	})
}

func TestCommentsOfComponents(t *testing.T) {
	editortest.Run(t, saying(afloat, "type Buoy struct {\n\tWeight float64 // in kilos\n}\n"), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Boat", func(boat *editortest.Entity) {
			boat.Field("Weight", func(weight *editortest.Field) { assert.Equal(t, "in kilos", weight.Comment(), "of a package") })
			boat.Field("Rotation", func(rotation *editortest.Field) { assert.Contains(t, rotation.Comment(), "degrees", "of the engine") })
			boat.Field("Name", func(name *editortest.Field) { assert.Empty(t, name.Comment(), "it is no field in the code") })
		})
	})
}

func TestWhatAComponentIsFor(t *testing.T) {
	says := "// Walker goes for a walk.\ntype Walker struct{}\n\ntype (\n\t// Buoy keeps things afloat.\n\tBuoy struct{}\n)\n"
	editortest.Run(t, saying(yard, says), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			assert.Equal(t, "Walker goes for a walk.", e.Tooltip("Script: Walker"))
			assert.Equal(t, "Walker goes for a walk.", e.Description("Script: Walker"), "a screen reader says it too")
			assert.Contains(t, e.Tooltip("2D.Sprite"), "Sprite shows an image", "of the engine")
			assert.Contains(t, e.Tooltip("Transform"), "where the entity is")
			e.Choose("Add component", "ui_test.Buoy")
			assert.Equal(t, "Buoy keeps things afloat.", e.Tooltip("ui_test.Buoy"), "of a package")
			e.Write("scripts/said.go", "package scripts\n\n// Walker runs now.\ntype Walker struct{}\n")
			e.Game.Reload("")
			assert.Equal(t, "Walker runs now.", e.Tooltip("Script: Walker"))
			assert.Empty(t, e.Tooltip("ui_test.Buoy"), "the code says nothing any more")
		})
	})
}

func TestCommentsOfTheSettings(t *testing.T) {
	inProject(t, yard, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		list.Click("Game settings")
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			assert.Contains(t, inspector.Tooltip(editortest.Label("Unit Pixels")), "pixels")
		})
	})
}
