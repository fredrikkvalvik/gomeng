package scene

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// filesOf returns the files of a game with a template: a rock with a flag on it, which has
// a script. The template bush has two of those rocks.
func filesOf(scene string) fstest.MapFS {
	files := fstest.MapFS{}
	for name, text := range map[string]string{
		"scenes/main.toml": scene,
		"templates/rock.toml": `format = 1
[[entity]]
id = "r"
name = "Rock"
position = [7, 7]
rotation = 30
scale = [2, 2]
layer = 5
[[entity.component]]
type = "Sprite"
image = "rock.png"
[[entity]]
id = "f"
name = "Flag"
parent = "r"
position = [0, -4]
[[entity.component]]
type = "Text"
text = "one"
[[entity.component]]
type = "Text"
text = "two"
[[entity.component]]
type = "Script"
name = "Wave"
fields = { Speed = 2.0, Far = 1.0 }
`,
		"templates/bush.toml": `format = 2
[[entity]]
id = "b"
name = "Bush"
position = [0, 0]
[[entity]]
id = "r1"
template = "rock"
parent = "b"
position = [1, 0]
[[entity]]
id = "r2"
template = "rock"
parent = "b"
position = [2, 0]
layer = 9
`,
	} {
		files[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return files
}

const placedRock = `format = 2

[[entity]]
id = "a"
template = "rock"
position = [1.0, 2.0]
layer = 0

[[entity.own]]
part = "f"
component = "Text"
nth = 2
field = "text"
value = "mine"

[[entity.own]]
part = "f"
script = "Wave"
field = "Speed"
value = 9.0

[[entity]]
id = "c"
name = "On it"
parent = "a"
position = [0.0, 0.0]
`

func loadPlaced(t *testing.T, files fstest.MapFS) (*Scene, []string) {
	t.Helper()
	s, warnings, err := EngineTypes().Load(files, "scenes/main.toml")
	require.NoError(t, err)
	return s, warnings
}

func encoded(t *testing.T, s *Scene) string {
	t.Helper()
	text, err := s.Encode()
	require.NoError(t, err)
	return string(text)
}

func TestPlacedTemplateIsFilledIn(t *testing.T) {
	s, warnings := loadPlaced(t, filesOf(placedRock))
	assert.Empty(t, warnings)
	rock, flag := s.Entity("a"), s.Entity("a.f")
	require.NotNil(t, rock)
	require.NotNil(t, flag)
	assert.Equal(t, "Rock", rock.Name)
	assert.Equal(t, api.Vec2{X: 1, Y: 2}, rock.Transform.Position)
	assert.Zero(t, rock.Transform.Rotation, "it is where the scene says")
	assert.Equal(t, api.Vec2{X: 2, Y: 2}, rock.Transform.Scale, "from the template")
	assert.Zero(t, rock.Transform.Layer, "its own, although it is the default")
	assert.Equal(t, "rock.png", ComponentsOf[Sprite](rock)[0].Image.String())
	assert.Equal(t, rock, flag.Parent())
	texts := ComponentsOf[Text](flag)
	assert.Equal(t, []string{"one", "mine"}, []string{texts[0].Text, texts[1].Text})
	fields := ComponentsOf[Script](flag)[0].Fields.Fields
	assert.Equal(t, 9.0, find(fields, "Speed").Float)
	assert.Equal(t, 1.0, find(fields, "Far").Float)

	assert.True(t, rock.IsOwn(TransformIndex, "Layer"))
	assert.True(t, rock.IsOwn(TransformIndex, "Position"))
	assert.False(t, rock.IsOwn(TransformIndex, "Scale"))
	assert.False(t, flag.IsOwn(TransformIndex, "Position"), "only the one at the top has its own place")
	assert.True(t, flag.IsOwn(2, "Speed"))
	assert.False(t, flag.IsOwn(2, "Far"))
	assert.True(t, s.Entity("c").IsOwn(TransformIndex, "Scale"))

	assert.Equal(t, placedRock, encoded(t, s), "only the link is stored")

	doc, err := s.Document()
	require.NoError(t, err)
	again, _, err := EngineTypes().FromDocument(doc)
	require.NoError(t, err)
	assert.Equal(t, s, again)
}

func TestTemplateInTemplate(t *testing.T) {
	files := filesOf("format = 2\n[[entity]]\nid = \"a\"\ntemplate = \"bush\"\nposition = [0, 0]\n[[entity.own]]\npart = \"r1.f\"\nfield = \"name\"\nvalue = \"Mine\"\n")
	s, warnings := loadPlaced(t, files)
	assert.Empty(t, warnings)
	assert.Len(t, s.Entities(), 5)
	assert.Equal(t, 9, s.Entity("a.r2").Transform.Layer, "set in the bush")
	assert.False(t, s.Entity("a.r2").IsOwn(TransformIndex, "Layer"))
	assert.Equal(t, "Mine", s.Entity("a.r1.f").Name)
	assert.Equal(t, "Flag", s.Entity("a.r2.f").Name)
	assert.Contains(t, encoded(t, s), "part = \"r1.f\"\nfield = \"name\"\nvalue = \"Mine\"\n")
}

// What does not fit must be reported, and survive a save.
func TestLinkProblemsLoseNothing(t *testing.T) {
	for name, c := range map[string]struct {
		change func(fstest.MapFS)
		text   string
	}{
		"missing": {func(f fstest.MapFS) { delete(f, "templates/rock.toml") }, "there is no template rock"},
		"broken":  {func(f fstest.MapFS) { f["templates/rock.toml"].Data = []byte("format = ") }, "line 1"},
		"two tops": {func(f fstest.MapFS) {
			f["templates/rock.toml"].Data = append(f["templates/rock.toml"].Data, "[[entity]]\nid = \"z\"\nname = \"Z\"\n"...)
		}, "both have no parent"},
		"no part": {func(f fstest.MapFS) {
			f["templates/rock.toml"].Data = []byte("format = 1\n[[entity]]\nid = \"r\"\nname = \"Rock\"\n")
		}, "no such part"},
		"no component": {func(f fstest.MapFS) {
			f["templates/rock.toml"].Data = []byte("format = 1\n[[entity]]\nid = \"r\"\nname = \"Rock\"\n[[entity]]\nid = \"f\"\nparent = \"r\"\n")
		}, "no such component"},
	} {
		t.Run(name, func(t *testing.T) {
			files := filesOf(placedRock)
			c.change(files)
			s, warnings := loadPlaced(t, files)
			require.NotEmpty(t, s.LinkProblems())
			assert.Contains(t, s.LinkProblems()[0], c.text)
			assert.Subset(t, warnings, s.LinkProblems())
			assert.Equal(t, s.Entity("a"), s.Entity("c").Parent(), "what is on it stays there")
			assert.Equal(t, placedRock, encoded(t, s))
		})
	}
}

func TestTemplatesThatHoldEachOther(t *testing.T) {
	files := filesOf("format = 2\n[[entity]]\nid = \"a\"\ntemplate = \"bush\"\nposition = [0, 0]\n")
	files["templates/rock.toml"].Data = append(files["templates/rock.toml"].Data, "[[entity]]\nid = \"x\"\ntemplate = \"bush\"\nparent = \"r\"\n"...)
	s, warnings := loadPlaced(t, files)
	require.NotEmpty(t, warnings)
	assert.Contains(t, warnings[0], "hold each other: bush, rock, bush")
	assert.NotNil(t, s.Entity("a.r1.x"))
}

func TestCopiesAreNotLinked(t *testing.T) {
	made, _, err := EngineTypes().LoadTemplate(filesOf(""), "templates/bush.toml")
	require.NoError(t, err)
	entities, _ := made.Copy("", api.Vec2{}, NewID)
	for _, e := range entities {
		assert.Nil(t, e.Placed)
	}
}

// The place of something 3D is in a component, and is its own as well.
func TestPlaceIn3D(t *testing.T) {
	const text = `format = 2

[[entity]]
id = "a"
template = "box"
position = [0.0, 0.0]

[[entity.own]]
component = "Transform3D"
field = "position"
value = [1.0, 2.0, 3.0]

[[entity.own]]
component = "Transform3D"
field = "rotation"
value = [0.0, 90.0, 0.0]
`
	files := filesOf(text)
	files["templates/box.toml"] = &fstest.MapFile{Data: []byte("format = 1\n[[entity]]\nid = \"b\"\nname = \"Box\"\n[[entity.component]]\ntype = \"Transform3D\"\nposition = [5, 5, 5]\nscale = [3, 3, 3]\n")}
	s, warnings := loadPlaced(t, files)
	assert.Empty(t, warnings)
	place := ComponentsOf[Transform3D](s.Entity("a"))[0]
	assert.Equal(t, api.Vec3{X: 1, Y: 2, Z: 3}, place.Position)
	assert.Equal(t, api.Vec3{X: 3, Y: 3, Z: 3}, place.Scale)
	assert.Empty(t, s.Entity("a").Placed().Own, "its place is always its own")
	assert.Equal(t, text, encoded(t, s))
}
