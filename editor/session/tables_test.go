package session

import (
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const cards = "format = 1\n\n[[entry]]\nkey = \"shot\"\ntower = \"archer\"\n"

// madeUp has the types of a game with towers, and cards that build them.
var madeUp = api.Types{
	Data:    []api.DataType{{Name: "cards", Struct: 0}, {Name: "towers", Struct: 1}},
	Scripts: []api.ScriptType{{Name: "Mover", Fields: []api.FieldShape{{Name: "Builds", Shape: towerShape}}}},
	Structs: []api.StructShape{
		{Fields: []api.FieldShape{{Name: "Tower", Shape: towerShape}}},
		{Fields: []api.FieldShape{{Name: "Range", Shape: api.Shape{Kind: api.KindFloat}}, {Name: "Damage", Shape: api.Shape{Kind: api.KindInt}}}},
	},
}

var towerShape = refShape("towers")

func refShape(table api.TableName) api.Shape {
	return api.Shape{Kind: api.KindString, Refers: table.Kind()}
}

func text(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }

func setRange(value float64) data.SetField {
	return data.SetField{Table: "towers", Key: "archer", Field: "Range", Value: float(value)}
}

// withData returns a session with a tower and a card, and a game that has told the
// types.
func withData(t *testing.T) (*studio, *player) {
	t.Helper()
	s, p := running(t)
	s.writeData("towers.toml", towers)
	<-p.received
	s.writeData("cards.toml", cards)
	<-p.received
	s.tellTypes(p)
	return s, p
}

func (s *studio) tellTypes(p *player) {
	s.t.Helper()
	p.tell(s.t, madeUp)
	s.waitFor(s.t, "the types", func(v View) bool { return len(v.Types.Data) > 0 && s.table("cards").ReadOnly == "" })
}

func (s *studio) table(name api.TableName) Table {
	for _, t := range s.viewer.view().Tables {
		if t.Name == name {
			return t
		}
	}
	return Table{}
}

func (s *studio) keys(table api.TableName) []api.EntryKey {
	return keysOf([]api.DataTable{{Entries: s.table(table).Entries}})
}

func (s *studio) readData(name paths.OnDisk) string {
	s.t.Helper()
	return readFile(s.t, s.dir.Join("data").Join(name))
}

func TestEditingData(t *testing.T) {
	s, p := withData(t)
	require.NoError(t, s.EditData(Place{}, setRange(2.5)))
	assert.Equal(t, protocol.ChangeData{Edit: setRange(2.5)}, <-p.received)
	view := s.viewer.view()
	assert.True(t, view.Unsaved)
	assert.Empty(t, view.UnsavedScenes)
	assert.Equal(t, towers, s.readData("towers.toml"))

	scene := s.readFile()
	require.NoError(t, s.Save(false))
	assert.False(t, s.viewer.view().Unsaved)
	want := "format = 1\n\n[[entry]]\nkey = \"archer\"\nrange = 2.5\ndamage = 2\n"
	assert.Equal(t, want, s.readData("towers.toml"), "the new field has the place that it has in the type")
	assert.Equal(t, scene, s.readFile())
	files, err := os.ReadDir(string(s.dir.Join("data")))
	require.NoError(t, err)
	assert.Len(t, files, 2, "nothing but the data is left")

	require.NoError(t, s.EditData(Place{}, setRangeToNothing()))
	require.NoError(t, s.Save(false))
	assert.Equal(t, towers, s.readData("towers.toml"))
}

func setRangeToNothing() data.SetField {
	return data.SetField{Table: "towers", Key: "archer", Field: "Range"}
}

func TestATypeWithoutAFileGetsOne(t *testing.T) {
	s, p := running(t)
	s.tellTypes(p)
	assert.False(t, s.viewer.view().Unsaved)
	key, err := s.AddEntry("cards")
	require.NoError(t, err)
	assert.Equal(t, api.EntryKey("new"), key)
	require.NoError(t, s.Save(false))
	assert.Equal(t, "format = 1\n\n[[entry]]\nkey = \"new\"\n", s.readData("cards.toml"))
	_, err = os.Stat(string(s.dir.Join("data/towers.toml")))
	assert.ErrorIs(t, err, os.ErrNotExist, "nobody has changed that one")
}

func TestKeysOfNewEntries(t *testing.T) {
	s, _ := withData(t)
	for range 2 {
		_, err := s.AddEntry("towers")
		require.NoError(t, err)
	}
	for _, original := range []api.EntryKey{"archer", "archer-2", "new"} {
		_, err := s.DuplicateEntry(api.DataID{Table: "towers", Key: original}, false)
		require.NoError(t, err)
	}
	assert.Equal(t, []api.EntryKey{"archer", "archer-2", "archer-3", "new", "new-3", "new-2"}, s.keys("towers"))
	_, err := s.DuplicateEntry(api.DataID{Table: "towers", Key: "nobody"}, false)
	assert.ErrorContains(t, err, "nobody")
}

func TestValuesThatDoNotFitAreRefused(t *testing.T) {
	s, p := withData(t)
	for problem, edit := range map[string]data.Edit{
		"must be a number":        data.SetField{Table: "towers", Key: "archer", Field: "Range", Value: text("far")},
		`no "nobody" in towers`:   data.SetField{Table: "cards", Key: "shot", Field: "Tower", Value: text("nobody")},
		"there is no field Color": data.SetField{Table: "towers", Key: "archer", Field: "Color", Value: text("red")},
		"no data named spells":    data.SetField{Table: "spells", Key: "fire", Field: "Cost", Value: text("1")},
		`no entry "elf"`:          data.SetField{Table: "towers", Key: "elf", Field: "Range", Value: float(1)},
	} {
		assert.ErrorContains(t, s.EditData(Place{}, edit), problem)
	}
	assert.Empty(t, p.received)
	assert.False(t, s.viewer.view().CanUndo)
}

func TestUndoAcrossSceneAndData(t *testing.T) {
	s, p := withData(t)
	s.rename("Tower")
	require.NoError(t, s.EditData(Place{}, setRange(2)))
	require.NoError(t, s.EditData(Place{}, data.Rename{Table: "cards", Key: "shot", To: "bolt"}))
	for range 3 {
		<-p.received
	}
	type travel struct {
		at Place
		ok bool
	}
	undo := func() (to travel) { to.at, to.ok = s.Undo(); return to }
	redo := func() (to travel) { to.at, to.ok = s.Redo(); return to }

	assert.Equal(t, travel{Place{Table: "cards", Key: "shot"}, true}, undo())
	assert.Equal(t, protocol.ChangeData{Edit: data.Rename{Table: "cards", Key: "bolt", To: "shot"}}, <-p.received)
	assert.Equal(t, travel{Place{Table: "towers", Key: "archer"}, true}, undo())
	assert.IsType(t, protocol.ChangeData{}, <-p.received)
	assert.Equal(t, []string{"Tower", "Child"}, s.names())
	assert.Equal(t, travel{Place{}, true}, undo())
	assert.IsType(t, protocol.Change{}, <-p.received)
	assert.Equal(t, travel{}, undo(), "there is nothing left")
	assert.False(t, s.viewer.view().Unsaved)

	redo()
	assert.Equal(t, []string{"Tower", "Child"}, s.names())
	assert.Equal(t, travel{Place{Table: "towers", Key: "archer"}, true}, redo())
	assert.Equal(t, travel{Place{Table: "cards", Key: "bolt"}, true}, redo())
	assert.Equal(t, []api.EntryKey{"bolt"}, s.keys("cards"))

	// Data does not lead back to another scene, but an edit there does.
	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
	assert.Equal(t, []paths.InGame{mainScene}, s.viewer.view().UnsavedScenes)
	undo()
	undo()
	assert.Equal(t, menuScene, s.viewer.view().SceneFile)
	assert.Equal(t, []api.EntryKey{"shot"}, s.keys("cards"))
	undo()
	assert.Equal(t, mainScene, s.viewer.view().SceneFile)
	assert.Equal(t, travel{}, undo())
}

func TestAnEntryInUseStays(t *testing.T) {
	s, _ := withData(t)
	builds := func(tower string) scene.Edit {
		return scene.SetField{Entity: s.id, Component: 0, Field: "Builds", Value: text(tower)}
	}
	require.NoError(t, s.NewTemplate(templateNamed("enemy")))
	added, err := s.Add(New{})
	require.NoError(t, err)
	mover := scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: text("Mover")}}}
	require.NoError(t, s.Edit(scene.AddComponent{Entity: added, Component: mover}))
	require.NoError(t, s.Edit(scene.SetField{Entity: added, Field: "Builds", Value: text("archer")}))
	require.NoError(t, s.Save(false))
	require.NoError(t, s.OpenScene(mainScene))
	require.NoError(t, s.Edit(builds("archer"))) // it is not saved

	for _, edit := range []data.Edit{data.Remove{Table: "towers", Key: "archer"}, data.Rename{Table: "towers", Key: "archer", To: "bow"}} {
		err = s.EditData(Place{}, edit)
		for _, use := range []string{"cards shot, Tower", "main, Square, Mover, Builds", "enemy, Entity, Mover, Builds"} {
			assert.ErrorContains(t, err, use)
		}
	}

	// An entry that is used by now cannot be undone, but that does not lose the step.
	key, err := s.AddEntry("towers")
	require.NoError(t, err)
	used := "format = 1\n\n[[entry]]\nkey = \"shot\"\ntower = \"" + string(key) + "\"\n"
	s.writeData("cards.toml", used)
	s.waitFor(t, "the other card", func(View) bool { return s.table("cards").Entries[0].Fields[0].Value.String == string(key) })
	at, ok := s.Undo()
	assert.True(t, ok)
	assert.Equal(t, Place{Table: "towers", Key: key}, at)
	view := s.viewer.view()
	assert.Contains(t, view.Problem, "cards shot, Tower")
	assert.True(t, view.CanUndo)
	assert.Equal(t, []api.EntryKey{"archer", key}, s.keys("towers"))
	s.writeData("cards.toml", cards)
	s.waitFor(t, "the first card", func(View) bool { return s.table("cards").Entries[0].Fields[0].Value.String == "archer" })
	s.Undo()
	assert.Equal(t, []api.EntryKey{"archer"}, s.keys("towers"))
}

