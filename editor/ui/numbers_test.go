package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// These tests drag numbers in the inspector.

// inSquare has the Square of yard, with another Speed.
func inSquare(t *testing.T, speed string, test func(*testing.T, *editortest.Editor, *editortest.Entity)) {
	t.Helper()
	project := yard.With("scenes/main.toml", strings.Replace(yard["scenes/main.toml"], "Speed = 2.0", "Speed = "+speed, 1))
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { test(t, e, square) })
	})
}

func TestDragANumber(t *testing.T) {
	inSquare(t, "2.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Field("Speed", func(speed *editortest.Field) {
			speed.Hold(func(drag *editortest.Drag) {
				drag.To(speed.By(13))
				assert.Equal(t, 2.2, speed.InGame(), "the game follows at once")
				assert.Equal(t, "2.2", speed.Value())
				drag.To(speed.By(-53))
				assert.Equal(t, 0.88, speed.InGame())
			})
			assert.Equal(t, 0.88, speed.InGame())
			assert.False(t, e.IsTyping(), "so that one can drag it again")

			e.Press("cmd+z")
			assert.Equal(t, 2.0, speed.InGame(), "the whole drag is one step")
			assert.Equal(t, "2", speed.Value())
			e.Press("shift+cmd+z")
			assert.Equal(t, 0.88, speed.InGame())
		})
	})
}

func TestADragFitsTheSizeOfTheNumber(t *testing.T) {
	for _, test := range []struct {
		name, from string
		by         float64
		to         float64
	}{
		{"small", "0.05", 23, 0.06},
		{"no long decimals", "0.1", 203, 0.3},
		{"large", "500.0", 23, 600},
		{"negative", "-50.0", 23, -40},
		{"through zero", "2.0", -203, -2},
		{"zero", "0.0", 23, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			inSquare(t, test.from, func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
				square.Field("Speed", func(speed *editortest.Field) {
					speed.DragBy(test.by)
					assert.Equal(t, test.to, speed.InGame())
				})
			})
		})
	}
}

func TestEscapeWhileDraggingANumber(t *testing.T) {
	inSquare(t, "2.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Field("Speed", func(speed *editortest.Field) {
			speed.Hold(func(drag *editortest.Drag) {
				drag.To(speed.By(53))
				assert.Equal(t, 3.0, speed.InGame())
				e.Press("escape")
				assert.Equal(t, 2.0, speed.InGame())
				drag.To(speed.By(80))
			})
			assert.Equal(t, 2.0, speed.InGame())
			assert.Equal(t, "2", speed.Value())
			assert.False(t, e.IsTyping())
		})
		e.Close()
		assert.True(t, e.Outside.Quit, "there is nothing to save")
	})
}

func TestAClickOnANumberIsForTyping(t *testing.T) {
	inSquare(t, "25.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Field("Speed", func(speed *editortest.Field) {
			e.Click(speed.By(-40)) // in front of the text
			assert.True(t, e.IsTyping())
			e.Press("home")
			e.Type("1")
			e.Press("enter")
			assert.Equal(t, 125.0, speed.InGame())

			speed.DoubleClick()
			e.Type("7")
			assert.Equal(t, "7", speed.Value(), "a double click selects all")
			speed.DragBy(30)
			assert.Equal(t, "7", speed.Value(), "while typing, a drag selects text")
			e.Press("enter")
			assert.Equal(t, 7.0, speed.InGame())
		})
	})
}

func TestTheCaretGoesWhereOneClicks(t *testing.T) {
	inSquare(t, "123456.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Field("Speed", func(speed *editortest.Field) {
			e.Click(speed.By(60)) // behind the text
			e.Type("7")
			e.Press("enter")
			assert.Equal(t, 1234567.0, speed.InGame())
		})
	})
}

func TestDragAWholeNumberInTheInspector(t *testing.T) {
	inSquare(t, "2.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Field("Steps", func(steps *editortest.Field) {
			steps.DragBy(28)
			assert.Equal(t, 3, steps.InGame())
			steps.Fill("200")
			steps.DragBy(13)
			assert.Equal(t, 220, steps.InGame())
		})
	})
}

func TestDragAPartOfAVector(t *testing.T) {
	inSquare(t, "2.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Select()
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			inspector.Hold("Position Y", func(drag *editortest.Drag) {
				drag.To(editortest.Beside("Position Y", 23, 0))
				assert.Equal(t, api.Vec2{X: 100, Y: 120}, square.Place())
				square.GoTo(api.Vec2{X: 30, Y: 120})
				drag.To(editortest.Beside("Position Y", 33, 0))
				assert.Equal(t, api.Vec2{X: 30, Y: 130}, square.Place(), "a drag leaves the others alone")
			})
			e.Press("cmd+z")
			assert.Equal(t, 100.0, square.Place().Y)
		})
	})
}

func TestAPartOfAVectorLeavesWhatTheGameHasMoved(t *testing.T) {
	inSquare(t, "2.0", func(t *testing.T, e *editortest.Editor, square *editortest.Entity) {
		square.Select()
		e.Game.Silent(func() {
			e.Fill("Position Y", "150")
			square.GoTo(api.Vec2{X: 30, Y: 120}) // before it hears of the edit
		})
		assert.Equal(t, api.Vec2{X: 30, Y: 150}, square.Place())
	})
}

func TestAZeroGoesByTheOthersInItsVector(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Child", func(child *editortest.Entity) {
			child.Select() // at 100, 0
			e.Drag("Position Y", editortest.Beside("Position Y", 13, 0))
			assert.Equal(t, api.Vec2{X: 100, Y: 10}, child.Transform().Position)
		})
	})
}

