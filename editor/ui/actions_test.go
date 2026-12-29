package ui

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const nameField = "a/name/5/0"

// newSceneScreen shows view with its square selected.
func newSceneScreen(t *testing.T) *screen {
	t.Helper()
	s := newScreen(t)
	v := view(5)
	v.SceneFile, v.Scripts = "main.toml", []string{"Mover"}
	s.show(v)
	s.m.selected.Set("a")
	s.frame()
	return s
}

// shortcut presses a key with Cmd, or Ctrl on other systems.
func (s *screen) shortcut(key fluidui.Key, shift bool) {
	s.t.Helper()
	s.shortcutWith(key, fluidui.Modifiers{Shift: shift})
}

func (s *screen) shortcutWith(key fluidui.Key, modifiers fluidui.Modifiers) {
	s.t.Helper()
	mac := runtime.GOOS == "darwin"
	modifiers.Meta, modifiers.Control = mac, !mac
	s.ui.KeyDownWithModifiers(key, modifiers)
	s.frame()
}

func TestUndoWhileTypingIsForTheText(t *testing.T) {
	s := newSceneScreen(t)
	s.typeOver(speed, "3")
	s.shortcut(fluidui.KeyZ, false)
	assert.Empty(t, s.r.calls)
	assert.NotEqual(t, "3", s.widget(speed).Text)
}

func TestRename(t *testing.T) {
	s := newSceneScreen(t)
	assert.Equal(t, "Square", s.widget(nameField).Text)
	s.typeOver(nameField, "Box")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	assert.Equal(t, []scene.Edit{scene.Rename{Entity: "a", Name: "Box"}}, s.r.edits)
}

func TestComponents(t *testing.T) {
	s := newSceneScreen(t)
	var choices []string
	for _, option := range s.m.choices.Get() {
		choices = append(choices, option.Value)
	}
	assert.Equal(t, []string{"Anchor", "Area", "Button", "Camera", "Camera3D", "DepthSort", "Facing", "Fixed", "Light", "Menu", "Model", "Music", "Panel", "Projection", "Realtime", "Shading", "Shape", "Sprite", "Stack", "Surroundings", "Text", "Theme", "Tilemap", "Transform3D", "View3D", "Window", "Script: Mover"}, choices)

	s.m.addComponent("Script: Mover")
	s.press("a/0/remove")
	assert.Equal(t, []scene.Edit{
		scene.AddComponent{Entity: "a", Index: 1, Component: scene.ComponentData{Type: "Script", Fields: []api.Field{
			{Name: "Name", Value: api.Value{Kind: api.KindString, String: "Mover"}},
		}}},
		scene.RemoveComponent{Entity: "a", Index: 0},
	}, s.r.edits)
	_, exists := s.ui.Lookup("a/-1/remove")
	assert.False(t, exists, "a transform must stay")
}

func TestWhereADropLands(t *testing.T) {
	// a has b and c; d is after it.
	entities := []session.Entity{{ID: "a"}, {ID: "b", Parent: "a"}, {ID: "c", Parent: "a"}, {ID: "d"}}
	type place struct {
		parent, before string
		ok             bool
	}
	for name, test := range map[string]struct {
		dragged string
		over    string
		at      fluidui.TreeDropPosition
		closed  bool
		want    place
	}{
		"inside":                {"d", "b", fluidui.TreeDropInside, false, place{"b", "", true}},
		"before":                {"d", "c", fluidui.TreeDropBefore, false, place{"a", "c", true}},
		"after":                 {"d", "b", fluidui.TreeDropAfter, false, place{"a", "c", true}},
		"after the last":        {"b", "d", fluidui.TreeDropAfter, false, place{"", "", true}},
		"after an open parent":  {"d", "a", fluidui.TreeDropAfter, false, place{"a", "b", true}},
		"after a closed parent": {"b", "a", fluidui.TreeDropAfter, true, place{"", "d", true}},
		"into itself":           {"a", "a", fluidui.TreeDropInside, false, place{}},
		"into its own child":    {"a", "b", fluidui.TreeDropInside, false, place{}},
		"nowhere":               {"a", "", fluidui.TreeDropAfter, false, place{}},
	} {
		t.Run(name, func(t *testing.T) {
			tree := &entityTree{entities: entities, dragged: test.dragged, unfolded: map[string]bool{"a": !test.closed}}
			var got place
			got.parent, got.before, got.ok = tree.place(fluidui.TreeDrop{ID: test.over, Position: test.at})
			assert.Equal(t, test.want, got)
		})
	}
}

func TestClosingCountsWhatIsBeingTyped(t *testing.T) {
	s := newScreen(t)
	s.show(view(5))
	quits := 0
	s.m.quit = func() { quits++ }
	s.typeOver(speed, "x")
	assert.False(t, s.m.mayLeave())
	s.frame()
	assert.Zero(t, quits, "the text does not fit")

	s.typeOver(speed, "3.5")
	assert.False(t, s.m.mayLeave())
	s.frame()
	assert.Len(t, s.r.edits, 1)
	assert.Equal(t, 1, quits, "nothing says that the edit is unsaved here")
}

func TestKeepingEditsInAConflictGoesOn(t *testing.T) {
	s := newSceneScreen(t)
	s.r.saveError = session.ErrChangedOnDisk
	went := 0
	s.m.askToSave(func() { went++ })
	s.frame()
	s.press("leaving-save")
	assert.True(t, s.m.conflict.Get())
	assert.Zero(t, went)
	s.r.saveError = nil
	s.press("conflict-replace")
	assert.Equal(t, 1, went)

	// A plain save has nothing to go on with.
	s.r.saveError = session.ErrChangedOnDisk
	s.shortcut(fluidui.KeyS, false)
	s.r.saveError = nil
	s.press("conflict-replace")
	assert.Equal(t, 1, went)
}
