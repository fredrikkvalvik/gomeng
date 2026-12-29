package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func namesOf(animations []api.Animation) (names []string) {
	for _, a := range animations {
		names = append(names, a.Name)
	}
	return names
}

func TestTheAnimationsOfASheet(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(*editortest.Table) { assert.False(t, e.Sees("Animations")) })
		e.Sheet("hero", func(hero *editortest.Sheet) {
			assert.Equal(t, []string{"1", "2"}, hero.Column("#"))
			assert.Equal(t, []string{"stand", "walk"}, hero.Column("Name"))
			assert.Equal(t, []string{"", "4"}, hero.Column("First"))
			assert.Equal(t, []string{"", "8"}, hero.Column("Rate"))
		})
		e.Click("Back")
		assert.False(t, e.Sees("Animations"))
	})
}

func TestChangeAnimations(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		e.Sheet("hero", func(hero *editortest.Sheet) {
			hero.Row(1, func(stand *editortest.Row) { stand.Fill("Name", "idle") })
			hero.Click("Add")
			assert.Equal(t, []string{"idle", "walk", "new"}, namesOf(hero.InGame()))
			hero.Row(1, func(idle *editortest.Row) { idle.Select() })
			hero.Click("Duplicate")
			assert.Equal(t, []string{"idle", "idle", "walk", "new"}, namesOf(hero.InGame()))
			hero.Click("Move down")
			assert.Equal(t, []string{"idle", "walk", "idle", "new"}, namesOf(hero.InGame()))
			hero.Row(3, func(idle *editortest.Row) { idle.Select() })
			e.Press("backspace")
			assert.Equal(t, []string{"idle", "walk", "new"}, namesOf(hero.InGame()))
			assert.True(t, e.Sees("hero"), "the sheet is still there")
		})
	})
}

func TestDeleteTheLastAnimation(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		e.Sheet("foe", func(foe *editortest.Sheet) {
			foe.Click("Delete")
			assert.Empty(t, foe.InGame())
			assert.True(t, foe.IsDisabled("Delete"))
		})
		e.Table("sheets", func(sheets *editortest.Table) {
			sheets.Entry("foe", func(foe *editortest.Entry) { assert.Nil(t, foe.InGame("Animations"), "the file does not have it") })
		})
	})
}

func TestDragOverFrames(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		// The sheet is shown twice as large, with its corner at 82, 22.
		frame := func(n int) editortest.Target {
			return editortest.Point("Sheet", 122+80*float64(n%4), 62+80*float64(n/4))
		}
		e.Sheet("hero", func(hero *editortest.Sheet) {
			walk := func() (first, frames int) { a := hero.InGame()[1]; return a.First, a.Frames }
			is := func(wantFirst, wantFrames int, why string) {
				t.Helper()
				first, frames := walk()
				assert.Equal(t, []int{wantFirst, wantFrames}, []int{first, frames}, why)
			}
			hero.Row(2, func(row *editortest.Row) { row.Select() })
			e.Drag(frame(6), frame(5))
			is(5, 2, "also backwards")
			e.Press("cmd+z")
			is(4, 4, "it was one edit")
			e.Hold(frame(5), func(drag *editortest.Drag) {
				drag.To(editortest.Point("Sheet", 20, 142))
				drag.To(frame(4))
			})
			is(4, 2, "beside the sheet there is nothing")
			e.Click(frame(0))
			is(0, 1, "a click is for one frame")

			e.Hold(frame(1), func(drag *editortest.Drag) {
				drag.To(frame(6))
				e.Press("escape")
			})
			is(0, 1, "Escape ends a drag")
			e.Click(editortest.Point("Sheet", 20, 62))
			is(0, 1, "a click beside it")
		})
		e.Sheet("box", func(box *editortest.Sheet) {
			e.Click(frame(0))
			assert.True(t, e.Sees("add an animation first"))
			assert.Empty(t, box.InGame())
		})
	})
}

func TestTheSheetOfASprite(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Hero", func(hero *editortest.Entity) {
			now := func(field string) (v any) {
				hero.Field(field, func(f *editortest.Field) { v = f.InGame() })
				return v
			}
			hero.Select()
			assert.Equal(t, []string{"hero", "foe", "box"}, e.Choices("Sheet")[1:])
			assert.Equal(t, []string{"stand", "walk"}, e.Choices("Animation")[1:])

			e.Choose("Sheet", "foe")
			assert.Equal(t, "walk", now("Animation"), "it has a walk too")
			e.Choose("Sheet", "box")
			assert.Equal(t, "", now("Animation"))
			e.Press("cmd+z")
			assert.Equal(t, []any{"foe", "walk"}, []any{now("Sheet"), now("Animation")}, "the two were one edit")
		})
	})
}
