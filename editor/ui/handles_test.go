package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about dragging the handles of an entity, and the gizmos of its settings.

// zoomTo makes a pixel of the game as large as some points, around a place that stays.
func zoomTo(e *editortest.Editor, scale float64, at editortest.Target) {
	e.Pinch(at, scale/e.Game.Look().Scale)
}

func TestScaleAndTurn(t *testing.T) {
	for name, c := range map[string]struct {
		handle string
		drag   func(*editortest.Handle)
		want   api.Vec2
		turned float64
	}{
		"side":                {"right", by(16, 0), api.Vec2{X: 2, Y: 1}, 0},
		"left side":           {"left", by(-16, 0), api.Vec2{X: 2, Y: 1}, 0},
		"corner":              {"bottom right", by(8, 8), api.Vec2{X: 1.5, Y: 1.5}, 0},
		"it cannot mirror":    {"right", by(-70, 0), api.Vec2{X: 0.01, Y: 1}, 0},
		"turn":                {"turn", turnBy(45, 1.2), one, 45},
		"turn to between":     {"turn", turnBy(20, 1.1), one, 20},
		"far out by degrees":  {"turn", turnBy(38, 1.3), one, 38},
		"on the circle by 5":  {"turn", turnBy(38, 1), one, 40},
		"closer by 15":        {"turn", turnBy(38, 0.6), one, 45},
		"in the middle by 90": {"turn", turnBy(38, 0.2), one, 0},
		"to the left":         {"turn", turnBy(-100, 1), one, -100},
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
				zoomTo(e, 2, editortest.At(100, 100))
				e.Entity("Square", func(square *editortest.Entity) {
					before := square.Transform()
					square.Handle(c.handle, c.drag)
					now := square.Transform()
					assert.Equal(t, c.want, now.Scale)
					assert.Equal(t, c.turned, now.Rotation)
					assert.Equal(t, before.Position, now.Position)
					if c.want != one || c.turned != 0 {
						e.Press("cmd+z")
						assert.Equal(t, before, square.Transform(), "it was one edit")
					}
				})
			})
		})
	}
}

// fromGuard is a place in guarded, in units from the guard.
func fromGuard(at [2]float64) editortest.Target { return editortest.At(96+16*at[0], 80+16*at[1]) }

func vec2(x, y float64) api.Value {
	return api.Value{Kind: api.KindList, List: []api.Value{{Kind: api.KindFloat, Float: x}, {Kind: api.KindFloat, Float: y}}}
}

var one = api.Vec2{X: 1, Y: 1}

func by(right, down float64) func(*editortest.Handle) {
	return func(h *editortest.Handle) { h.DragBy(api.Vec3{X: right, Y: down}) }
}

func turnBy(degrees, away float64) func(*editortest.Handle) {
	return func(h *editortest.Handle) { h.TurnBy(degrees, away) }
}

func TestStretchASize(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(300, 200))
		e.Entity("Banner", func(banner *editortest.Entity) {
			banner.Handles("Interface.Panel")
			banner.Field("Size", func(size *editortest.Field) {
				banner.Handle("right", by(5, 1.5))
				assert.Equal(t, vec2(42, 32), size.InGame(), "it grows on both sides")
				banner.Handle("top left", by(-5, 5))
				assert.Equal(t, vec2(52, 22), size.InGame())
			})
			assert.Equal(t, one, banner.Transform().Scale)
		})
	})
}

func TestStretchTheSizeOfAnImage(t *testing.T) {
	asImage := strings.Replace(guarded["scenes/main.toml"], "size = [32.0, 32.0]", "size = [0.0, 0.0]\nimage = \"assets/box.png\"", 1)
	editortest.Run(t, guarded.With("scenes/main.toml", asImage), func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(300, 200))
		e.Entity("Banner", func(banner *editortest.Entity) {
			banner.Handles("Interface.Panel")
			banner.Field("Size", func(size *editortest.Field) {
				banner.Handle("bottom", by(0, 5))
				assert.Equal(t, vec2(0, 42), size.InGame(), "the other side still follows the image")
			})
		})
	})
}

