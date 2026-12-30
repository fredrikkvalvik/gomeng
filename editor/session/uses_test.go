package session

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	weapons = `format = 1

[[entry]]
key = "bolt"
levels = ["bolt-1", "bolt-2"]

[[entry]]
key = "wand"
levels = ["shared", "wand-1"]

[[entry]]
key = "staff"
levels = ["shared"]
turns = "bolt"
`
	levels = `format = 1

[[entry]]
key = "bolt-1"
damage = 1

[[entry]]
key = "bolt-2"
damage = 2

[[entry]]
key = "shared"

[[entry]]
key = "wand-1"
`
)

// withWeapons returns a session with weapons that have levels, and a script that holds
// one.
func withWeapons(t *testing.T) (*studio, *player) {
	t.Helper()
	s, p := running(t)
	s.writeData("levels.toml", levels)
	<-p.received
	s.writeData("weapons.toml", weapons)
	<-p.received
	level := refShape("levels")
	p.tell(t, api.Types{
		Data:    []api.DataType{{Name: "levels", Struct: 0}, {Name: "weapons", Struct: 1}},
		Scripts: []api.ScriptType{{Name: "Mover", Fields: []api.FieldShape{{Name: "Holds", Shape: refShape("weapons")}}}},
		Structs: []api.StructShape{
			{Fields: []api.FieldShape{{Name: "Damage", Shape: api.Shape{Kind: api.KindInt}}}},
			{Fields: []api.FieldShape{{Name: "Levels", Shape: api.Shape{Kind: api.KindList, Item: &level}}, {Name: "Turns", Shape: refShape("weapons")}}},
		},
	})
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Data) > 0 && s.table("weapons").ReadOnly == "" })
	return s, p
}

func (s *studio) holds(weapon string) scene.Edit {
	return scene.SetField{Entity: s.id, Component: 0, Field: "Holds", Value: text(weapon)}
}

// levelsOf returns the keys in the list of a weapon.
func (s *studio) levelsOf(weapon string) (keys []string) {
	entries := s.table("weapons").Entries
	for _, v := range fieldOf(entries[indexOf(entries, weapon)], "Levels").List {
		keys = append(keys, v.String)
	}
	return keys
}

func TestUsesSayWhereTheyAre(t *testing.T) {
	s, _ := withWeapons(t)
	require.NoError(t, s.Edit(s.holds("bolt")))
	uses, err := s.Uses()
	require.NoError(t, err)
	var ofBolt []Use
	for _, u := range uses {
		if u.To == entryTarget("weapons", "bolt") {
			ofBolt = append(ofBolt, u)
		}
	}
	require.Len(t, ofBolt, 2)
	assert.Equal(t, Place{Table: "weapons", Key: "staff"}, ofBolt[0].At)
	assert.Equal(t, Place{Scene: "main.toml", Entity: s.id}, ofBolt[1].At)
	assert.Equal(t, "main, Square, Mover, Holds", ofBolt[1].String())
}

func TestUsesInCode(t *testing.T) {
	s, _ := withWeapons(t)
	scripts := filepath.Join(s.dir, "scripts")
	require.NoError(t, os.MkdirAll(scripts, 0o755))
	code := "package scripts\n\nvar first = \"bolt\"\nvar other = \"bolt-1\" // not bolt\n"
	require.NoError(t, os.WriteFile(filepath.Join(scripts, "hero.go"), []byte(code), 0o644))
	uses, err := s.UsesInCode("bolt")
	require.NoError(t, err)
	assert.Equal(t, []CodeLine{{filepath.Join("scripts", "hero.go"), 3}}, uses)
}

