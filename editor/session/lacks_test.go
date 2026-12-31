package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// withLeader returns a session whose script Mover has a field for an entity and one for a
// sound, both optional, and one for an entity that is not.
func withLeader(t *testing.T) *studio {
	t.Helper()
	s, p := running(t)
	entity := api.Shape{Kind: api.KindEntity, Refers: api.RefKind{What: api.RefEntity}}
	p.tell(t, api.Types{Scripts: []api.ScriptType{{Name: "Mover", Fields: []api.FieldShape{
		{Name: "Leads", Shape: entity, Optional: true},
		{Name: "Noise", Shape: api.Shape{Kind: api.KindString, Refers: api.RefKind{What: api.RefSound}}, Optional: true},
	}}, {Name: "Needy", Fields: []api.FieldShape{{Name: "Needs", Shape: entity}}}}})
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Scripts) > 0 })
	return s
}

// leads returns the edit that makes an entity refer to another.
func leads(from, to scene.EntityID) scene.Edit {
	return scene.SetField{Entity: from, Component: 0, Field: "Leads", Value: api.RefTo[api.EntityRef](string(to)).Value()}
}

func (s *studio) add(at New) scene.EntityID {
	s.t.Helper()
	id, err := s.Add(at)
	require.NoError(s.t, err)
	return id
}

func TestDeleteAnEntityOnlyWhenUnused(t *testing.T) {
	s := withLeader(t)
	other := s.add(New{})
	require.NoError(t, s.Edit(scene.Rename{Entity: other, Name: "Chief"}))
	inside := s.add(New{Parent: other})
	require.NoError(t, s.Edit(leads(scene.EntityID(s.id), inside)))

	const why = "Chief cannot go, because it is used here:\nmain, Square, Mover, Leads"
	assert.EqualError(t, s.Edit(scene.RemoveEntity{Entity: other}), why, "what goes with it is used")
	assert.Equal(t, "Chief", s.entity(other).Name)
	assert.NotEmpty(t, s.entity(inside))

	require.NoError(t, s.Edit(leads(scene.EntityID(s.id), "")))
	require.NoError(t, s.Edit(scene.RemoveEntity{Entity: other}))
	s.Undo()
	s.Undo()
	assert.NotEmpty(t, s.entity(other))
	require.NoError(t, s.Edit(leads(scene.EntityID(s.id), scene.EntityID(s.id))))
	require.NoError(t, s.Edit(scene.RemoveEntity{Entity: scene.EntityID(s.id)}), "a reference that goes with it does not count")
}

func TestUndoKeepsAnEntityThatIsUsed(t *testing.T) {
	s := withLeader(t)
	other := s.add(New{})
	s.update(func() {
		// As after an edit that has no step of its own, such as one of a file.
		_, err := s.scene.Apply(leads(scene.EntityID(s.id), other))
		require.NoError(t, err)
	})
	s.Undo()
	assert.Contains(t, s.viewer.view().Problem, "is used here:\nmain, Square, Mover, Leads")
	assert.NotEmpty(t, s.entity(other))
}

func TestDeleteAPartThatAnotherSceneUses(t *testing.T) {
	s := withLeader(t)
	s.writeTemplate("rock.toml", rock)
	id := s.add(New{Template: templateNamed("rock")})
	require.NoError(t, s.Edit(leads(scene.EntityID(s.id), id+".f")))
	for _, saved := range []bool{false, true} {
		if saved {
			require.NoError(t, s.Save(false))
		}
		require.NoError(t, s.OpenScene(stone))
		assert.ErrorContains(t, s.Edit(scene.RemoveEntity{Entity: "f"}), "Flag cannot go, because it is used here:\nmain, Square, Mover, Leads")
		assert.NotEmpty(t, s.entity("f"))
		require.NoError(t, s.OpenScene("main.toml"))
	}
	require.NoError(t, s.Edit(leads(scene.EntityID(s.id), "")))
	require.NoError(t, s.OpenScene(stone))
	assert.NoError(t, s.Edit(scene.RemoveEntity{Entity: "f"}))
}

func TestWhatAnEntityLacks(t *testing.T) {
	s := withLeader(t)
	assert.False(t, s.entity(scene.EntityID(s.id)).Lacks)
	needy := s.add(New{})
	require.NoError(t, s.Edit(scene.AddComponent{Entity: needy, Component: scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: text("Needy")}}}}))
	assert.True(t, s.entity(needy).Lacks, "it is empty")
	require.NoError(t, s.Edit(scene.SetField{Entity: needy, Component: 0, Field: "Needs", Value: api.RefTo[api.EntityRef](s.id).Value()}))
	assert.False(t, s.entity(needy).Lacks)
	s.Undo()
	assert.True(t, s.entity(needy).Lacks)

	noise := scene.SetField{Entity: scene.EntityID(s.id), Component: 0, Field: "Noise", Value: text("assets/a.wav")}
	require.NoError(t, s.Edit(noise))
	assert.True(t, s.entity(scene.EntityID(s.id)).Lacks, "there is no such file")
	require.NoError(t, os.Mkdir(filepath.Join(s.dir, AssetDir), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(s.dir, AssetDir, "a.wav"), nil, 0o644))
	s.followAssets(&assets{dir: s.dir})
	assert.False(t, s.entity(scene.EntityID(s.id)).Lacks)
}