func TestGizmosOfSettings(t *testing.T) {
	for name, c := range map[string]struct {
		field    string
		start    string
		from, to [2]float64 // from the guard, in units
		want     any
	}{
		"radius":                 {"Sight", "2.0", [2]float64{2, 0}, [2]float64{3, 0}, 3.0},
		"radius anywhere":        {"Sight", "2.0", [2]float64{0, -2}, [2]float64{0, -1}, 1.0},
		"radius is rounded":      {"Sight", "2.0", [2]float64{2, 0}, [2]float64{2.353, 0}, 2.35},
		"a grab beside the line": {"Sight", "2.0", [2]float64{1.9, 0}, [2]float64{2.9, 0}, 3.0},
		"radius has an end":      {"Sight", "2.0", [2]float64{0.125, 2}, [2]float64{0.125, 0}, 0.12},
		"side of a box":          {"Reach", "[2.0, 1.5]", [2]float64{-2, 0.3}, [2]float64{-3, 1.2}, vec2(3, 1.5)},
		"corner of a box":        {"Reach", "[2.0, 1.5]", [2]float64{2, 1.5}, [2]float64{3, 0.5}, vec2(3, 0.5)},
		"point":                  {"Home", "[1.5, 0.0]", [2]float64{1.5, 0}, [2]float64{0.5, 2}, vec2(0.5, 2)},
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, guardWith(c.field, c.start), func(t *testing.T, e *editortest.Editor) {
				zoomTo(e, 2, editortest.At(96, 80))
				e.Entity("Guard", func(guard *editortest.Entity) {
					guard.Handles("Guard")
					guard.Field(c.field, func(field *editortest.Field) {
						before, stands := field.InGame(), guard.Transform()
						e.Hold(fromGuard(c.from), func(drag *editortest.Drag) {
							drag.To(fromGuard(c.to))
							assert.Equal(t, c.want, field.InGame(), "it shows while the user drags")
						})
						assert.Equal(t, c.want, field.InGame())
						assert.Equal(t, stands, guard.Transform())
						e.Press("cmd+z")
						assert.Equal(t, before, field.InGame(), "it was one edit")
					})
				})
			})
		})
	}
}

func TestEscapeWhileDraggingAGizmo(t *testing.T) {
	editortest.Run(t, guardWith("Sight", "2.0"), func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(96, 80))
		e.Entity("Guard", func(guard *editortest.Entity) {
			guard.Handles("Guard")
			guard.Field("Sight", func(sight *editortest.Field) {
				e.Hold(fromGuard([2]float64{2, 0}), func(drag *editortest.Drag) {
					drag.To(fromGuard([2]float64{3, 0}))
					assert.Equal(t, 3.0, sight.InGame())
					e.Press("escape")
					assert.Equal(t, 2.0, sight.InGame())
				})
				assert.Equal(t, 2.0, sight.InGame())
			})
		})
		e.Close()
		assert.True(t, e.Outside.Quit, "there is no edit to save")
	})
}

func TestMoveIn3D(t *testing.T) {
	for name, c := range map[string]struct {
		handle string
		by     api.Vec3
		want   api.Vec3
	}{
		"over the ground": {"move", api.Vec3{X: 2, Z: -3}, api.Vec3{X: 4, Z: -2}},
		"along X":         {"along X", api.Vec3{X: 3}, api.Vec3{X: 5, Z: 1}},
		"back along X":    {"along X", api.Vec3{X: -1.5}, api.Vec3{X: 0.5, Z: 1}},
		"along Y":         {"along Y", api.Vec3{Y: 2}, api.Vec3{X: 2, Y: 2, Z: 1}},
		"along Z":         {"along Z", api.Vec3{Z: 2}, api.Vec3{X: 2, Z: 3}},
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
				eye := *e.Game.Eye()
				e.Entity("Ball", func(ball *editortest.Entity) {
					ball.Handle(c.handle, func(h *editortest.Handle) {
						h.Hold(func(drag *editortest.Drag) {
							drag.To(h.At(c.by))
							assert.Equal(t, c.want, ball.Place3D(), "it shows while the user drags")
						})
					})
					assert.Equal(t, c.want, ball.Place3D())
					assert.Equal(t, eye, *e.Game.Eye(), "the view stays")
					e.Press("cmd+z")
					assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D(), "it was one edit")
				})
			})
		})
	}
}

// What the pointer does beside the axis of an arrow does not count.
func TestAnArrowOnlyMovesAlongItsAxis(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Ball", func(ball *editortest.Entity) {
			ball.Handle("along X", by(1, 1))
			assert.NotEqual(t, 2.0, ball.Place3D().X)
			assert.Equal(t, 0.0, ball.Place3D().Y)
			assert.Equal(t, 1.0, ball.Place3D().Z)
		})
	})
}

