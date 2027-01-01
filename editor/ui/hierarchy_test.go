package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestMoveAnEntityInTheList(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			e.Entity("Other", func(other *editortest.Entity) {
				square.DropOn(other)
				assert.True(t, square.IsUnder(other))
				assert.Equal(t, api.Vec2{X: 100, Y: 100}, square.Place(), "it stays where it was")

				e.Press("cmd+z")
				assert.False(t, square.IsUnder(other))
				other.DropBefore(square)
				assert.Equal(t, []string{"Other", "Child", "Square"}, e.Game.Entities())
			})
		})
	})
}

func TestChildrenMoveWithTheirParent(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			e.Entity("Child", func(child *editortest.Entity) {
				other.DragTo(api.Vec2{X: 340, Y: 200})
				assert.InDelta(t, 440, child.Place().X, 1)
				assert.Equal(t, api.Vec2{X: 100}, child.Transform().Position, "only its parent has changed")

				child.DragTo(api.Vec2{X: 440, Y: 260})
				assert.InDelta(t, 340, other.Place().X, 1)
				assert.InDelta(t, 60, child.Transform().Position.Y, 1)
			})
		})
	})
}

func TestTwoWithTheSameName(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Choose("Duplicate")
			e.Entity("Square copy", func(twin *editortest.Entity) {
				twin.Field("Name", func(name *editortest.Field) { name.Fill("Square") })
				assert.Equal(t, "Square", twin.Name(), "it is still the same one")
			})
		})
		e.Entities(editortest.Named("Square"), func(twins []*editortest.Entity) {
			require.Len(t, twins, 2)
			twins[1].Field("Speed", func(speed *editortest.Field) { speed.Fill("9") })
			twins[0].Field("Speed", func(speed *editortest.Field) { assert.Equal(t, 2.0, speed.InGame()) })
			twins[1].Field("Speed", func(speed *editortest.Field) { assert.Equal(t, 9.0, speed.InGame()) })
		})
	})
}

func TestDeleteAParent(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Other", func(other *editortest.Entity) {
			e.Entities(editortest.Under(other), func(all []*editortest.Entity) { assert.Len(t, all, 1) })
			other.Choose("Delete")
		})
		assert.Equal(t, []string{"Square"}, e.Game.Entities(), "what moves with it goes too")

		e.Press("cmd+z")
		e.Entity("Other", func(other *editortest.Entity) {
			e.Entity("Child", func(child *editortest.Entity) { assert.True(t, child.IsUnder(other)) })
		})
	})
}

func TestInstancesFollowTheirTemplate(t *testing.T) {
	editortest.Run(t, quarry, func(t *testing.T, e *editortest.Editor) {
		e.Entities(editortest.Named("Rock"), func(rocks []*editortest.Entity) {
			require.Len(t, rocks, 3)
			rocks[0].Field("Steps", func(steps *editortest.Field) { steps.Fill("7") })
		})

		e.Click("Show the project")
		e.DoubleClick("rock")
		e.Entity("Rock", func(rock *editortest.Entity) {
			rock.Field("Steps", func(steps *editortest.Field) { steps.Fill("5") })
			rock.Field("Speed", func(speed *editortest.Field) { speed.Fill("4") })
		})
		e.Press("cmd+s")
		e.Click("Back")

		e.Entities(editortest.Named("Rock"), func(rocks []*editortest.Entity) {
			var steps, speeds []any
			for _, rock := range rocks {
				assert.True(t, rock.Has("Walker"))
				rock.Field("Steps", func(f *editortest.Field) { steps = append(steps, f.InGame()) })
				rock.Field("Speed", func(f *editortest.Field) { speeds = append(speeds, f.InGame()) })
			}
			assert.Equal(t, []any{7, 5, 5}, steps, "the first has its own")
			assert.Equal(t, []any{4.0, 4.0, 4.0}, speeds)
		})
	})
}

func TestSearchForWordsInAnyOrder(t *testing.T) {
	editortest.Run(t, heralded, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Name", func(name *editortest.Field) { name.Fill("Old Red Square") })
		})
		e.Panel("Project", func(list *editortest.Scope) {
			list.Fill("Search the list", "SQ old")
			assert.True(t, list.Sees("Old Red Square"))
			assert.False(t, list.Sees("Herald"))
			list.Fill("Search the list", "old herald")
			assert.False(t, list.Sees("Old Red Square"), "it needs all of them")
			list.Fill("Search the list", "")
		})
		e.Entity("Herald", func(herald *editortest.Entity) {
			herald.Field("Leads", func(leads *editortest.Field) {
				leads.Click()
				e.Dialog("Choose Leads", func(all *editortest.Scope) {
					e.Type("SQ old")
					assert.True(t, all.Sees("Old Red Square"))
					assert.False(t, all.Sees("Rock"))
					e.Press("enter")
				})
				assert.Equal(t, "square", leads.InGame())
			})
		})
	})
}

func TestANewEntityEndsTheSearch(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Fill("Search the list", "chi")
		e.Press("cmd+n")
		assert.Empty(t, e.Value("Search the list"))
		e.Panel("Project", func(list *editortest.Scope) { assert.True(t, list.Sees("Square")) })
	})
}

func TestShortcutsForEntities(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			e.Press("cmd+d")
			e.Entity("Square copy", func(twin *editortest.Entity) { assert.True(t, twin.IsSelected()) })
			e.Press("cmd+z")
			assert.NotContains(t, e.Game.Entities(), "Square copy")
			e.Press("cmd+shift+z")
			assert.Contains(t, e.Game.Entities(), "Square copy")

			square.Select()
			e.Press("shift+cmd+n")
			e.Entities(editortest.Under(square), func(all []*editortest.Entity) { assert.True(t, all[0].IsSelected()) })
		})
	})
}

func TestBackspaceDeletesOnlyInTheList(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) {
				speed.Click()
				e.Press("backspace")
				assert.Equal(t, 2.0, speed.InGame(), "the entity is still there")
				e.Press("escape")
			})
			square.Select()
			e.Press("backspace")
			assert.Equal(t, []string{"Other", "Child"}, e.Game.Entities())
		})
	})
}