func TestADragStopsAtTheLimits(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Banner", func(banner *editortest.Entity) {
			banner.Select()
			e.Drag("Size X", editortest.Beside("Size X", -300, 0))
			assert.Equal(t, "0", e.Value("Size X"))
			banner.Field("Edge", func(edge *editortest.Field) {
				edge.DragBy(-50)
				assert.Equal(t, 0, edge.InGame())
			})
		})
	})
}

func TestDragTheSizeOfAMap(t *testing.T) {
	editortest.Run(t, painted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Map", func(ground *editortest.Entity) {
			ground.Field("Rows", func(rows *editortest.Field) {
				before := rows.InGame()
				e.Hold("Size X", func(drag *editortest.Drag) {
					drag.To(editortest.Beside("Size X", -200, 0))
					assert.Equal(t, [][]int{{1}, {1}, {1}}, rows.InGame())
					drag.To(editortest.Beside("Size X", -13, 0))
					assert.Equal(t, [][]int{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}, rows.InGame(), "the tiles come back")
				})
				assert.Equal(t, [][]int{{1, 1, 1}, {1, 1, 1}, {1, 1, 1}}, rows.InGame())
				e.Press("cmd+z")
				assert.Equal(t, before, rows.InGame())
			})
		})
	})
}

func TestDragANumberOfAnEntry(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		tried := func() any {
			set, ok := e.Game.Preview().Try.(data.SetField)
			require.True(t, ok, "the preview shows it")
			return set.Value.Float
		}
		reach.Hold(func(drag *editortest.Drag) {
			drag.To(reach.By(53))
			assert.Equal(t, 3.5, tried())
			assert.Equal(t, "3.5", reach.Value())
			assert.Equal(t, 2.5, reach.InGame(), "the game gets it at the end")
		})
		assert.Equal(t, 3.5, reach.InGame())
		assert.Nil(t, e.Game.Preview().Try)
		e.Press("cmd+z")
		assert.Equal(t, 2.5, reach.InGame())

		reach.Hold(func(drag *editortest.Drag) {
			drag.To(reach.By(53))
			e.Press("escape")
			assert.Nil(t, e.Game.Preview().Try)
		})
		assert.Equal(t, 2.5, reach.InGame())
	})
}

func TestDragANumberThatIsNotInTheFile(t *testing.T) {
	inPreview(t, yard, "cannon", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		reach.Hold(func(drag *editortest.Drag) {
			drag.To(reach.By(53))
			e.Press("escape")
		})
		assert.Nil(t, reach.InGame())
		assert.Equal(t, "", reach.Value())
		reach.DragBy(53)
		assert.Equal(t, 4.0, reach.InGame(), "it began with what a tower starts with")
	})
}

func TestDragANumberThatChangesInTheFile(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, reach *editortest.Field) {
		reach.Hold(func(drag *editortest.Drag) {
			drag.To(reach.By(23))
			e.Write("data/towers.toml", strings.Replace(yard["data/towers.toml"], "2.5", "4.0", 1))
			drag.To(reach.By(53))
		})
		assert.Equal(t, 4.0, reach.InGame())
		assert.Equal(t, "4", reach.Value())
	})
}

func TestDragANumberOfABlock(t *testing.T) {
	editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("shot", func(shot *editortest.Entry) {
				shot.Select()
				e.Panel("Inspector", func(inspector *editortest.Scope) {
					inspector.Drag("Seconds", editortest.Beside("Seconds", 53, 0))
					assert.Equal(t, "3", inspector.Value("Seconds"))
				})
				e.Press("cmd+z")
				e.Panel("Inspector", func(inspector *editortest.Scope) {
					assert.Equal(t, "", inspector.Value("Seconds"))
				})
			})
		})
	})
}

func TestASliderBetweenTheLimits(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Guard", func(guard *editortest.Entity) {
			guard.Field("Speed", func(speed *editortest.Field) {
				speed.Fill("4")
				e.Hold("Knob of Speed", func(drag *editortest.Drag) {
					drag.To(editortest.Beside("Knob of Speed", 500, 0))
					assert.Equal(t, 10.0, speed.InGame(), "the game follows at once, to the end")
					drag.To("Knob of Speed")
					assert.InDelta(t, 5, speed.InGame(), 0.1, "it is where the pointer is")
					e.Press("escape")
				})
				assert.Equal(t, 4.0, speed.InGame())
				e.Drag("Knob of Speed", editortest.Beside("Knob of Speed", -500, 0))
				assert.Equal(t, 0.0, speed.InGame())
				e.Press("cmd+z")
				assert.Equal(t, 4.0, speed.InGame(), "a drag is one step")
				speed.Fill("11")
				assert.Equal(t, 4.0, speed.InGame(), "it is more than there can be")
				assert.True(t, e.Sees("Speed must be"))
			})
			assert.False(t, e.Sees("Knob of Sight"), "it has no limits")
		})
	})
}

func TestDragWhatCannotChange(t *testing.T) {
	editortest.Run(t, stacked, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			before := square.Transform().Position
			square.Select()
			was := e.Value("Position X")
			e.Drag("Position X", editortest.Beside("Position X", 40, 0))
			assert.True(t, e.Sees("the Stack of"), "it says why")
			assert.Equal(t, before, square.Transform().Position)
			assert.Equal(t, was, e.Value("Position X"))
		})
	})
}