func TestAnEntryThatUsesItselfCanGo(t *testing.T) {
	s, p := running(t)
	chain := madeUp
	chain.Data = []api.DataType{{Name: "towers", Struct: 0}} // whose field Tower is a tower
	p.tell(t, chain)
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Data) > 0 })
	key, err := s.AddEntry("towers")
	require.NoError(t, err)
	require.NoError(t, s.EditData(Place{}, data.SetField{Table: "towers", Key: key, Field: "Tower", Value: text(string(key))}))
	assert.Error(t, s.EditData(Place{}, data.Rename{Table: "towers", Key: key, To: "bow"}))
	assert.NoError(t, s.EditData(Place{}, data.Remove{Table: "towers", Key: key}))
}

func TestADataFileThatChangesOnDisk(t *testing.T) {
	s, p := withData(t)
	const cannon = "format = 1\n\n[[entry]]\nkey = \"cannon\"\n"
	require.NoError(t, s.EditData(Place{}, setRange(2)))
	require.NoError(t, s.EditData(Place{}, data.Rename{Table: "cards", Key: "shot", To: "bolt"}))
	s.Undo()
	for range 3 {
		<-p.received
	}
	// The cards have no unsaved edits, so they are loaded, and only their history ends.
	s.writeData("cards.toml", cannon)
	loaded := (<-p.received).(protocol.LoadData)
	assert.Equal(t, []api.EntryKey{"cannon", "archer"}, keysOf(loaded.Tables))
	assert.Equal(t, []api.Field{{Name: "Range", Value: float(2)}}, inData(loaded.Tables)[1].Fields[:1], "unsaved edits to another table stay")
	view := s.waitFor(t, "the cards", func(View) bool { return s.keys("cards")[0] == "cannon" })
	assert.False(t, view.CanRedo)
	assert.True(t, view.CanUndo)

	// The towers do, so somebody has to decide. Until then, nothing is written.
	key, err := s.AddEntry("cards")
	require.NoError(t, err)
	s.writeData("towers.toml", cannon)
	assert.ErrorIs(t, s.Save(false), ErrChangedOnDisk)
	assert.Equal(t, cannon, s.readData("cards.toml"))
	s.waitFor(t, "the question", func(v View) bool {
		return assert.ObjectsAreEqual("towers.toml has changed on disk, and you have unsaved edits. Save to choose which to keep.", v.Problem)
	})

	require.NoError(t, s.Revert())
	assert.Equal(t, []api.EntryKey{"cannon"}, s.keys("towers"))
	assert.Equal(t, []api.EntryKey{"cannon", key}, s.keys("cards"), "that file has not changed")
	assert.True(t, s.viewer.view().Unsaved)

	_, err = s.AddEntry("towers")
	require.NoError(t, err)
	s.writeData("towers.toml", towers)
	require.NoError(t, s.Save(true))
	assert.Contains(t, s.readData("towers.toml"), "cannon")
	assert.Contains(t, s.readData("cards.toml"), key)
	assert.False(t, s.viewer.view().Unsaved)
}

