package scene

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestAddGivesUniqueIDs(t *testing.T) {
	s := New()
	a, b := s.Add("a"), s.Add("b")
	assert.NotEqual(t, a.ID(), b.ID())
	assert.Same(t, b, s.Entity(b.ID()))
	assert.Nil(t, s.Entity("missing"))
}

func TestSetParentRefusesLoops(t *testing.T) {
	s := New()
	a, b, c := s.Add("a"), s.Add("b"), s.Add("c")
	require.NoError(t, b.SetParent(a))
	require.NoError(t, c.SetParent(b))
	assert.Error(t, a.SetParent(a))
	assert.Error(t, a.SetParent(c))
	assert.Nil(t, a.Parent())
	require.NoError(t, b.SetParent(nil))
	assert.NoError(t, a.SetParent(c))
}

func TestWorldFollowsParents(t *testing.T) {
	s := New()
	parent, child, grandchild := s.Add("parent"), s.Add("child"), s.Add("grandchild")
	require.NoError(t, child.SetParent(parent))
	require.NoError(t, grandchild.SetParent(child))
	parent.Transform = Transform{Position: api.Vec2{X: 100, Y: 50}, Rotation: 90, Scale: api.Vec2{X: 2, Y: 3}}
	child.Transform.Position = api.Vec2{X: 10}
	grandchild.Transform.Position = api.Vec2{Y: 1}

	assertAt := func(e *Entity, x, y float64) {
		t.Helper()
		at := e.World().Apply(api.Vec2{})
		assert.InDelta(t, x, at.X, 1e-9)
		assert.InDelta(t, y, at.Y, 1e-9)
	}
	assertAt(parent, 100, 50)
	assertAt(child, 100, 70)     // 10 right, doubled, then turned to point down
	assertAt(grandchild, 97, 70) // 1 down, tripled, then turned to point left
}

func TestNewComponentsBeginAsRegistered(t *testing.T) {
	assert.Equal(t, []api.ComponentName{"Anchor", "Area", "Button", "Camera", "Camera3D", "DepthSort", "Facing", "Fixed", "Light", "Menu", "MeshShape", "Model", "Panel", "Projection", "Realtime", "Script", "Shading", "Shape", "Sprite", "Stack", "Surroundings", "Text", "Theme", "Tilemap", "Transform3D", "View3D", "Window"}, EngineTypes().Names())
	first, err := EngineTypes().New("Camera")
	require.NoError(t, err)
	first.Data.(*Camera).Zoom = 5
	second, err := EngineTypes().New("Camera")
	require.NoError(t, err)
	assert.Equal(t, 1.0, second.Data.(*Camera).Zoom)
}

func TestLayerInFiles(t *testing.T) {
	s := New()
	s.Add("a").Transform.Layer = -2
	s.Add("b")
	file, err := s.Encode()
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(file), "layer = -2"))
	assert.Equal(t, 1, strings.Count(string(file), "layer"))
	loaded, _, err := EngineTypes().Decode(nil, "", file)
	require.NoError(t, err)
	assert.Equal(t, -2, loaded.Entities()[0].Layer())
}

func TestHiddenIsStored(t *testing.T) {
	s := New()
	parent, child := s.Add("Parent"), s.Add("Child")
	require.NoError(t, child.SetParent(parent))
	parent.Transform.Hidden = true
	assert.True(t, child.IsHidden())
	file, err := s.Encode()
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(file), "hidden = true"))
	read, warnings, err := EngineTypes().Decode(nil, "", file)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.True(t, read.Entity(parent.ID()).Transform.Hidden)
	assert.False(t, read.Entity(child.ID()).Transform.Hidden)
}
