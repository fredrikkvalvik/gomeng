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

func TestTheAnimationOfASprite(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Hero", func(hero *editortest.Entity) {
			hero.Field("Animation", func(animation *editortest.Field) {
				assert.Equal(t, []string{"hero/stand", "hero/walk", "foe/walk"}, e.Choices("Animation"), "those of all sheets")
				animation.Choose("foe/walk")
				assert.Equal(t, "foe/walk", animation.InGame())
				e.Press("cmd+z")
				assert.Equal(t, "hero/walk", animation.InGame())
			})
		})
	})
}

// What refers to an animation follows when it or its sheet gets another name, and neither can
// go before that.
func TestAnAnimationThatIsUsed(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		plays := func(name string) {
			t.Helper()
			e.Press("cmd+s")
			assert.Contains(t, e.Read("scenes/main.toml"), `animation = "`+name+`"`)
		}
		e.Sheet("hero", func(hero *editortest.Sheet) {
			hero.Row(2, func(walk *editortest.Row) { walk.Fill("Name", "run") })
			plays("hero/run")
			e.Press("cmd+z")
			plays("hero/walk") // it was one step
			e.Press("cmd+shift+z")

			hero.Row(2, func(run *editortest.Row) { run.Select() })
			hero.Click("Delete")
			assert.True(t, e.Sees("hero/run cannot go, because it is used here:\nmain, Hero, Sprite, Animation"))
			assert.Equal(t, []string{"stand", "run"}, namesOf(hero.InGame()))
		})
		e.Table("sheets", func(sheets *editortest.Table) {
			sheets.Entry("hero", func(hero *editortest.Entry) {
				hero.Choose("Delete")
				assert.True(t, e.Sees("sheets hero cannot go, because it is used here:\nmain, Hero, Sprite, Animation"))
				hero.Rename("knight")
				e.Dialog("Rename everywhere?", func(question *editortest.Scope) { question.Click("Rename") })
			})
		})
		plays("knight/run")
	})
}
