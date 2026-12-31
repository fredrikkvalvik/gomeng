package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// Paint is an entry of the table paints, with colors in all places that can have one.
type Paint struct {
	Color script.HexColor
	Edge  script.HexColor
	Worn  []script.HexColor
	Coats []Coat
	Old   string // a color, but the game does not say so
}

type Coat struct{ Shade script.HexColor }

func init() {
	script.RegisterData("paints", func() Paint { return Paint{Color: "#336699"} })
	script.RegisterTool("Dye", func(t *script.Tool, p *Paint) { t.Field(&p.Edge) })
}

var dyed = yard.With("data/paints.toml", `format = 1

[[entry]]
key = "barn"
edge = "#ff0000"
worn = ["#112233", "#445566"]
coats = [{ shade = "#808080" }]
old = "#00ff00"

[[entry]]
key = "wall"
`)

var (
	asRGBA = []string{"Red", "Green", "Blue", "Opacity"}
	asHSLA = []string{"Hue", "Saturation", "Lightness", "Opacity"}
)

// inTint has the Tint of the Square of yard.
func inTint(t *testing.T, tint string, test func(*testing.T, *editortest.Editor, *editortest.Field)) {
	t.Helper()
	project := yard
	if tint != "" {
		project = yard.With("scenes/main.toml", strings.Replace(yard["scenes/main.toml"], "position = [100.0, 100.0]", "position = [100.0, 100.0]\ntint = \""+tint+"\"", 1))
	}
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Tint", func(field *editortest.Field) { test(t, e, field) })
		})
	})
}

func inPaint(t *testing.T, key string, test func(*testing.T, *editortest.Editor, *editortest.Entry)) {
	t.Helper()
	editortest.Run(t, dyed, func(t *testing.T, e *editortest.Editor) {
		e.Table("paints", func(paints *editortest.Table) {
			paints.Entry(key, func(paint *editortest.Entry) { test(t, e, paint) })
		})
	})
}

func TestDragAColor(t *testing.T) {
	inTint(t, "#ff0000", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.PickColor(func(p *editortest.ColorPicker) {
			p.Hold(p.On(editortest.ColorSquare, 1, 0.5), func(drag *editortest.Drag) {
				drag.To(p.On(editortest.ColorSquare, 0, 0))
				assert.Equal(t, "#ffffff", tint.InGame(), "the game follows at once")
				assert.Equal(t, "#ffffff", tint.Value())
				drag.To(p.On(editortest.ColorSquare, 0, 1))
				assert.Equal(t, "#000000", tint.InGame())
				assert.Equal(t, "#000000", p.Value("Color"))
			})
			assert.Equal(t, "#000000", tint.InGame())
			assert.True(t, p.IsOpen())
			e.Press("cmd+z")
			assert.Equal(t, "#ff0000", tint.InGame(), "the whole drag is one step")
			assert.Equal(t, []string{"255", "0", "0", "100"}, p.Numbers(asRGBA...))

			p.Drag(p.On(editortest.OpacityStrip, 1, 0.5), p.On(editortest.OpacityStrip, 0, 0.5))
			assert.Equal(t, "#ff000000", tint.InGame())
		})
	})
}

func TestEscapeWhileDraggingAColor(t *testing.T) {
	for _, from := range []string{"#ff0000", ""} {
		t.Run("from "+from, func(t *testing.T) {
			inTint(t, from, func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
				before := tint.InGame()
				tint.PickColor(func(p *editortest.ColorPicker) {
					p.Hold(p.On(editortest.ColorSquare, 0.5, 0.5), func(drag *editortest.Drag) {
						drag.To(p.On(editortest.ColorSquare, 0, 1))
						assert.Equal(t, "#000000", tint.InGame())
						e.Press("escape")
						assert.Equal(t, before, tint.InGame())
						assert.Equal(t, from, tint.Value())
					})
					assert.Equal(t, before, tint.InGame())
					p.Hold("Red", func(drag *editortest.Drag) {
						drag.To(editortest.Beside("Red", -60, 0))
						assert.NotEqual(t, before, tint.InGame())
						e.Press("escape")
						assert.Equal(t, before, tint.InGame())
					})
					assert.True(t, p.IsOpen())
					e.Press("escape")
					assert.False(t, p.IsOpen())
				})
				assert.Equal(t, "Pick Tint", e.Focus())
				assert.Equal(t, before, tint.InGame())
				e.Close()
				assert.True(t, e.Outside.Quit, "there is nothing to save")
			})
		})
	}
}