func TestTurnIn3D(t *testing.T) {
	for name, c := range map[string]struct{ degrees, away, want float64 }{
		"to the left":   {90, 1, 90},
		"to the right":  {-90, 1, -90},
		"on the ring":   {38, 1, 40},
		"inside it":     {38, 0.6, 45},
		"in the middle": {50, 0.3, 90},
		"outside":       {38, 1.5, 38},
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
				e.Entity("Ball", func(ball *editortest.Entity) {
					ball.Handle("turn", turnBy(c.degrees, c.away))
					assert.Equal(t, api.Vec3{Y: c.want}, ball.Transform3D().Rotation)
					assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D())
				})
			})
		})
	}
}

func TestHandlesIn3DLeaveTheViewAlone(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		eye := *e.Game.Eye()
		e.Entity("Ball", func(ball *editortest.Entity) {
			ball.Handle("move", func(move *editortest.Handle) {
				move.Hold(func(drag *editortest.Drag) {
					drag.To(move.At(api.Vec3{X: 2}))
					e.Pinch(editortest.InWorld(0, 0, 0), 2)
					assert.Equal(t, eye, *e.Game.Eye(), "what is dragged would jump")
					e.Press("escape")
					assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D())
				})
			})
			assert.Equal(t, api.Vec3{X: 2, Z: 1}, ball.Place3D())
			e.Close()
			assert.True(t, e.Outside.Quit, "there is no edit to save")
		})
	})
}

func TestArrowKeysIn3D(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Ball", func(ball *editortest.Entity) {
			e.Click(editortest.InWorld(2, 0, 1))
			press := func(key string, x, z float64) {
				t.Helper()
				e.Press(key)
				assert.Equal(t, api.Vec3{X: x, Z: z}, ball.Place3D(), key)
			}
			press("right", 2.1, 1)
			press("up", 2.1, 0.9)
			press("shift+left", 1.1, 0.9)

			// From the right side, X leads to the user.
			ground := editortest.InWorld(-3, 0, 0)
			e.Drag(ground, editortest.Beside(ground, -150, 0))
			assert.InDelta(t, 90, e.Game.Eye().Turn, 1e-9)
			e.Click("Ball")
			eye := *e.Game.Eye()
			e.Click(editortest.InWorld(1.1, 0, 0.9))
			press("right", 1.1, 0.8)
			press("up", 1, 0.8)
			assert.Equal(t, eye, *e.Game.Eye())
		})
	})
}

func TestStretchIn3D(t *testing.T) {
	for name, c := range map[string]struct {
		handle string
		by     api.Vec3
		want   api.Vec3
	}{
		"a side goes one way":            {"right", api.Vec3{X: 0.5}, api.Vec3{X: 1.5, Y: 1, Z: 1}},
		"up":                             {"top", api.Vec3{Y: 2}, api.Vec3{X: 1, Y: 2, Z: 1}},
		"a corner keeps the proportions": {"top right front", api.Vec3{X: 1, Y: 2, Z: 1}, api.Vec3{X: 2, Y: 2, Z: 2}},
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, modelled, func(t *testing.T, e *editortest.Editor) {
				e.Entity("Statue", func(statue *editortest.Entity) {
					statue.Handle(c.handle, func(h *editortest.Handle) { h.DragBy(c.by) })
					assert.Equal(t, c.want, statue.Transform3D().Scale)
				})
			})
		})
	}
}

func TestStretchingIn3DHasAnEnd(t *testing.T) {
	editortest.Run(t, modelled, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Statue", func(statue *editortest.Entity) {
			statue.Handle("bottom", func(h *editortest.Handle) {
				assert.False(t, h.IsThere(), "the lower side is where the entity is")
			})
			statue.Handle("top right front", func(h *editortest.Handle) {
				assert.True(t, h.IsThere())
				h.DragBy(api.Vec3{X: -1.5, Y: -3, Z: -1.5})
			})
			scale := statue.Transform3D().Scale
			for _, v := range []float64{scale.X, scale.Y, scale.Z} {
				assert.Positive(t, v, "it cannot be mirrored or vanish")
			}
		})
	})
}