func TestRenamingChangesTheUses(t *testing.T) {
	s, p := withWeapons(t)
	require.NoError(t, s.Edit(s.holds("bolt")))
	s.SetPlaying(true)
	for range 2 {
		<-p.received
	}
	require.NoError(t, s.RenameEntry("weapons", "bolt", "arrow"))
	uses := func(key string) (n int) {
		all, err := s.Uses()
		require.NoError(t, err)
		for _, u := range all {
			if u.To == entryTarget("weapons", key) {
				n++
			}
		}
		return n
	}
	assert.Equal(t, []string{"arrow", "wand", "staff"}, s.keys("weapons"))
	assert.Equal(t, 0, uses("bolt"))
	assert.Equal(t, 2, uses("arrow"))
	for range 2 {
		assert.IsType(t, protocol.ChangeData{}, <-p.received)
	}
	assert.Equal(t, protocol.Play{}, <-p.received)
	assert.IsType(t, protocol.Load{}, <-p.received, "scripts can still have the old key, so the game starts over")
	assert.False(t, s.viewer.view().Playing)

	at, ok := s.Undo()
	assert.True(t, ok)
	assert.Equal(t, Place{Table: "weapons", Key: "bolt"}, at)
	assert.Equal(t, 2, uses("bolt"))
	assert.Equal(t, 0, uses("arrow"))
	at, _ = s.Redo()
	assert.Equal(t, Place{Table: "weapons", Key: "arrow"}, at)
	assert.Equal(t, 2, uses("arrow"))

	assert.Error(t, s.RenameEntry("weapons", "arrow", "wand"), "there is one already")
	assert.Error(t, s.RenameEntry("weapons", "arrow", "Not a key"))
	assert.Error(t, s.RenameEntry("weapons", "nobody", "somebody"))
	assert.Equal(t, 2, uses("arrow"))
}

func TestRenamingWhatOtherScenesUse(t *testing.T) {
	s, _ := withWeapons(t)
	require.NoError(t, s.Edit(s.holds("bolt")))
	require.NoError(t, s.Save(false))
	require.NoError(t, s.NewScene("menu", false))
	used := func(key string) bool {
		uses, err := s.Uses()
		require.NoError(t, err)
		return slices.ContainsFunc(uses, func(u Use) bool { return u.To.Name == key && u.At == Place{Scene: "main.toml", Entity: s.id} })
	}
	assert.True(t, used("bolt"))
	require.NoError(t, s.RenameEntry("weapons", "bolt", "arrow"))
	view := s.viewer.view()
	assert.Equal(t, "menu.toml", view.SceneFile)
	assert.Equal(t, []string{"main.toml"}, view.UnsavedScenes)
	assert.True(t, used("arrow"))
	assert.Contains(t, s.readFile(), "bolt")

	at, _ := s.Undo()
	assert.Equal(t, Place{Table: "weapons", Key: "bolt"}, at)
	assert.False(t, s.viewer.view().Unsaved)
	s.Redo()
	require.NoError(t, s.Save(false))
	assert.Contains(t, s.readFile(), "arrow")
	assert.False(t, s.viewer.view().Unsaved)
}

func TestUsesFollowFiles(t *testing.T) {
	s, _ := withWeapons(t)
	require.NoError(t, s.NewScene("menu", false))
	inMain := func() (keys []string) {
		uses, err := s.Uses()
		require.NoError(t, err)
		for _, u := range uses {
			if u.At.Scene == "main.toml" {
				keys = append(keys, u.To.Name)
			}
		}
		return keys
	}
	assert.Empty(t, inMain())
	s.changeFile(`name = "Mover"`, "name = \"Mover\"\nfields = { Holds = \"wand\" }")
	assert.Equal(t, []string{"wand"}, inMain())
	assert.Equal(t, []string{"wand"}, inMain())
}

// What a placed template has from its template is not a use of its own.
func TestRenamingWhatATemplateUses(t *testing.T) {
	s, _ := withWeapons(t)
	dir := s.dir
	arena := "format = 2\n\n[[entity]]\nid = \"a\"\ntemplate = \"knight\"\n"
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "templates"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "templates", "knight.toml"), []byte("format = 1\n\n[[entity]]\nid = \"k\"\nname = \"Knight\"\n\n[[entity.component]]\ntype = \"Script\"\nname = \"Mover\"\nfields = { Holds = \"wand\" }\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenes", "arena.toml"), []byte(arena), 0o644))
	require.NoError(t, s.OpenScene("templates/knight.toml"))
	require.NoError(t, s.RenameEntry("weapons", "wand", "rod"))

	own := "\n[[entity.own]]\nscript = \"Mover\"\nfield = \"Holds\"\nvalue = \"rod\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenes", "arena.toml"), []byte(arena+own), 0o644))
	require.NoError(t, s.RenameEntry("weapons", "rod", "wand"))
	assert.Contains(t, s.viewer.view().UnsavedScenes, "arena.toml", "it has a value of its own")
}

func TestRenamingWhatNothingUses(t *testing.T) {
	s, p := withWeapons(t)
	require.NoError(t, s.RenameEntry("weapons", "wand", "rod"))
	assert.IsType(t, protocol.ChangeData{}, <-p.received)
	assert.Empty(t, p.received, "the game goes on")
}