func TestTheNumbersOfAColor(t *testing.T) {
	inTint(t, "#336699", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.PickColor(func(p *editortest.ColorPicker) {
			assert.Equal(t, []string{"51", "102", "153", "100"}, p.Numbers(asRGBA...))
			p.Fill("Green", "300")
			assert.Equal(t, "#33ff99", tint.InGame())
			assert.Equal(t, "255", p.Value("Green"))
			p.Fill("Opacity", "50")
			assert.Equal(t, "#33ff9980", tint.InGame())
			p.Drag("Red", editortest.Beside("Red", -200, 0))
			assert.Equal(t, "#00ff9980", tint.InGame())
			e.Press("cmd+z")
			assert.Equal(t, "#33ff9980", tint.InGame())

			p.Choose("Numbers", "HSLA")
			assert.Equal(t, []string{"150", "100", "60", "50"}, p.Numbers(asHSLA...))
			p.Fill("Hue", "0")
			assert.Equal(t, "#ff333380", tint.InGame())
			p.Click("Lightness")
			e.Press("down")
			assert.Equal(t, "59", p.Value("Lightness"))
			assert.Equal(t, "#ff2e2e80", tint.InGame())
		})
	})
}

func TestTheHueOfAGrayStays(t *testing.T) {
	inTint(t, "#336699", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.PickColor(func(p *editortest.ColorPicker) {
			p.Choose("Numbers", "HSLA")
			before := p.Numbers(asHSLA...)
			for _, lightness := range []string{"0", "100"} {
				p.Fill("Lightness", lightness)
				assert.Equal(t, []string{"210", "50", lightness, "100"}, p.Numbers(asHSLA...))
				p.Fill("Lightness", "40")
				assert.Equal(t, before, p.Numbers(asHSLA...))
				assert.Equal(t, "#336699", tint.InGame())
			}
			p.Fill("Saturation", "0")
			assert.Equal(t, "#666666", tint.InGame())
			p.Fill("Hue", "120")
			assert.Equal(t, "#666666", tint.InGame(), "a gray has no hue")
			p.Fill("Saturation", "50")
			assert.Equal(t, "#339933", tint.InGame())

			// The parts that one drags on say the same.
			p.Fill("Color", "#808080")
			p.Click(p.On(editortest.HueStrip, 0, 0.5))
			assert.Equal(t, "0", p.Value("Hue"))
			p.Click(p.On(editortest.ColorSquare, 1, 0))
			assert.Equal(t, "#ff0000", tint.InGame())
		})
	})
}

func TestAColorThatIsNotSet(t *testing.T) {
	inTint(t, "", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.PickColor(func(p *editortest.ColorPicker) {
			assert.Equal(t, "", p.Value("Color"))
			assert.Equal(t, []string{"", "", "", ""}, p.Numbers(asRGBA...))
			p.Click(p.On(editortest.ColorSquare, 0, 0))
			assert.Equal(t, "#ffffff", tint.InGame(), "white is a color too")
			p.Click("None")
			assert.Equal(t, "", tint.InGame())
			assert.Equal(t, "", p.Value("Color"))
			p.Fill("Red", "0")
			assert.Equal(t, "#00ffff", tint.InGame())
		})
	})
}

func TestTypeAColor(t *testing.T) {
	inTint(t, "", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.Fill("#ffcc00")
		assert.Equal(t, "#ffcc00", tint.InGame())
		tint.Fill("red")
		assert.Equal(t, "#ffcc00", tint.InGame())
		assert.True(t, e.Sees("a color must look like"))
		tint.PickColor(func(p *editortest.ColorPicker) {
			p.Fill("Color", "#00ff0080")
			assert.Equal(t, "#00ff0080", tint.InGame())
			assert.Equal(t, []string{"0", "255", "0", "50"}, p.Numbers(asRGBA...))
			p.Fill("Color", "")
			assert.Equal(t, "", tint.InGame())
		})
	})
}