func TestAShapeChangesItsSize(t *testing.T) {
	editortest.Run(t, modelled, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Block", func(block *editortest.Entity) {
			block.Field("Form", func(form *editortest.Field) { form.Choose("box") })
			block.Handle("move", func(h *editortest.Handle) { assert.False(t, h.IsThere()) })
			block.Field("Size", func(size *editortest.Field) {
				block.Handle("right", func(h *editortest.Handle) { h.DragBy(api.Vec3{X: 0.5}) })
				assert.Equal(t, vec3(3, 1, 1), size.InGame(), "it grows on both sides")
				assert.Equal(t, api.Vec3{X: 1, Y: 1, Z: 1}, block.Transform3D().Scale)

				block.Handles("3D.Transform3D")
				block.Handle("right", func(h *editortest.Handle) { h.DragBy(api.Vec3{X: 1.5}) })
				assert.Equal(t, vec3(3, 1, 1), size.InGame())
				assert.Equal(t, api.Vec3{X: 2, Y: 1, Z: 1}, block.Transform3D().Scale)
			})
		})
	})
}

func vec3(x, y, z float64) api.Value {
	v := vec2(x, y)
	v.List = append(v.List, api.Value{Kind: api.KindFloat, Float: z})
	return v
}

func TestWhichHandles(t *testing.T) {
	component := func(text string) string { return "\n[[entity.component]]\n" + text }
	for name, c := range map[string]struct {
		project       editortest.Project
		entity        string
		component     string
		scales, turns bool
	}{
		"a sprite":            {yard, "Square", "", true, true},
		"what has no size":    {yard, "Square", "2D.Sprite", false, false},
		"a panel":             {guarded, "Banner", "", true, true},
		"the size of a panel": {guarded, "Banner", "Interface.Panel", true, false},
		"a map":               {painted, "Map", "", false, false},
		"a camera":            {withMain(guarded, component("type = \"Camera\"\n")), "Banner", "", false, false},
		"a panel with that":   {withMain(guarded, component("type = \"Camera\"\n")), "Banner", "Interface.Panel", true, false},
		"only a camera":       {withMain(yard, component("type = \"Camera\"\n")), "Child", "", false, false},
		"nothing to see":      {guarded, "Camp", "", false, false},
		"in a stack":          {stacked, "Square", "", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, c.project, func(t *testing.T, e *editortest.Editor) {
				e.Entity(c.entity, func(entity *editortest.Entity) {
					entity.Select()
					e.Press("f")
					e.Pinch("Scene", 0.4) // for what is around it
					if c.component != "" {
						entity.Handles(c.component)
					}
					before := entity.Transform()
					for handle, want := range map[string]bool{"right": c.scales, "bottom right": c.scales, "turn": c.turns} {
						entity.Handle(handle, func(h *editortest.Handle) { assert.Equal(t, want, h.IsThere(), handle) })
					}
					assert.Equal(t, before, entity.Transform())
				})
			})
		})
	}
}

// withMain adds something to the end of the scene, which is in the last entity.
func withMain(project editortest.Project, text string) editortest.Project {
	return project.With("scenes/main.toml", project["scenes/main.toml"]+text)
}

// Both sizes are in the same place.
func TestOneComponentHasHandles(t *testing.T) {
	area := "\n[[entity.component]]\ntype = \"Area\"\nsize = [32.0, 32.0]\n"
	editortest.Run(t, withMain(guarded, area), func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(300, 200))
		e.Entity("Banner", func(banner *editortest.Entity) {
			banner.Handles("General.Area")
			banner.Handle("right", by(5, 0))
			banner.Handles("Interface.Panel")
			banner.Handle("left", by(-10, 0))
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("scenes/main.toml"), "type = \"Panel\"\nsize = [52.0, 32.0]")
		assert.Contains(t, e.Read("scenes/main.toml"), "type = \"Area\"\nsize = [42.0, 32.0]")
	})
}

// sizes says if the handles of the Banner in guarded change the size of its Panel.
func sizes(banner *editortest.Entity) (are bool) {
	banner.Handle("right", func(h *editortest.Handle) {
		before := banner.Transform().Scale
		h.DragBy(api.Vec3{X: 5})
		are = banner.Transform().Scale == before
	})
	return are
}