func TestAFileThatCannotBeRead(t *testing.T) {
	const broken = "format = 1\n[[entry\n"
	s, p := withData(t)
	require.NoError(t, s.EditData(Place{}, setRange(2)))
	<-p.received
	s.writeData("towers.toml", broken)
	s.waitFor(t, "read-only", func(View) bool { return s.table("towers").ReadOnly == "towers.toml cannot be read" })
	assert.Equal(t, []api.EntryKey{"archer"}, s.keys("towers"), "it shows what was there before")
	assert.Error(t, s.EditData(Place{}, setRange(3)))
	s.Undo()
	assert.True(t, s.viewer.view().CanUndo, "the step waits until the file is repaired")

	key, err := s.AddEntry("cards")
	require.NoError(t, err)
	for _, replace := range []bool{false, true} {
		assert.ErrorContains(t, s.Save(replace), "your edits to towers are not saved")
		assert.Equal(t, broken, s.readData("towers.toml"))
	}
	assert.Contains(t, s.readData("cards.toml"), key, "the others are saved")

	s.writeData("towers.toml", towers)
	s.waitFor(t, "repaired", func(v View) bool { return s.table("towers").ReadOnly == "" && v.Problem == "" })
	s.Undo()
	assert.Equal(t, []api.EntryKey{"shot"}, s.keys("cards"))
	s.Undo()
	assert.False(t, s.table("towers").Entries[0].Fields[0].Name == "Range")
}

