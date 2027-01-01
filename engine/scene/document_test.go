package scene

import (
	"bytes"
	"encoding/gob"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func valueOf(t *testing.T, v any) api.Value {
	t.Helper()
	out, err := value.Of(v)
	require.NoError(t, err)
	return out
}

// sample is a scene that uses everything a scene can hold.
func sample(t *testing.T) *Scene {
	t.Helper()
	s := New()
	parent, child := s.Add("Parent \"quoted\" \\ \n\x01 æøå"), s.Add("Child")
	require.NoError(t, child.SetParent(parent))
	parent.Transform = Transform{Position: api.Vec2{X: 1.5, Y: -2}, Rotation: 45, Scale: api.Vec2{X: 2, Y: 1e30}, Layer: -1, Hidden: true, Tint: "#ff0000"}

	sprite, err := EngineTypes().New("Sprite")
	require.NoError(t, err)
	sprite.Data.(*Sprite).Image = api.RefTo[api.ImageRef]("a.png")
	scriptComponent, err := EngineTypes().New("Script")
	require.NoError(t, err)
	*scriptComponent.Data.(*Script) = Script{Name: "Mover", Fields: api.Value{Kind: api.KindStruct, Fields: []api.Field{
		{Name: "Big", Value: valueOf(t, int64(math.MaxInt64))},
		{Name: "Flag", Value: valueOf(t, false)},
		{Name: "Nested", Value: valueOf(t, map[string][]float64{"odd key": {1, 0.1}, "ok": nil})},
		{Name: "Whole", Value: valueOf(t, 2.0)},
	}}}
	child.Components = []*Component{sprite, scriptComponent}
	return s
}

func TestFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scene.toml")
	s := sample(t)
	require.NoError(t, s.Save(paths.OnDisk(path)))
	first, err := os.ReadFile(path)
	require.NoError(t, err)

	loaded, warnings, err := EngineTypes().Load(os.DirFS(filepath.Dir(path)), "scene.toml")
	require.NoError(t, err, "%s", first)
	assert.Empty(t, warnings)
	assert.Equal(t, s, loaded, "%s", first)

	require.NoError(t, loaded.Save(paths.OnDisk(path)))
	second, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, string(first), string(second), "saving again changed the file")
}

func TestGobRoundTrip(t *testing.T) {
	s := sample(t)
	doc, err := s.Document()
	require.NoError(t, err)
	var data bytes.Buffer
	require.NoError(t, gob.NewEncoder(&data).Encode(doc))
	var decoded Document
	require.NoError(t, gob.NewDecoder(&data).Decode(&decoded))
	loaded, warnings, err := EngineTypes().FromDocument(decoded)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Equal(t, s, loaded)
}

// Content this version cannot use must give warnings and survive a save.
func TestUnknownContentIsKept(t *testing.T) {
	const text = `format = 1
author = "me"

[[entity]]
id = "a"
name = "A"
position = [0.0, 0.0]
mood = "good"

[[entity.component]]
type = "Glow"
color = [1, 2]
strength = 0.5

[[entity.component]]
type = "Sprite"
image = 7
sheet = ""
animation = ""
direction = 0
frame = 0
tint = "red"
`
	path := filepath.Join(t.TempDir(), "scene.toml")
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	s, warnings, err := EngineTypes().Load(os.DirFS(filepath.Dir(path)), "scene.toml")
	require.NoError(t, err)
	assert.Len(t, warnings, 5, "author, mood, Glow, image and tint")
	require.NoError(t, s.Save(paths.OnDisk(path)))
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, text, string(saved))
}

func TestHandWrittenShortcuts(t *testing.T) {
	doc, err := decodeTOML([]byte("format = 1\n[[entity]]\nid = \"a\"\nposition = [3, 4]\n"))
	require.NoError(t, err)
	want := NewTransform()
	want.Position = api.Vec2{X: 3, Y: 4}
	assert.Equal(t, want, doc.Entities[0].Transform, "ints as floats, and a default scale")
}

func TestBadFiles(t *testing.T) {
	const a, b = "[[entity]]\nid = \"a\"\nname = \"A\"\n", "[[entity]]\nid = \"b\"\nname = \"B\"\n"
	for name, c := range map[string]struct{ text, message string }{
		"syntax":         {"format = 1\nname = \n", "line 2"},
		"no format":      {a, "format 0"},
		"newer format":   {"format = 99", "format 99"},
		"no ID":          {"format = 1\n[[entity]]\nname = \"A\"", "no ID"},
		"duplicate ID":   {"format = 1\n" + a + a, "same ID"},
		"missing parent": {"format = 1\n" + a + "parent = \"x\"", "no parent x"},
		"parent loop":    {"format = 1\n" + a + "parent = \"b\"\n" + b + "parent = \"a\"", "loop"},
		"bad position":   {"format = 1\n" + a + "position = \"left\"", "position"},
		"one entity":     {"format = 1\n[entity]\nid = \"a\"", "[[entity]]"},
		"no type":        {"format = 1\n" + a + "[[entity.component]]\nimage = \"x\"", "no type"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "scene.toml")
			require.NoError(t, os.WriteFile(path, []byte(c.text), 0o644))
			_, _, err := EngineTypes().Load(os.DirFS(filepath.Dir(path)), "scene.toml")
			require.ErrorContains(t, err, c.message)
			assert.ErrorContains(t, err, "scene.toml")
		})
	}
}

// The example's scene is written the way Save writes it.
func TestExampleSceneIsUnchangedBySave(t *testing.T) {
	const example = "../../examples/mover/scenes/main.toml"
	s, warnings, err := EngineTypes().Load(os.DirFS(filepath.Dir(example)), "main.toml")
	require.NoError(t, err)
	assert.Empty(t, warnings)
	path := filepath.Join(t.TempDir(), "scene.toml")
	require.NoError(t, s.Save(paths.OnDisk(path)))
	want, err := os.ReadFile(example)
	require.NoError(t, err)
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))
}
