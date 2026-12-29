package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about the list of entities, with those that only the running game has.

// inList runs a test with the list of the open scene.
func inList(t *testing.T, project editortest.Project, test func(t *testing.T, e *editortest.Editor, list *editortest.Scope)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Project", func(list *editortest.Scope) { test(t, e, list) })
	})
}

func TestEntitiesThatOnlyTheGameHasAreReadOnly(t *testing.T) {
	inList(t, yard, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		e.Click("Play")
		e.Game.GoTo("boss")
		assert.True(t, e.Sees("Playing in boss. Stop goes back to main"))
		enemy := e.Make("Enemy", api.Vec2{X: 200, Y: 300})
		e.Click(editortest.At(200, 300))
		assert.True(t, enemy.IsSelected())
		assert.True(t, list.IsDisabled("Delete"), "it cannot be deleted or copied")
		assert.True(t, list.IsDisabled("Duplicate"))
		e.Panel("Inspector", func(inspector *editortest.Scope) {
			assert.True(t, inspector.Sees("200, 300"))
			assert.True(t, inspector.Sees("32, 32"))
			for _, name := range []string{"Position X", "Size X", "Add component", "Remove Panel"} {
				assert.False(t, inspector.Sees(name), name)
			}
			e.Entity("Square", func(square *editortest.Entity) { square.Select() })
			assert.False(t, list.IsDisabled("Delete"))
			assert.Equal(t, "100", inspector.Value("Position X"))
			assert.True(t, inspector.Sees("Add component"))
		})
	})
}

func TestRunningEntitiesAreGrouped(t *testing.T) {
	global := strings.ReplaceAll(yard["scenes/boss.toml"], "oss", "ank")
	inList(t, yard.With("scenes/global.toml", global), func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		assert.Equal(t, []string{"Square", "Other", "global"}, list.Tree(), "everything starts folded")
		e.Make("Coin", api.Vec2{X: 50, Y: 300})
		e.Make("Enemy", api.Vec2{X: 100, Y: 300}, "Hat")
		coin := e.Make("Coin", api.Vec2{X: 200, Y: 300})
		assert.Equal(t, []string{"Square", "Other", "global", "Made by scripts"}, list.Tree())

		e.Click(editortest.At(200, 300))
		assert.True(t, coin.IsSelected())
		open := []string{"Square", "Other", "global", "Made by scripts", "  Coin", "    Coin", "    Coin", "  Enemy"}
		assert.Equal(t, open, list.Tree(), "it shows what is selected")
		e.Make("Coin", api.Vec2{X: 250, Y: 300})
		assert.Equal(t, append(open[:7:7], "    Coin", "  Enemy"), list.Tree(), "it stays that way")

		list.Click("Open or close all")
		assert.Equal(t, []string{"Square", "Other", "global", "Made by scripts"}, list.Tree())
		list.Click("Open or close all")
		assert.Equal(t, []string{
			"Square", "Other", "  Child", "global", "  Bank", "Made by scripts",
			"  Coin", "    Coin", "    Coin", "    Coin", "  Enemy", "    Enemy", "      Hat",
		}, list.Tree())
	})
}

func TestSearchForAnEntity(t *testing.T) {
	inList(t, menus, func(t *testing.T, e *editortest.Editor, list *editortest.Scope) {
		e.Make("Star", api.Vec2{X: 400, Y: 300})
		search := func(text string) {
			list.Click("Search the list")
			e.Press("cmd+a")
			e.Type(text)
		}
		assert.Equal(t, []string{"Menu", "Tower", "Made by scripts"}, list.Tree())
		search("sTAr")
		found := []string{"Menu", "  Buttons", "    Start", "Made by scripts", "  Star", "    Star"}
		assert.Equal(t, found, list.Tree(), "with what they are under")
		e.Game.Log(0, "something new")
		e.Write("assets/new.png", editortest.Image(2, 2))
		assert.Equal(t, found, list.Tree(), "it stays that way")
		search("made")
		assert.Empty(t, list.Tree(), "a group is not an entity")

		// What is not in the list can be selected in the scene.
		search("tower")
		e.Entity("Stop", func(stop *editortest.Entity) {
			e.Click(editortest.At(200, 300))
			assert.True(t, stop.IsSelected())
			assert.Equal(t, []string{"Tower"}, list.Tree())
			assert.False(t, list.IsSelected("Tower"))

			e.Press("cmd+f")
			e.Type("stop")
			assert.Equal(t, []string{"Menu", "  Buttons", "    Stop"}, list.Tree())
			e.Press("escape")
			assert.Empty(t, list.Value("Search the list"))
			assert.Equal(t, []string{"Menu", "  Buttons", "    Start", "    Stop", "Tower", "Made by scripts"}, list.Tree(), "it shows what is selected")
			assert.True(t, list.IsSelected("Stop"))
			assert.True(t, stop.IsSelected())
		})
	})
}

func TestLiveValuesDoNotDisturbTyping(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Position X", func(x *editortest.Field) {
				x.Click()
				e.Press("cmd+a")
				e.Type("25")
				square.GoTo(api.Vec2{X: 6, Y: 10.12345})
				e.Type("0")
				square.GoTo(api.Vec2{X: 7, Y: 10.12345})
				assert.Equal(t, "250", x.Value())
				square.GoTo(api.Vec2{X: 8, Y: 20.98765})
				e.Press("enter")
				assert.Equal(t, api.Vec2{X: 250, Y: 20.98765}, square.Place(), "Y must be the newest, unrounded")

				e.Click("Speed")
				square.GoTo(api.Vec2{X: 9, Y: 20})
				assert.Equal(t, "9", x.Value(), "live again after leaving the field")
				assert.Equal(t, 9.0, square.Place().X)
			})
		})
	})
}