func TestPickAColorWithTheKeyboard(t *testing.T) {
	inTint(t, "#ff0000", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.Click()
		e.Press("shift+tab")
		require.Equal(t, "Pick Tint", e.Focus())
		e.Press("enter")
		assert.Equal(t, editortest.ColorSquare, e.Focus())
		e.Press("end")
		e.Press("shift+left")
		assert.NotEqual(t, "#ff0000", tint.InGame())
		e.Press("cmd+z")
		e.Press("tab")
		assert.Equal(t, editortest.HueStrip, e.Focus())
		e.Press("tab")
		assert.Equal(t, editortest.OpacityStrip, e.Focus())
		e.Press("home")
		assert.Equal(t, "#ff000000", tint.InGame())
		e.Press("tab")
		assert.Equal(t, "Color", e.Focus())
		e.Type("#00ff00")
		e.Press("tab")
		assert.Equal(t, "#00ff00", tint.InGame())
		e.Press("escape")
		assert.Equal(t, "Pick Tint", e.Focus())
	})
}

func TestTheColorPickerCloses(t *testing.T) {
	inTint(t, "#ff0000", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.PickColor(func(p *editortest.ColorPicker) {
			e.Click(editortest.At(300, 200))
			assert.False(t, p.IsOpen())
		})
		assert.Equal(t, "#ff0000", tint.InGame())
		tint.PickColor(func(p *editortest.ColorPicker) {
			e.Write("scenes/main.toml", "format = 1\n")
			assert.False(t, p.IsOpen(), "the entity is gone")
		})
	})
}

func TestTheWayToWriteAColorIsRemembered(t *testing.T) {
	inTint(t, "#ff0000", func(t *testing.T, e *editortest.Editor, tint *editortest.Field) {
		tint.PickColor(func(p *editortest.ColorPicker) {
			p.Choose("Numbers", "HSLA")
			e.Press("escape")
		})
		tint.PickColor(func(p *editortest.ColorPicker) { assert.Equal(t, "HSLA", p.Value("Numbers")) })
		assert.Contains(t, e.Read(".gomeng/editor.local.toml"), `numbers = "hsla"`)
	})
}

func TestTheColorOfAnEntry(t *testing.T) {
	inPaint(t, "wall", func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		wall.Field("Color", func(color *editortest.Field) {
			color.PickColor(func(p *editortest.ColorPicker) {
				assert.Equal(t, []string{"51", "102", "153", "100"}, p.Numbers(asRGBA...), "what a paint starts with")
				p.Fill("Red", "0")
				assert.Equal(t, "#006699", color.InGame())
				p.Click("None")
				assert.Equal(t, "", color.InGame(), "or else it would be what a paint starts with")
			})
			color.Pick("Clear")
			assert.Nil(t, color.InGame())
		})
	})
}

func TestAColorInACell(t *testing.T) {
	inPaint(t, "wall", func(t *testing.T, e *editortest.Editor, wall *editortest.Entry) {
		wall.Cell("Edge", func(edge *editortest.Field) {
			edge.PickColor(func(p *editortest.ColorPicker) {
				p.Hold(p.On(editortest.ColorSquare, 0.5, 0.5), func(drag *editortest.Drag) {
					drag.To(p.On(editortest.ColorSquare, 0, 1))
					assert.Nil(t, edge.InGame(), "the file has it after the drag")
				})
				assert.Equal(t, "#000000", edge.InGame())
				assert.Equal(t, "#000000", edge.Value())
				e.Press("cmd+z")
				assert.Nil(t, edge.InGame())
				assert.True(t, p.IsOpen())
			})
		})
	})
}

