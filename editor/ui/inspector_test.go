package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestChangeAField(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Fill("3")
				assert.Equal(t, 3.0, speed.InGame())

				e.Press("cmd+z")
				assert.Equal(t, 2.0, speed.InGame())
				assert.Equal(t, "2", speed.Value())
			})
		})
	})
}

func TestTextThatIsNotANumber(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Fill("fast")
				assert.True(t, e.Sees("Speed must be a number"))
				assert.Equal(t, 2.0, speed.InGame())
				assert.Equal(t, "2", speed.Value())
			})
		})
	})
}

func TestEscapeWhileTyping(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Type("77")
				e.Press("escape")
				assert.Equal(t, "2", speed.Value())
				assert.Equal(t, 2.0, speed.InGame())
			})
		})
	})
}

func TestAnEditThatTheGameRefuses(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				e.Game.Refuse("no running here")
				speed.Fill("3")
				assert.True(t, e.Sees("no running here"))
				assert.Equal(t, "2", speed.Value())
			})
		})
	})
}

func TestPickAnImage(t *testing.T) {
	editortest.Run(t, yard.With("assets/step.wav", ""), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			other.Field("Image", func(image *editortest.Field) {
				image.Click()
				e.Dialog("Choose Image", func(files *editortest.Scope) {
					assert.False(t, files.Sees("step.wav"), "it is not an image")
					files.Click("rocks")
					files.Click("grey.png")
				})
				assert.Equal(t, "assets/rocks/grey.png", image.InGame())

				image.Click()
				e.Dialog("Choose Image", func(files *editortest.Scope) {
					assert.True(t, files.Sees("grey.png"), "it begins where the file is")
					files.Click("None")
				})
				assert.Equal(t, "", image.InGame())
			})
		})
	})
}

func TestShowTheSelectedEntity(t *testing.T) {
	scene := strings.Replace(yard["scenes/main.toml"], "[100.0, 100.0]", "[100.0, 10.12345]", 1)
	editortest.Run(t, yard.With("scenes/main.toml", scene), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) { square.Select() })
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			assert.Equal(t, "100", inspector.Value("Position X"))
			assert.Equal(t, "10.123", inspector.Value("Position Y"))
			assert.Equal(t, "2", inspector.Value("Speed"))
			assert.Equal(t, "off", inspector.Value("Loud"))

			e.Entity("Child", func(child *editortest.Entity) { child.Select() })
			assert.Equal(t, "100", inspector.Value("Position X"), "it counts from its parent")
			assert.False(t, inspector.Sees("Speed"))
		})
	})
}

func TestAnEditCountsWhenLeavingTheField(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Press("cmd+a")
				e.Type("3.5")
				assert.Equal(t, 2.0, speed.InGame(), "half a number must not reach the game")
				square.Field("Loud", func(loud *editortest.Field) {
					loud.Click()
					assert.Equal(t, 3.5, speed.InGame())
					assert.Equal(t, true, loud.InGame())
				})
			})
		})
	})
}

func TestVisitingAFieldChangesNothing(t *testing.T) {
	scene := strings.Replace(yard["scenes/main.toml"], "[100.0, 100.0]", "[100.0, 10.12345]", 1)
	editortest.Run(t, yard.With("scenes/main.toml", scene), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Click("Position Y") // it shows a rounded number
			e.Click("Speed")
			assert.Equal(t, 10.12345, square.Transform().Position.Y)
		})
		e.Close()
		assert.True(t, e.Outside.Quit, "there is nothing to save")
	})
}

func TestUndoWhileTypingIsForTheText(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Steps", func(steps *editortest.Field) { steps.Fill("7") })
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Press("cmd+a")
				e.Type("3")
				e.Press("cmd+z")
				assert.NotEqual(t, "3", speed.Value())
			})
			square.Field("Steps", func(steps *editortest.Field) { assert.Equal(t, 7, steps.InGame()) })
		})
	})
}

func TestTypeAName(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Name", func(name *editortest.Field) {
				assert.Equal(t, "Square", name.Value())
				name.Fill("Box")
			})
			assert.Equal(t, "Box", square.Name())
		})
		e.Panel("Project", func(list *editortest.Scope) { assert.True(t, list.Sees("Box")) })
	})
}

func TestTabGoesToTheNextField(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Click("Position X")
			e.Press("cmd+a")
			e.Type("7")
			for _, next := range []string{"Position Y", "Rotation", "Scale X", "Scale Y", "Layer", "Hidden", "Pick Tint", "Tint"} {
				e.Press("tab")
				assert.Equal(t, next, e.Focus())
			}
			assert.Equal(t, api.Vec2{X: 7, Y: 100}, square.Transform().Position)

			for range 3 {
				e.Press("shift+tab")
			}
			assert.Equal(t, "Layer", e.Focus())
			e.Type("4")
			assert.Equal(t, "4", e.Value("Layer"), "what was there is selected, so typing replaces it")
		})
	})
}

func TestArrowKeysChangeNumbers(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				for _, press := range []struct {
					keys string
					want float64
				}{{"up", 3}, {"shift+up", 13}, {"down", 12}} {
					e.Press(press.keys)
					assert.Equal(t, press.want, speed.InGame(), press.keys)
				}
				assert.Equal(t, "12", speed.Value())
			})
		})
	})
}