func TestAddingParts(t *testing.T) {
	s, _ := withWeapons(t)
	bolt := Place{Table: "weapons", Key: "bolt"}
	key, err := s.AddPart("weapons", "bolt", "Levels")
	require.NoError(t, err)
	assert.Equal(t, "bolt-3", key)
	assert.Equal(t, []string{"bolt-1", "bolt-2", "bolt-3"}, s.levelsOf("bolt"))
	assert.Equal(t, []string{"bolt-1", "bolt-2", "bolt-3", "shared", "wand-1"}, s.keys("levels"))
	assert.Equal(t, int64(2), s.table("levels").Entries[2].Fields[0].Value.Int, "it is a copy of the last one")
	at, _ := s.Undo()
	assert.Equal(t, bolt, at)
	assert.Equal(t, []string{"bolt-1", "bolt-2"}, s.levelsOf("bolt"))
	assert.Len(t, s.keys("levels"), 4, "one step made both")
	assert.False(t, s.viewer.view().Unsaved)

	key, err = s.AddPart("weapons", "wand", "Turns")
	require.NoError(t, err)
	assert.Equal(t, "wand-2", key, "its own key is taken")
	_, err = s.AddPart("weapons", "nobody", "Levels")
	assert.Error(t, err)

	key, err = s.AddPart("weapons", key, "Levels")
	require.NoError(t, err)
	assert.Equal(t, "wand-2-1", key, "the list was empty")
}

func TestDuplicatingWithParts(t *testing.T) {
	s, _ := withWeapons(t)
	parts, err := s.PartsOf("weapons", "wand")
	require.NoError(t, err)
	assert.Equal(t, []Part{{"levels", "wand-1"}}, parts, "another one uses the first level too")

	key, err := s.DuplicateEntry("weapons", "wand", true)
	require.NoError(t, err)
	assert.Equal(t, "wand-2", key)
	assert.Equal(t, []string{"shared", "wand-2-1"}, s.levelsOf(key))
	assert.Equal(t, []string{"shared", "wand-1"}, s.levelsOf("wand"))
	s.Undo()
	assert.Len(t, s.keys("levels"), 4)
	assert.Len(t, s.keys("weapons"), 3)

	key, err = s.DuplicateEntry("weapons", "bolt", false)
	require.NoError(t, err)
	assert.Equal(t, []string{"bolt-1", "bolt-2"}, s.levelsOf(key))
}

// Steps can go only together: an entry and what refers to it.
func TestAStepIsCheckedAtItsEnd(t *testing.T) {
	s, _ := withWeapons(t)
	list := func(keys ...string) api.Value {
		v := api.Value{Kind: api.KindList}
		for _, k := range keys {
			v.List = append(v.List, text(k))
		}
		return v
	}
	remove := data.Remove{Table: "levels", Key: "bolt-2"}
	assert.ErrorContains(t, s.EditData(Place{}, remove), "weapons bolt, Levels, item 2")
	assert.Equal(t, []string{"bolt-1", "bolt-2", "shared", "wand-1"}, s.keys("levels"), "it is there again")
	shorter := data.SetField{Table: "weapons", Key: "bolt", Field: "Levels", Value: list("bolt-1")}
	require.NoError(t, s.EditData(Place{}, remove, shorter))
	s.Undo()
	assert.Equal(t, []string{"bolt-1", "bolt-2"}, s.levelsOf("bolt"))

	// What is wrong already may move to another place in the list.
	s.writeData("weapons.toml", "format = 1\n\n[[entry]]\nkey = \"bolt\"\nlevels = [\"bolt-1\", \"gone\"]\n")
	s.waitFor(t, "the file", func(View) bool { return len(s.keys("weapons")) == 1 })
	move := func(keys ...string) error {
		return s.EditData(Place{}, data.SetField{Table: "weapons", Key: "bolt", Field: "Levels", Value: list(keys...)})
	}
	assert.NoError(t, move("gone", "bolt-1"))
	assert.ErrorContains(t, move("gone", "lost"), `"lost"`)
}

func TestAFileThatChangesEndsWhatBuildsOnIt(t *testing.T) {
	s, _ := withWeapons(t)
	set := func(damage int64) {
		require.NoError(t, s.EditData(Place{}, data.SetField{Table: "levels", Key: "bolt-1", Field: "Damage", Value: api.Value{Kind: api.KindInt, Int: damage}}))
	}
	set(5)
	_, err := s.AddPart("weapons", "bolt", "Levels")
	require.NoError(t, err)
	set(6)
	require.NoError(t, s.Save(false))
	s.writeData("weapons.toml", weapons)
	s.waitFor(t, "the file", func(View) bool { return len(s.levelsOf("bolt")) == 2 })
	s.Undo()
	assert.Equal(t, int64(5), s.table("levels").Entries[0].Fields[0].Value.Int)
	assert.False(t, s.viewer.view().CanUndo, "the levels are not as they were before that step")
}

