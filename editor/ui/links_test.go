package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestPlacedTemplatesInTheList(t *testing.T) {
	entities := []session.Entity{
		{ID: "a", Name: "Rock", Template: api.RefTo[api.TemplateRef]("rock")}, {ID: "a.f", Name: "Flag", Parent: "a", Part: true},
		{ID: "c", Name: "On it", Parent: "a"}, {ID: "d", Name: "Other", Template: api.RefTo[api.TemplateRef]("gone"), Broken: true},
		{ID: "e", Name: "Needy", Lacks: true},
	}
	var icons []lucide.Icon
	for _, n := range treeNodes(entities) {
		icons = append(icons, n.Icon)
	}
	assert.Equal(t, []lucide.Icon{lucide.Component, 0, 0, lucide.TriangleAlert, lucide.TriangleAlert}, icons)

	tree := &entityTree{entities: entities, dragged: "d", unfolded: map[string]bool{"a": true}}
	for _, test := range []struct {
		over           string
		at             fluidui.TreeDropPosition
		parent, before api.EntityID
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
			assert.Equal(t, []api.EntityID{test.parent, test.before}, []api.EntityID{parent, before}, "%+v", test)
		}
	}
	assert.True(t, tree.isPart("a.f"))
}
