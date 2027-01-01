package scene

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// towers has a tower whose script points to its muzzle, and to a lamp that is not a part of it.
// The lamp points back to both.
const towers = `format = 1

[[entity]]
id = "t"
name = "Tower"
position = [0.0, 0.0]

[[entity.component]]
type = "Script"
name = "Aim"
fields = { All = [{ entity = "m" }, { entity = "lamp" }], Lamp = { entity = "lamp" }, Muzzle = { entity = "m" } }

[[entity]]
id = "m"
name = "Muzzle"
parent = "t"
position = [0.0, 0.0]

[[entity]]
id = "lamp"
name = "Lamp"
position = [0.0, 0.0]

[[entity.component]]
type = "Script"
name = "Shine"
fields = { On = { Bottom = { entity = "t" }, Top = { entity = "m" } } }
`

func filesOfTowers(scene string) fstest.MapFS {
	files := fstest.MapFS{}
	for name, text := range map[string]string{
		"scenes/main.toml": scene,
		"templates/tower.toml": `format = 2
[[entity]]
id = "t"
name = "Tower"
[[entity.component]]
type = "Script"
name = "Aim"
fields = { Muzzle = { entity = "m" }, Spare = { entity = "m" } }
[[entity]]
id = "m"
name = "Muzzle"
parent = "t"
`,
		"templates/fort.toml": `format = 2
[[entity]]
id = "f"
name = "Fort"
[[entity.component]]
type = "Script"
name = "Gate"
fields = { Guard = { entity = "t1.m" } }
[[entity]]
id = "t1"
template = "tower"
parent = "f"
[[entity.own]]
script = "Aim"
field = "Spare"
value = { entity = "f" }
`,
	} {
		files[name] = &fstest.MapFile{Data: []byte(text)}
	}
	return files
}

// pointsTo returns the IDs that a field of the script of an entity points to.
func pointsTo(t *testing.T, s *Scene, entity api.EntityID, field api.FieldName) []api.EntityID {
	t.Helper()
	e := s.byID[entity]
	require.NotNil(t, e, entity)
	return PointsTo(find(ComponentsOf[Script](e)[0].Fields.Fields, field))
}

func TestWhatPointsToAnEntityIsSaved(t *testing.T) {
	s, warnings := loadPlaced(t, filesOfTowers(towers))
	assert.Empty(t, warnings)
	assert.Equal(t, towers, encoded(t, s))
}

func TestADuplicatePointsToItsOwnParts(t *testing.T) {
	s, _ := loadPlaced(t, filesOfTowers(towers))
	before := document(t, s)
	add, id, err := s.Duplicate("t")
	require.NoError(t, err)
	undo, err := s.Apply(add)
	require.NoError(t, err)
	muzzle := add.Entities[1].ID
	require.Equal(t, id, add.Entities[1].Parent)
	assert.Equal(t, []api.EntityID{muzzle}, pointsTo(t, s, id, "Muzzle"))
	assert.Equal(t, []api.EntityID{muzzle, "lamp"}, pointsTo(t, s, id, "All"))
	assert.Equal(t, []api.EntityID{"lamp"}, pointsTo(t, s, id, "Lamp"), "that was not copied")
	assert.Equal(t, []api.EntityID{"m"}, pointsTo(t, s, "t", "Muzzle"))
	assert.Equal(t, []api.EntityID{"t", "m"}, pointsTo(t, s, "lamp", "On"))
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, before, document(t, s))
}