func TestAWrongTextIsForgottenWhenTheUserGoesOn(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			wrong := func() bool { return e.Sees("Speed must be a number") }
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Type("abc")
				e.Press("tab")
				assert.True(t, wrong(), "leaving the field shows it")
				speed.Click()
				assert.False(t, wrong())
				e.Type("abc")
				e.Press("enter")
				assert.True(t, wrong())
				speed.Click()
				assert.False(t, wrong())
			})
		})
	})
}

func TestArrowKeysAtTheLimits(t *testing.T) {
	for _, test := range []struct {
		field, from, keys string
		want              float64
	}{
		{"Speed", "9.5", "up", 10},
		{"Speed", "0.5", "down", 0},
		{"Speed", "3.0", "shift+up", 10},
		{"Speed", "12.0", "down", 10}, // from before there were limits
		{"Speed", "-4.0", "up", 0},
		{"Luck", "0.7", "up", 0.8},
		{"Luck", "0.7", "down", 0.6},
		{"Luck", "0.95", "up", 1},
	} {
		t.Run(test.field+" "+test.from+" "+test.keys, func(t *testing.T) {
			editortest.Run(t, guardWith(test.field, test.from), func(t *testing.T, e *editortest.Editor) {
				e.Entity("Guard", func(guard *editortest.Entity) {
					guard.Field(test.field, func(field *editortest.Field) {
						field.Click()
						e.Press(test.keys)
						assert.Equal(t, test.want, field.InGame())
					})
				})
			})
		})
	}
}

func TestFoldAComponent(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Click("Script: Walker")
			assert.True(t, e.Sees("Speed"), "the first click gives it the handles")
			e.Click("Script: Walker")
			assert.False(t, e.Sees("Speed"))
			e.Fill("Position X", "120")
			assert.False(t, e.Sees("Speed"), "new values must not unfold it")
			e.Click("Script: Walker")
			assert.Equal(t, "2", e.Value("Speed"))
		})
	})
}

func TestProblemsGoAwayWhenSolved(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Game.Rebuild("scripts/walker.go:3: syntax error")
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Fill("fast")
				assert.True(t, e.Sees("Speed must be a number"))
				assert.True(t, e.Sees("syntax error"), "both show")
				e.Game.Rebuild("")
				assert.False(t, e.Sees("syntax error"))
			})
		})
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("3") })
		})
		assert.False(t, e.Sees("must be a number"))
	})
}

func TestAddAndRemoveComponents(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			other.Select()
			e.Choose("Add component", "Walker")
			assert.Equal(t, []string{"Sprite", "Walker"}, other.Components())
			e.Click("Remove 2D.Sprite")
			assert.Equal(t, []string{"Walker"}, other.Components())
			assert.False(t, e.Sees("Remove Transform"), "that must stay")
		})
	})
}

func TestFieldsThatTakeSomeWordsHaveAMenu(t *testing.T) {
	editortest.Run(t, stacked, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Shelf", func(shelf *editortest.Entity) {
			shelf.Select()
			for _, component := range []string{"Text", "Anchor"} {
				e.Choose("Add component", component)
			}
			for _, c := range []struct {
				field, choice string
				all           []string
			}{
				{"Direction", "row", api.Direction("").Choices()},
				{"Side", "bottom right", api.Side("").Choices()},
			} {
				shelf.Field(c.field, func(field *editortest.Field) {
					e.Panel("Inspector", func(form *editortest.Scope) { assert.Equal(t, c.all, form.Choices(c.field)) })
					field.Choose(c.choice)
					assert.Equal(t, c.choice, field.InGame())
				})
			}
			e.Click("Remove Interface.Stack") // or there are two fields called Align
			shelf.Field("Align", func(align *editortest.Field) {
				align.Choose("right")
				assert.Equal(t, "right", align.InGame())
			})
		})
	})
}

func TestComponentsThatNeedAPlaceIn3D(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Add entity")
		e.Entity("Entity", func(entity *editortest.Entity) {
			e.Choose("Add component", "Shape")
			assert.Equal(t, []string{"Transform3D", "Shape"}, entity.Components(), "it needs a place there")
			e.Fill("Position Z", "-3")
			assert.Equal(t, api.Vec3{Z: -3}, entity.Place3D())
		})
	})
}

func TestTheInspectorKeepsItsRows(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		remade := func(does func()) (count int) {
			e.Panel("Inspector", func(inspector *editortest.Scope) { count = inspector.Remade(does) })
			return count
		}
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Click("Play")
			assert.Zero(t, remade(func() { square.GoTo(api.Vec2{X: 101, Y: 100}) }), "another live value")
			assert.Zero(t, remade(func() { square.GoTo(api.Vec2{X: 101, Y: 100}) }), "the same one")
			assert.Zero(t, remade(func() { e.Fill("Speed", "4") }), "an edit")
			assert.NotZero(t, remade(func() { e.Click("Other") }), "it has other rows")
		})
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("archer", func(archer *editortest.Entry) {
				archer.Select()
				assert.Zero(t, remade(func() { fill(archer, "Cost", "4") }), "an edit of data")
			})
		})
	})
}

func TestThePanelsOfAWorkbenchKeepTheirRows(t *testing.T) {
	atGate(t, func(t *testing.T, e *editortest.Editor, _ *editortest.Entry) {
		assert.Zero(t, e.Remade(func() {
			e.Panel("Shape", func(shape *editortest.Scope) { shape.Fill("Wide", "5") })
		}))
	})
}