func TestOpenOrCloseAllComponents(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			assert.False(t, inspector.Sees("Open or close all"), "there is nothing to fold")
		})
		zoomTo(e, 2, editortest.At(300, 200))
		e.Entity("Banner", func(banner *editortest.Entity) {
			assert.False(t, sizes(banner), "the transform has the handles at first")
			e.Panel("Inspector", func(inspector *editortest.Scope) {
				inspector.Click("Fold Interface.Panel")
				inspector.Click("Open or close all")
				assert.True(t, inspector.Sees("Unfold Transform"), "one is open, so all close")
				assert.True(t, inspector.Sees("Unfold Interface.Panel"))
				inspector.Click("Open or close all")
				assert.True(t, inspector.Sees("Fold Transform"))
				assert.True(t, inspector.Sees("Fold Interface.Panel"))
			})
			assert.False(t, sizes(banner), "it still has them")
		})
	})
}

func TestTheArrowOfAComponentOnlyFolds(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(300, 200))
		e.Entity("Banner", func(banner *editortest.Entity) {
			assert.False(t, sizes(banner), "the transform has the handles at first")
			e.Click("Fold Interface.Panel")
			assert.False(t, e.Sees("Fold Interface.Panel"), "the first click folds it")
			assert.False(t, sizes(banner), "the transform still has the handles")
			e.Click("Unfold Interface.Panel")
			assert.True(t, e.Sees("Fold Interface.Panel"))
			assert.False(t, sizes(banner))
		})
	})
}

func TestWhoGetsTheHandles(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(300, 200))
		e.Entity("Banner", func(banner *editortest.Entity) {
			assert.False(t, sizes(banner), "the transform has them at first")
			banner.Field("Edge", func(edge *editortest.Field) { edge.Click() })
			assert.True(t, sizes(banner), "a field gives them to its component")
			assert.True(t, e.Sees("Edge"))
			e.Press("cmd+z")
			assert.True(t, sizes(banner), "an undo leaves them there")
			e.Press("escape")
			assert.False(t, sizes(banner))
			assert.True(t, banner.IsSelected())

			banner.Handles("Interface.Panel")
			assert.True(t, e.Sees("Edge"), "the click that gives it the handles folds nothing")
			assert.True(t, sizes(banner))
			banner.Field("Position X", func(x *editortest.Field) { x.Click() })
			assert.False(t, sizes(banner))

			banner.Handles("Interface.Panel")
			e.Click("Camp")
			banner.Select()
			assert.False(t, sizes(banner), "it is a new selection")

			banner.Handles("Interface.Panel")
			e.Click("Remove Interface.Panel")
			e.Press("cmd+z")
			assert.False(t, sizes(banner), "it was gone")
		})
	})
}

func TestEscapeGivesTheHandlesBackFirst(t *testing.T) {
	editortest.Run(t, guarded, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Banner", func(banner *editortest.Entity) {
			banner.Handles("Interface.Panel")
			e.Click("Banner")
			e.Press("escape")
			assert.True(t, e.Sees("Camp"), "the list still shows the scene")
			e.Press("escape")
			assert.False(t, e.Sees("Camp"))
		})
	})
}

// It is inside the entity, so it is turned and stretched with that.
func TestASizeAroundAnotherField(t *testing.T) {
	editortest.Run(t, stored, func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 3, editortest.At(100, 100))
		e.Entity("Crate", func(crate *editortest.Entity) {
			crate.Field("Size", func(size *editortest.Field) {
				crate.Field("Offset", func(offset *editortest.Field) {
					below := editortest.At(100, 142)
					e.Drag(below, editortest.Beside(below, 0, 30))
					assert.Equal(t, vec2(20, 20), size.InGame(), "it only shows where it is")

					crate.Handles("ui_test.Lid")
					e.Drag(below, editortest.Beside(below, 0, 30))
					assert.Equal(t, vec2(30, 20), size.InGame(), "it grows on both sides")
					e.Press("cmd+z")
					assert.Equal(t, vec2(20, 20), size.InGame())
					middle := editortest.At(100, 120)
					e.Drag(middle, editortest.Beside(middle, 0, 30))
					assert.Equal(t, vec2(15, 0), offset.InGame())
				})
			})
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, crate.Place())
		})
	})
}

