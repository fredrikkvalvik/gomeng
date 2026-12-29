package ui

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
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
