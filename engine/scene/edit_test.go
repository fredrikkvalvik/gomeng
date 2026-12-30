package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestApply(t *testing.T) {
	s := New()
	e := s.Add("a")
	script := &Script{Name: "Mover"}
	sprite := &Component{Type: "Sprite", Data: &Sprite{}, unknown: []api.Field{{Name: "Image", Value: valueOf(t, 7)}}}
	unregistered := &Component{Type: "Glow"}
	e.Components = []*Component{{Type: "Script", Data: script}, sprite, unregistered}
	apply := func(component int, field string, v any) error {
		_, err := s.Apply(SetField{Entity: e.ID(), Component: component, Field: field, Value: valueOf(t, v)})
		return err
	}

	require.NoError(t, apply(TransformIndex, "Position", api.Vec2{X: 1, Y: 2}))
	assert.Equal(t, api.Vec2{X: 1, Y: 2}, e.Transform.Position)

	require.NoError(t, apply(0, "Speed", 1.0))
	require.NoError(t, apply(0, "Speed", 2.0))
	assert.Equal(t, []api.Field{{Name: "Speed", Value: valueOf(t, 2.0)}}, script.Fields.Fields)

	require.NoError(t, apply(1, "Image", "a.png"))
	assert.Equal(t, "a.png", sprite.Data.(*Sprite).Image.String())
	assert.Empty(t, sprite.unknown, "the old value would be saved instead of the new one")

	require.NoError(t, apply(2, "Strength", 0.5))
	assert.Equal(t, []api.Field{{Name: "Strength", Value: valueOf(t, 0.5)}}, unregistered.unknown)
}

func TestApplyRejectsBadEdits(t *testing.T) {
	s := New()
	e := s.Add("a")
	number := valueOf(t, 1)
	for name, edit := range map[string]SetField{
		"entity":    {Entity: "missing", Component: TransformIndex, Field: "Rotation", Value: number},
		"component": {Entity: e.ID(), Component: 0, Field: "Image", Value: number},
		"negative":  {Entity: e.ID(), Component: -2, Field: "Image", Value: number},
		"field":     {Entity: e.ID(), Component: TransformIndex, Field: "Missing", Value: number},
		"value":     {Entity: e.ID(), Component: TransformIndex, Field: "Position", Value: number},
	} {
		_, err := s.Apply(edit)
		assert.Error(t, err, name)
	}
	assert.Equal(t, NewTransform(), e.Transform)
}

func TestApplyReturnsTheUndo(t *testing.T) {
	s := New()
	e := s.Add("a")
	e.Components = []*Component{{Type: "Script", Data: &Script{Name: "Mover"}}, {Type: "Sprite", Data: &Sprite{Image: api.RefTo[api.ImageRef]("a.png")}}}
	before, err := s.Document()
	require.NoError(t, err)
	for _, edit := range []SetField{
		{Component: TransformIndex, Field: "Position", Value: valueOf(t, api.Vec2{X: 1})},
		{Component: 0, Field: "Speed", Value: valueOf(t, 2.0)},
		{Component: 1, Field: "Image", Value: valueOf(t, "b.png")},
	} {
		edit.Entity = e.ID()
		undo, err := s.Apply(edit)
		require.NoError(t, err)
		redo, err := s.Apply(undo)
		require.NoError(t, err)
		assert.Equal(t, edit, redo)
	}
	after, err := s.Document()
	require.NoError(t, err)
	assert.Equal(t, before.Entities[0].Transform, after.Entities[0].Transform)
	assert.Empty(t, e.Components[0].Data.(*Script).Fields.Fields)
	assert.Equal(t, "a.png", e.Components[1].Data.(*Sprite).Image.String())
}

func TestTogetherChangesAllOrNothing(t *testing.T) {
	s := New()
	e := s.Add("a")
	walk := api.RefTo[api.AnimationRef]("hero/walk")
	sprite := &Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: walk}
	e.Components = []*Component{{Type: "Sprite", Data: sprite}}
	set := func(field string, v any) SetField {
		return SetField{Entity: e.ID(), Field: field, Value: valueOf(t, v)}
	}

	undo, err := s.Apply(Together{[]Edit{set("Sheet", "foe"), set("Animation", ""), set("Sheet", "boss")}})
	require.NoError(t, err)
	assert.Equal(t, Sprite{Sheet: api.RefTo[api.SheetRef]("boss")}, *sprite)
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: walk}, *sprite)

	_, err = s.Apply(Together{[]Edit{set("Sheet", "foe"), set("Animation", 7)}})
	require.Error(t, err)
	assert.Equal(t, Sprite{Sheet: api.RefTo[api.SheetRef]("hero"), Animation: walk}, *sprite)
}

func TestOneNumberOfAVector(t *testing.T) {
	stored, running := New(), New()
	for _, s := range []*Scene{stored, running} {
		s.Add("a")
	}
	a, b := stored.Entities()[0], running.Entities()[0]
	b.Transform.Position = api.Vec2{X: 7, Y: 8} // a script has moved it
	set := SetField{Entity: a.ID(), Component: TransformIndex, Field: "Position", Value: valueOf(t, api.Vec2{X: 1, Y: 8}), Item: 1}
	undo, err := stored.Apply(set)
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 1}, a.Transform.Position)
	set.Entity = b.ID()
	_, err = running.Apply(set)
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 1, Y: 8}, b.Transform.Position)

	_, err = stored.Apply(undo)
	require.NoError(t, err)
	assert.Zero(t, a.Transform.Position)
	back := undo.(SetField)
	back.Entity = b.ID()
	_, err = running.Apply(back)
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 0, Y: 8}, b.Transform.Position)
}

func TestUndoOfAScriptsFirstField(t *testing.T) {
	s := New()
	e := s.Add("a")
	script := &Script{Name: "mover"}
	e.Components = []*Component{{Type: "Script", Data: script}}
	undo, err := s.Apply(SetField{Entity: e.ID(), Field: "Place", Value: valueOf(t, api.Vec2{X: 1, Y: 2}), Item: 1})
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Place", Value: valueOf(t, api.Vec2{X: 1, Y: 2})}}, script.Fields.Fields, "it had none, so all count")
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, Script{Name: "mover"}, *script, "the file gets nothing new")
}
