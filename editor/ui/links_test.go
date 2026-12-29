package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// placedRock is a view of a rock with a flag from a template, and something on it that is
// the scene's own. The rock is selected.
func placedRock(own ...scene.OwnField) session.View {
	return session.View{
		Phase: session.Running, SceneFile: "main.toml",
		Entities: []session.Entity{
			{ID: "a", Name: "Rock", Template: "rock"}, {ID: "a.f", Name: "Flag", Parent: "a", Part: true},
			{ID: "c", Name: "On it", Parent: "a"}, {ID: "d", Name: "Other"},
		},
		Selected: &protocol.EntityState{ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{{Type: "Text", Fields: []api.Field{{Name: "Text", Value: api.Value{Kind: api.KindString, String: "hi"}}}}}},
		Link:     &session.Link{Template: "rock", Top: "a", Own: own},
	}
}

func (s *screen) hasShown(id string) bool {
	_, ok := s.ui.Lookup(id)
	if !ok {
		return false
	}
	bounds, ok := s.ui.Bounds(id)
	return ok && bounds.W > 0
}

func TestPlacedTemplatesInTheList(t *testing.T) {
	s := newScreen(t)
	view := placedRock()
	view.Entities[3].Template, view.Entities[3].Broken = "gone", true
	nodes := treeNodes(view.Entities)
	assert.Equal(t, []lucide.Icon{lucide.Component, 0, 0, lucide.TriangleAlert}, []lucide.Icon{nodes[0].Icon, nodes[1].Icon, nodes[2].Icon, nodes[3].Icon})

	s.m.show(placedRock())
	s.frame()
	tree := s.m.tree
	tree.dragged, tree.unfolded["a"] = "d", true
	for _, test := range []struct {
		over           string
		at             fluidui.TreeDropPosition
		parent, before string
		ok             bool
	}{
		{"a", fluidui.TreeDropInside, "a", "", true},
		{"a", fluidui.TreeDropAfter, "a", "c", true},
		{"a.f", fluidui.TreeDropInside, "a.f", "", false},
		{"a.f", fluidui.TreeDropBefore, "a", "c", true},
		{"a.f", fluidui.TreeDropAfter, "a", "c", true},
		{"c", fluidui.TreeDropBefore, "a", "c", true},
	} {
		parent, before, ok := tree.place(fluidui.TreeDrop{ID: test.over, Position: test.at})
		assert.Equal(t, test.ok, ok, "%+v", test)
		if ok {
			assert.Equal(t, []string{test.parent, test.before}, []string{parent, before}, "%+v", test)
		}
	}
	assert.True(t, tree.isPart("a.f"))
}