func TestOneBrokenFileKeepsNoOtherFromLoading(t *testing.T) {
	s, p := running(t)
	s.writeData("cards.toml", "")
	s.writeData("towers.toml", towers)
	assert.Equal(t, []api.EntryKey{"archer"}, keysOf((<-p.received).(protocol.LoadData).Tables))
	view := s.waitFor(t, "both", func(v View) bool { return len(v.Tables) == 3 && v.Problem != "" })
	assert.Contains(t, view.Problem, "cards.toml")
	assert.NotEmpty(t, s.table("cards").ReadOnly, "an empty file cannot be read either")
}

func TestARebuiltGameKeepsUnsavedData(t *testing.T) {
	s, _ := withData(t)
	_, err := s.AddEntry("towers")
	require.NoError(t, err)

	// Edits from before the state is taken are in Begin. Those from then on come after.
	s.meanwhile = func() {
		_, err := s.AddEntry("towers")
		assert.NoError(t, err)
		assert.NoError(t, s.Edit(s.speed(3)))
	}
	s.launcher.edited <- struct{}{}
	p := <-s.players
	assert.Equal(t, []api.EntryKey{"shot", "archer", "new"}, keysOf(p.begin.Data))
	loaded, ok := (<-p.received).(protocol.LoadData)
	require.True(t, ok)
	assert.Equal(t, []api.EntryKey{"shot", "archer", "new", "new-2"}, keysOf(loaded.Tables))
	assert.IsType(t, protocol.Select{}, <-p.received)
	assert.IsType(t, protocol.Play{}, <-p.received)
	assert.Equal(t, s.speed(3), s.change(p).Edit)
	s.waitFor(t, "running", func(v View) bool { return !v.Rebuilding })
	assert.Empty(t, p.received, "an edit must not count twice")

	_, err = s.AddEntry("towers")
	require.NoError(t, err)
	assert.IsType(t, protocol.ChangeData{}, <-p.received)
}

