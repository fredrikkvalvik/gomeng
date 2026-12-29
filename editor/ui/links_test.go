package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestOwnValuesHaveAMark(t *testing.T) {
	s := newScreen(t)
	s.m.show(placedRock())
	s.frame()
	key := func(component, field string, kind rowKind) string {
		return "a/" + component + "/" + field + "/" + string(rune('0'+int(kind))) + "/follow"
	}
	layer := key("-1", "Layer", intRow)
	assert.False(t, s.hasShown(layer))
	_, there := s.ui.Lookup(key("-1", "Rotation", floatRow))
	assert.False(t, there, "its place has no template to follow")

	s.m.show(placedRock(scene.OwnField{Component: scene.TransformIndex, Field: "Layer"}, scene.OwnField{Field: "Text"}))
	s.frame()
	require.True(t, s.hasShown(layer))
	s.press(layer)
	s.press(key("0", "Text", stringRow))
	assert.Contains(t, s.r.calls, "follow a -1 Layer")
	assert.Contains(t, s.r.calls, "follow a 0 Text")

	for _, id := range []string{"add-component", "a/0/remove"} {
		_, there := s.ui.Lookup(id)
		assert.False(t, there, "the template decides which components there are: "+id)
	}
}

func TestTheTemplateLine(t *testing.T) {
	s := newScreen(t)
	view := placedRock()
	view.Link.Problem = "there is no template rock"
	s.m.show(view)
	s.frame()
	s.press("a/template/follow-all")
	s.press("a/template/unlink")
	s.press("a/template/open")
	assert.Subset(t, s.r.calls, []string{"follow all a", "unlink a", "open templates/rock.toml"})
	labels := []string{}
	for _, r := range s.m.rows.Get() {
		labels = append(labels, r.label)
	}
	assert.Contains(t, labels, "there is no template rock")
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

func TestMakeTemplateDialog(t *testing.T) {
	s := newScreen(t)
	view := placedRock()
	view.Selected = &protocol.EntityState{ID: "d", Transform: scene.NewTransform()}
	view.Link, view.Unsaved = nil, true
	s.m.show(view)
	s.m.selected.Set("d")
	s.frame()
	s.m.act("make-template")
	s.frame()
	assert.Equal(t, "other", s.m.sceneName.Get(), "it begins with the entity's name")
	s.typeOver("new-scene-name", "tower")
	s.r.sceneError = errors.New("there is a template tower already")
	s.press("new-scene-create")
	assert.True(t, s.m.naming.Get())
	s.r.sceneError = nil
	s.press("new-scene-create")
	assert.False(t, s.m.naming.Get())
	assert.Contains(t, s.r.calls, "make template d tower")
}

func TestDropATemplate(t *testing.T) {
	rock := session.File{Path: "templates/rock.toml", Kind: templateKind}
	s := newFloor(t, false)
	got := s.dropped(fileCard{file: rock}, api.Vec2{X: 110, Y: 60})
	assert.Equal(t, session.New{Template: rock.Path, Place: session.OnScreen{At: api.Vec2{X: 110, Y: 60}, View: scene.Matrix{A: 2, D: 2, X: 10}}}, got)
	s.r.added = nil
	s.m.openCard(rock)
	assert.Empty(t, s.r.added, "one click does nothing")
	s.m.openCard(rock)
	assert.Len(t, s.r.added, 1)
	s.m.openCard(rock)
	assert.Len(t, s.r.added, 1)

	s = newFloor(t, true)
	got = s.dropped(fileCard{file: session.File{Path: "templates/box.toml", Kind: templateKind}}, api.Vec2{X: 230, Y: 80})
	assert.Equal(t, session.InWorld{At: api.Vec3{X: 3, Z: -2}}, got.Place)
}