func TestHandlesWhilePlaying(t *testing.T) {
	editortest.Run(t, guardWith("Sight", "2.0"), func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(96, 80))
		e.Click("Play")
		e.Entity("Guard", func(guard *editortest.Entity) {
			for _, name := range []string{"right", "turn"} {
				guard.Handle(name, func(h *editortest.Handle) { assert.False(t, h.IsThere(), "scripts decide that") })
			}
			guard.Handles("Guard")
			guard.Field("Sight", func(sight *editortest.Field) {
				e.Hold(fromGuard([2]float64{2, 0}), func(drag *editortest.Drag) {
					guard.GoTo(api.Vec2{X: 7, Y: 5})
					drag.To(fromGuard([2]float64{4, 0}))
					assert.Equal(t, 3.0, sight.InGame(), "the entity has moved away under the pointer")
				})
			})
		})
	})
}

func TestTinyThingsHaveNoHandles(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			for _, c := range []struct {
				scale         float64
				side, corners bool
			}{{2, true, true}, {1, false, true}, {0.4, false, false}} {
				zoomTo(e, c.scale, editortest.At(100, 100))
				square.Handle("right", func(h *editortest.Handle) { assert.Equal(t, c.side, h.IsThere(), c.scale) })
				square.Handle("top left", func(h *editortest.Handle) { assert.Equal(t, c.corners, h.IsThere(), c.scale) })
			}
		})
	})
}

func TestClickThroughAGizmo(t *testing.T) {
	// The banner is 14.8 units away from the guard.
	editortest.Run(t, guardWith("Sight", "14.8"), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Guard", func(guard *editortest.Entity) {
			guard.Handles("Guard")
			on := editortest.At(300, 200)
			e.Hold(on, func(drag *editortest.Drag) {
				assert.True(t, guard.IsSelected(), "it can still become a drag")
				drag.To(editortest.Beside(on, 1, 0))
			})
			assert.False(t, guard.IsSelected())
		})
		e.Entity("Banner", func(banner *editortest.Entity) {
			assert.True(t, banner.IsSelected())
			assert.Equal(t, api.Vec2{X: 300, Y: 200}, banner.Place())
		})
	})
}

// The picture is still of the entity before.
func TestNoGizmosOfAnotherEntity(t *testing.T) {
	editortest.Run(t, guardWith("Sight", "2.0"), func(t *testing.T, e *editortest.Editor) {
		zoomTo(e, 2, editortest.At(96, 80))
		e.Entity("Guard", func(guard *editortest.Entity) {
			guard.Handles("Guard")
			guard.Field("Sight", func(sight *editortest.Field) {
				e.Game.Silent(func() {
					e.Click("Banner")
					e.Drag(fromGuard([2]float64{2, 0}), fromGuard([2]float64{3, 0}))
				})
				assert.Equal(t, 2.0, sight.InGame())
			})
		})
	})
}

// Seen from the side, a small step of the pointer would be a large one on the ground.
func TestHandlesThatWouldJump(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		ground := editortest.InWorld(-2, 0, 0)
		e.Drag(ground, editortest.Beside(ground, 75, -62.5))
		require.InDelta(t, 0, e.Game.Eye().Turn, 1e-9)
		require.InDelta(t, 0, e.Game.Eye().Tilt, 1e-9)
		e.Entity("Ball", func(ball *editortest.Entity) {
			for name, want := range map[string]bool{"along X": true, "along Y": true, "along Z": false, "move": false, "turn": false} {
				ball.Handle(name, func(h *editortest.Handle) { assert.Equal(t, want, h.IsThere(), name) })
			}
		})
	})
}

// Something 2D that moves with a 3D entity has the handles of 2D, on its plane.
func TestFlatThingsIn3D(t *testing.T) {
	editortest.Run(t, signposted, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Sign", func(sign *editortest.Entity) {
			sign.Handle("move", func(h *editortest.Handle) { h.DragBy(api.Vec3{X: 2, Y: -1}) })
			assert.Equal(t, api.Vec2{X: 2, Y: -1}, sign.Transform().Position)
			sign.Handle("turn", func(h *editortest.Handle) { h.TurnBy(90, 1) })
			assert.InDelta(t, 90, sign.Transform().Rotation, 15)
			e.Click(editortest.InWorld(2, 1, 0))
			assert.True(t, sign.IsSelected())
			e.Press("right")
			assert.Equal(t, api.Vec2{X: 2.01, Y: -1}, sign.Transform().Position)
		})
	})
}