func TestAListOfColors(t *testing.T) {
	inPaint(t, "barn", func(t *testing.T, e *editortest.Editor, barn *editortest.Entry) {
		barn.List("Worn", func(worn *editortest.List) {
			assert.Equal(t, []string{"#112233", "#445566"}, worn.Column("Value"))
			worn.Row(2, func(second *editortest.Row) {
				second.Cell("Value", func(color *editortest.Field) {
					color.PickColor(func(p *editortest.ColorPicker) { p.Fill("Red", "0"); e.Press("escape") })
				})
			})
			assert.Equal(t, []script.HexColor{"#112233", "#005566"}, listOf[script.HexColor](t, barn, "Worn"))
		})
		barn.List("Coats", func(coats *editortest.List) {
			coats.Row(1, func(first *editortest.Row) {
				first.Cell("Shade", func(color *editortest.Field) {
					color.PickColor(func(p *editortest.ColorPicker) { p.Click("None"); e.Press("escape") })
				})
			})
			assert.Equal(t, []Coat{{}}, listOf[Coat](t, barn, "Coats"))
		})
	})
}

func TestAColorInATool(t *testing.T) {
	inPaint(t, "barn", func(t *testing.T, e *editortest.Editor, barn *editortest.Entry) {
		barn.Tool("Dye", func(dye *editortest.Tool) {
			dye.Click("Pick Edge")
			e.Panel("Color picker", func(p *editortest.Scope) { p.Fill("Blue", "255") })
			assert.Equal(t, "#ff00ff", barn.InGame("Edge"))
		})
	})
}

// The game does not say that this text is a color, so it is any other text.
func TestAColorInAPlainText(t *testing.T) {
	inPaint(t, "barn", func(t *testing.T, e *editortest.Editor, barn *editortest.Entry) {
		barn.Field("Old", func(old *editortest.Field) {
			assert.False(t, e.Sees("Pick Old"))
			old.Fill("green")
			assert.Equal(t, "green", old.InGame())
		})
	})
}

func TestTheColorsOfAnEffect(t *testing.T) {
	inWorkbench(t, bursting, "effects", "boom", func(t *testing.T, e *editortest.Editor, boom *editortest.Entry) {
		color := func() script.HexColor { return listOf[particles.Part](t, boom, "Parts")[0].Color }
		before := color()
		e.Panel("Part", func(part *editortest.Scope) { part.Click("Pick Color") })
		e.Panel("Color picker", func(p *editortest.Scope) {
			p.Hold(editortest.HueStrip, func(drag *editortest.Drag) {
				drag.To(editortest.Beside(editortest.HueStrip, 30, 0))
				drag.To(editortest.ColorSquare)
			})
			p.Hold(editortest.ColorSquare, func(drag *editortest.Drag) {
				drag.To(editortest.Beside(editortest.ColorSquare, 30, 30))
				assert.NotNil(t, e.Game.Preview().Try, "the preview shows it")
			})
			assert.Nil(t, e.Game.Preview().Try)
		})
		assert.NotEqual(t, before, color())
		e.Press("cmd+z")
		assert.Equal(t, before, color())
	})
}

func TestAColorThatCannotChange(t *testing.T) {
	editortest.Run(t, dyed, func(t *testing.T, e *editortest.Editor) {
		openEntry(e, "paints", "barn")
		e.Table("paints", func(paints *editortest.Table) {
			paints.Entry("barn", func(barn *editortest.Entry) {
				barn.Select()
				e.Panel("Inspector", func(inspector *editortest.Scope) {
					assert.True(t, inspector.IsDisabled("Pick Edge"), "another window has the entry")
					assert.True(t, inspector.Sees("#ff0000"))
				})
				barn.Cell("Edge", func(edge *editortest.Field) {
					edge.DoubleClick()
					assert.False(t, e.Sees("Color picker"))
				})
			})
		})
	})
}

func TestAColorThatChangesInTheFile(t *testing.T) {
	inPaint(t, "barn", func(t *testing.T, e *editortest.Editor, barn *editortest.Entry) {
		barn.Field("Edge", func(edge *editortest.Field) {
			edge.PickColor(func(p *editortest.ColorPicker) {
				e.Write("data/paints.toml", strings.Replace(dyed["data/paints.toml"], "#ff0000", "#0000ff", 1))
				assert.Equal(t, "#0000ff", p.Value("Color"), "it follows the file")
				assert.Equal(t, []string{"0", "0", "255", "100"}, p.Numbers(asRGBA...))
			})
		})
	})
}
