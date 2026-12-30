package engine

import (
	"image"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// A type that is interpreted in dev builds would not be equal to the same one from the engine,
// and nothing would say so.
func TestReferencesAreEqualEverywhere(t *testing.T) {
	picture, sound := filepath.Join(t.TempDir(), "a.png"), silence(t, "a.wav", 0.1)
	paintFile(t, picture, image.Pt(4, 4))
	refs := []api.Field{
		{Name: "Image", Value: textValue(picture)}, {Name: "Sound", Value: textValue(sound)}, {Name: "Model", Value: textValue("a.glb")},
		{Name: "Font", Value: textValue(api.PixelFont.String())}, {Name: "Template", Value: textValue("enemy")},
		{Name: "Scene", Value: textValue("other")}, {Name: "Sheet", Value: textValue("hero")},
		{Name: "Moves", Value: textValue("hero/walk")}, {Name: "Swims", Value: textValue("a.glb:swim")}, {Name: "Tiles", Value: textValue("wall")},
		{Name: "Action", Value: textValue("back")}, {Name: "Idea", Value: textValue("herd")},
		{Name: "Entity", Value: entityValue("matcher")},
	}
	g := newSmall(t, "")
	require.NoError(t, g.SetData([]api.DataTable{{Name: "ideas", Entries: []api.DataEntry{{Key: "herd"}}}}))
	t.Cleanup(func() { require.NoError(t, g.SetData(nil)) }) // it is the same game in every test
	e := part(t, "matcher", "", &scene.Sprite{Image: api.RefTo[api.ImageRef](picture)},
		&scene.Music{File: api.RefTo[api.SoundRef](sound)}, &scene.Text{Text: "a", Size: 8, Align: scene.AlignLeft, Font: api.PixelFont})
	e.Components = append([]scene.ComponentData{{Type: "Script", Fields: []api.Field{
		{Name: "Name", Value: textValue("Matcher")},
		{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Refs", Value: api.Value{Kind: api.KindStruct, Fields: refs}}}}},
	}}}, e.Components...)
	add(t, g, e)
	g.step(1)
	var equal, all []string
	for _, v := range field(t, g, g.Entity("matcher"), "Equal").List {
		equal = append(equal, v.String)
	}
	for _, f := range refs {
		all = append(all, f.Name)
	}
	assert.Equal(t, all, equal)
	assert.Empty(t, g.ScriptProblem())
}