func TestDeleteSceneOnlyWhenUnused(t *testing.T) {
	s, p := running(t)
	p.tell(t, api.Types{Scripts: []api.ScriptType{{Name: "Mover", Fields: []api.FieldShape{
		{Name: "Next", Shape: api.Shape{Kind: api.KindString, Refers: api.SceneRef{}.RefersTo()}},
	}}}})
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Scripts) > 0 })
	next := func(name string) scene.Edit {
		return scene.SetField{Entity: s.id, Component: 0, Field: "Next", Value: text(name)}
	}
	assert.ErrorContains(t, s.DeleteScene("main.toml"), "it is the only scene")

	require.NoError(t, s.NewScene("menu", false))
	_, err := s.Add(New{})
	require.NoError(t, err)
	assert.ErrorContains(t, s.DeleteScene("main.toml"), "game settings, Start")
	require.NoError(t, s.OpenScene("main.toml"))
	require.NoError(t, s.Edit(next("menu")))
	assert.ErrorContains(t, s.DeleteScene("menu.toml"), "Next")
	assert.Contains(t, s.viewer.view().Scenes, "menu.toml")

	require.NoError(t, s.Edit(next("")))
	require.NoError(t, s.DeleteScene("menu.toml"))
	assert.Equal(t, []string{"main.toml"}, s.viewer.view().Scenes)
	require.NoError(t, s.Save(false))
	assert.NoFileExists(t, filepath.Join(filepath.Dir(s.path), "menu.toml"), "its edits are gone too")
}

func TestAnotherStartSceneFreesTheOldOne(t *testing.T) {
	s, p := running(t)
	p.tell(t, api.Types{Scripts: []api.ScriptType{{Name: "Mover"}}})
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Scripts) > 0 })
	was := s.readFile()
	require.NoError(t, s.NewScene("menu", false))
	start := data.SetField{Table: api.SettingsTable, Key: api.SettingsKey, Field: "Start", Value: text("menu")}
	require.NoError(t, s.EditData(Place{}, start))
	assert.Equal(t, "menu.toml", s.viewer.view().StartScene)

	require.NoError(t, s.OpenScene("main.toml"))
	require.NoError(t, s.Edit(s.speed(3)))
	require.NoError(t, s.DeleteScene("main.toml"))
	assert.NoFileExists(t, s.path)
	view := s.viewer.view()
	assert.Equal(t, "menu.toml", view.SceneFile, "another scene is open now")
	assert.Equal(t, []string{"menu.toml"}, view.Scenes)

	_, ok := s.Undo()
	assert.True(t, ok)
	assert.Equal(t, was, s.readFile())
	view = s.viewer.view()
	assert.Equal(t, "main.toml", view.SceneFile)
	assert.Equal(t, []string{"main.toml"}, view.UnsavedScenes, "with the edits that were not saved")
	s.Undo()
	s.Undo()
	assert.Equal(t, "main.toml", s.viewer.view().StartScene)
	assert.ErrorContains(t, s.DeleteScene("main.toml"), "game settings, Start")

	for range 3 {
		s.Redo()
	}
	assert.NoFileExists(t, s.path)
	require.NoError(t, s.Save(false))
	settings, err := os.ReadFile(filepath.Join(s.dir, api.SettingsTable))
	require.NoError(t, err)
	assert.Contains(t, string(settings), "start = \"menu\"")
}

func TestDeleteTemplateOnlyWhenNotPlaced(t *testing.T) {
	s, p := running(t)
	p.tell(t, api.Types{Scripts: []api.ScriptType{{Name: "Mover"}}})
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Scripts) > 0 })
	name := filepath.Join("templates", "tower.toml")
	require.NoError(t, s.MakeTemplate(s.id, "tower"))
	assert.ErrorContains(t, s.DeleteScene(name), "used here")
	require.NoError(t, s.Edit(scene.RemoveEntity{Entity: s.id}))
	require.NoError(t, s.DeleteScene(name))
	assert.Empty(t, s.viewer.view().Templates)
}