func TestDataWithoutAGame(t *testing.T) {
	s, p := withData(t)
	p.quit <- nil
	s.waitFor(t, "stopped", inPhase(Stopped))
	require.NoError(t, s.EditData(Place{}, setRange(2)), "the types are still known")
	s.launcher.builds <- errors.New("main.go:3: syntax error")
	s.Run()
	s.waitFor(t, "the build error", func(v View) bool { return v.Phase == Stopped && v.Problem != "" })
	require.NoError(t, s.EditData(Place{}, setRange(3)))
	require.NoError(t, s.Save(false))
	assert.Contains(t, s.readData("towers.toml"), "range = 3.0")
	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, float(3), inData(p.begin.Data)[1].Fields[0].Value)
}

func TestDataIsReadOnlyUntilAGameHasRun(t *testing.T) {
	s, _ := running(t)
	s.writeData("towers.toml", towers+"size = [2, 1]\n")
	s.waitFor(t, "the towers", func(v View) bool { return s.table("towers").Name != "" })
	table := s.table("towers")
	assert.NotEmpty(t, table.ReadOnly)
	assert.Equal(t, []api.FieldShape{
		{Name: "Damage", Shape: api.Shape{Kind: api.KindInt}},
		{Name: "Size", Shape: api.Shape{Kind: api.KindList, Item: &api.Shape{}}},
	}, table.Fields)
	_, err := s.AddEntry("towers")
	assert.EqualError(t, err, table.ReadOnly)
}

func TestAStepOfTwoDocuments(t *testing.T) {
	s, _ := withData(t)
	do := func(to api.EntryKey) (err error) {
		s.update(func() {
			err = s.do(&step{do: []documentEdit{
				sceneEdit{s.scene, scene.Rename{Entity: s.id, Name: "Bow"}},
				tableEdit{s.data.tables[0], data.Rename{Table: "cards", Key: "shot", To: to}},
			}})
		})
		return err
	}
	assert.Error(t, do("Not a key"))
	assert.Equal(t, []string{"Square", "Child"}, s.names(), "nothing has changed if one of them fails")
	require.NoError(t, do("bow"))
	s.Undo()
	assert.Equal(t, []string{"Square", "Child"}, s.names())
	assert.Equal(t, []api.EntryKey{"shot"}, s.keys("cards"))
}

func TestASheetThatASpriteUsesStays(t *testing.T) {
	s, p := running(t)
	s.writeData("sheets.toml", "format = 1\n\n[[entry]]\nkey = \"hero\"\n")
	<-p.received
	types := api.Types{Data: []api.DataType{{Name: api.SheetTable}}, Structs: []api.StructShape{{}}}
	p.tell(t, types)
	s.waitFor(t, "the types", func(v View) bool { return len(v.Types.Data) > 0 && s.table(api.SheetTable).ReadOnly == "" })

	entity, err := s.Add(New{})
	require.NoError(t, err)
	require.NoError(t, s.Edit(scene.AddComponent{Entity: entity, Component: scene.ComponentData{
		Type: "Sprite", Fields: []api.Field{{Name: "Sheet", Value: text("hero")}},
	}}))
	require.NoError(t, s.Edit(scene.AddComponent{Entity: entity, Component: scene.ComponentData{Type: "Transform3D"}})) // it has other kinds of fields
	err = s.EditData(Place{}, data.Remove{Table: api.SheetTable, Key: "hero"})
	assert.ErrorContains(t, err, "main, Entity, Sprite, Sheet")
}