func TestPartsPointToEachOther(t *testing.T) {
	s, warnings := loadPlaced(t, filesOfTowers("format = 2\n[[entity]]\nid = \"a\"\ntemplate = \"fort\"\n"))
	assert.Empty(t, warnings)
	assert.Equal(t, []api.EntityID{"a.t1.m"}, pointsTo(t, s, "a", "Guard"))
	assert.Equal(t, []api.EntityID{"a.t1.m"}, pointsTo(t, s, "a.t1", "Muzzle"))
	assert.Equal(t, []api.EntityID{"a"}, pointsTo(t, s, "a.t1", "Spare"), "set in the fort")

	add, id, err := s.Duplicate("a")
	require.NoError(t, err)
	_, err = s.Apply(add)
	require.NoError(t, err)
	assert.Equal(t, []api.EntityID{id + ".t1.m"}, pointsTo(t, s, id, "Guard"))
	assert.Equal(t, []api.EntityID{id}, pointsTo(t, s, id+".t1", "Spare"))

	fort, err := EngineTypes().LoadToPlace(filesOfTowers(""), templateNamed("fort"), "scenes/main.toml")
	require.NoError(t, err)
	n := 0
	entities, top := fort.Copy("", s.Entity("a").Transform.Position, func() api.EntityID { n++; return api.EntityID(rune('p' + n)) })
	gate := entities[slices.IndexFunc(entities, func(e EntityData) bool { return e.ID == top })]
	guard := PointsTo(find(gate.Components[0].settable(), "Guard"))
	require.Len(t, guard, 1)
	at := slices.IndexFunc(entities, func(e EntityData) bool { return e.ID == guard[0] })
	require.GreaterOrEqual(t, at, 0, "it is one of the copies")
	assert.Equal(t, "Muzzle", entities[at].Name)
}

// The scene can point a part to something else, and to the part of the template again.
func TestFollowAnEntityOfTheTemplate(t *testing.T) {
	files := filesOfTowers("format = 2\n[[entity]]\nid = \"a\"\ntemplate = \"tower\"\n[[entity.own]]\nscript = \"Aim\"\nfield = \"Muzzle\"\nvalue = { entity = \"a\" }\n")
	s, warnings := loadPlaced(t, files)
	assert.Empty(t, warnings)
	assert.Equal(t, []api.EntityID{"a"}, pointsTo(t, s, "a", "Muzzle"))
	tower, err := EngineTypes().LoadToPlace(files, templateNamed("tower"), "scenes/main.toml")
	require.NoError(t, err)
	follow, err := s.Follow(tower, "a", 0, "Muzzle")
	require.NoError(t, err)
	_, err = s.Apply(follow)
	require.NoError(t, err)
	assert.Equal(t, []api.EntityID{"a.m"}, pointsTo(t, s, "a", "Muzzle"))
	assert.NotContains(t, encoded(t, s), "own")

	unlink, err := s.Unlink("a")
	require.NoError(t, err)
	_, err = s.Apply(unlink)
	require.NoError(t, err)
	assert.Equal(t, []api.EntityID{"a.m"}, pointsTo(t, s, "a", "Muzzle"), "its parts keep their IDs")
}

func TestMakeATemplateOfWhatIsPointedTo(t *testing.T) {
	files := filesOfTowers(towers)
	s, _ := loadPlaced(t, files)
	before := document(t, s)
	made, err := s.MakeTemplate("t")
	require.NoError(t, err)
	text := encoded(t, made)
	assert.Contains(t, text, `Muzzle = { entity = "m" }`)
	assert.NotContains(t, text, "lamp", "a template can be in a scene without it")

	files["templates/made.toml"] = &fstest.MapFile{Data: []byte(text)}
	template, err := EngineTypes().LoadToPlace(files, templateNamed("made"), "scenes/main.toml")
	require.NoError(t, err)
	edits, err := s.Swap("t", template, templateNamed("made"))
	require.NoError(t, err)
	undo, err := s.Apply(Together{edits})
	require.NoError(t, err)
	check := func(s *Scene) {
		t.Helper()
		assert.Equal(t, []api.EntityID{"t", "t.m"}, pointsTo(t, s, "lamp", "On"))
		assert.Equal(t, []api.EntityID{"t.m"}, pointsTo(t, s, "t", "Muzzle"))
		assert.Equal(t, []api.EntityID{"t.m", "lamp"}, pointsTo(t, s, "t", "All"))
		assert.Equal(t, []api.EntityID{"lamp"}, pointsTo(t, s, "t", "Lamp"))
		assert.False(t, s.Entity("t").IsOwn(0, "Muzzle"))
		assert.True(t, s.Entity("t").IsOwn(0, "Lamp"))
	}
	check(s)
	again, _, err := EngineTypes().Decode(files, "scenes/main.toml", []byte(encoded(t, s)))
	require.NoError(t, err)
	check(again)

	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, before, document(t, s))
}
