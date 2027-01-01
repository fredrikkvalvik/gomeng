package session

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// bench is a workbench beside the main one, with what it shows.
type bench struct {
	*Workbench
	*viewer
	gone chan struct{}
}

func (s *studio) openEntry(id api.DataID) *bench {
	s.t.Helper()
	b := &bench{viewer: &viewer{}, gone: make(chan struct{}, 1)}
	out := b.output()
	out.Gone = func() { b.gone <- struct{}{} }
	w, err := s.OpenEntry(id, out)
	require.NoError(s.t, err)
	b.Workbench = w
	return b
}

func damage(level api.EntryKey, n int64) data.SetField {
	return data.SetField{Table: "levels", Key: level, Field: "Damage", Value: whole(n)}
}

func (s *studio) damageOf(level api.EntryKey) int64 {
	entries := s.table("levels").Entries
	return data.ValueIn(entries[data.EntryIndex(entries, level)].Fields, "Damage").Int
}

func levelsAre(weapon api.EntryKey, keys ...api.EntryKey) data.SetField {
	v := api.Value{Kind: api.KindList}
	for _, k := range keys {
		v.List = append(v.List, text(string(k)))
	}
	return data.SetField{Table: "weapons", Key: weapon, Field: "Levels", Value: v}
}

func TestOnlyTheOwnerChangesAThing(t *testing.T) {
	s, _ := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	assert.Equal(t, []api.DataID{weaponID("bolt"), levelID("bolt-1"), levelID("bolt-2")}, bolt.owns, "with the parts that only it uses")
	assert.Same(t, bolt.Workbench, s.OwnerOf(levelID("bolt-1")))
	assert.Same(t, s.Workbench, s.OwnerOf(levelID("shared")))

	assert.Equal(t, map[api.EntryKey]string{"bolt": "the workbench of weapons bolt"}, s.table("weapons").Locked)
	for _, table := range bolt.viewer.view().Tables {
		assert.Empty(t, table.Locked)
	}
	before := s.viewer.view().Tables
	for name, edit := range map[string]data.Edit{
		"change": damage("bolt-1", 7), "delete": data.Remove{Table: "weapons", Key: "bolt"}, "move": data.Move{Table: "levels", Key: "bolt-2"},
		"rename": data.Rename{Table: "weapons", Key: "bolt", To: "bow"}, "add": data.Add{Table: "levels", Entry: api.DataEntry{Key: "bolt-2"}},
	} {
		assert.Error(t, s.EditData(Place{}, edit), name)
	}
	assert.EqualError(t, s.EditData(Place{}, damage("bolt-1", 7)), "levels bolt-1 belongs to the workbench of weapons bolt")
	assert.EqualError(t, s.RenameEntry(weaponID("bolt"), "bow"), "weapons bolt is open in its workbench")
	assert.EqualError(t, s.RenameEntry(levelID("bolt-1"), "first"), "weapons bolt is open in its workbench", "that has its key")
	_, err := s.AddPart(weaponID("bolt"), api.PathTo("Levels"))
	assert.Error(t, err)
	_, err = s.OpenEntry(weaponID("bolt"), Output{})
	assert.Error(t, err)
	assert.Equal(t, before, s.viewer.view().Tables)

	require.NoError(t, bolt.EditData(Place{}, damage("bolt-1", 7)))
	assert.Equal(t, int64(7), s.damageOf("bolt-1"), "everyone sees it")
	assert.Error(t, bolt.RenameEntry(weaponID("bolt"), "bow"), "only the main one can")

	// It can copy what it may not change.
	_, err = s.DuplicateEntry(weaponID("bolt"), true)
	assert.NoError(t, err)

	bolt.Close()
	require.NoError(t, s.RenameEntry(weaponID("bolt"), "bow"))
	assert.Empty(t, s.table("weapons").Locked)
}

func TestAWorkbenchTakesWhatIsFree(t *testing.T) {
	s, _ := withWeapons(t)
	bolt, wand := s.openEntry(weaponID("bolt")), s.openEntry(weaponID("wand"))
	assert.NoError(t, bolt.EditData(Place{}, damage("bolt-1", 3), damage("shared", 4)))
	assert.Same(t, bolt.Workbench, s.OwnerOf(levelID("shared")))
	assert.Contains(t, s.table("levels").Locked, api.EntryKey("shared"))

	// All of a step is refused if a part of it is not free.
	assert.EqualError(t, wand.EditData(Place{}, damage("wand-1", 5), damage("shared", 6)), "levels shared belongs to the workbench of weapons bolt")
	assert.Zero(t, s.damageOf("wand-1"))

	key, err := wand.AddPart(weaponID("wand"), api.PathTo("Levels"))
	require.NoError(t, err)
	assert.Same(t, wand.Workbench, s.OwnerOf(levelID(key)))
	assert.Error(t, s.EditData(Place{}, damage(key, 1)))

	bolt.Close()
	require.NoError(t, wand.EditData(Place{}, damage("shared", 6)))
}

func TestAWorkbenchCanHaveAWholeTable(t *testing.T) {
	s, _ := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	s.update(func() { bolt.own([]api.DataID{{Table: "levels"}}) })
	assert.Error(t, s.EditData(Place{}, damage("shared", 1)))
	_, err := s.AddEntry("levels")
	assert.Error(t, err)
	assert.NoError(t, bolt.EditData(Place{}, damage("shared", 1)))
}

func TestToolsAskWhoOwnsAThing(t *testing.T) {
	s, p := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	click := api.ToolCall{Act: api.ToolAct{Kind: api.ToolClick}}
	for _, try := range []bool{true, false} {
		for _, from := range []*Workbench{s.Workbench, bolt.Workbench} { // after the second one, there is nothing left to change
			want := ""
			if from == s.Workbench {
				want = "levels bolt-1 belongs to the workbench of weapons bolt"
			}
			problems := make(chan string, 1)
			from.UseTool(ToolPlace{Table: "weapons", Key: "staff"}, click, try, func(_ api.ToolAnswer, problem string) { problems <- problem })
			var asked protocol.UseTool
			for ok := false; !ok; {
				asked, ok = (<-p.received).(protocol.UseTool)
			}
			entry := func(key api.EntryKey) api.ToolEntry {
				return api.ToolEntry{Table: "levels", Key: key, Fields: []api.Field{{Name: "Damage", Value: whole(8)}}}
			}
			require.NoError(t, p.conn.Send(protocol.ToolUsed{ID: asked.ID, Answer: api.ToolAnswer{Data: []api.ToolEntry{entry("bolt-1"), entry("shared"), entry("made")}}}))
			assert.Equal(t, want, <-problems)
		}
	}
	for _, key := range []api.EntryKey{"shared", "made"} {
		assert.Equal(t, int64(8), s.damageOf(key))
		assert.Same(t, bolt.Workbench, s.OwnerOf(levelID(key)))
	}
}

// nextOf returns the next message of one kind that a game gets.
func nextOf[M protocol.Message](p *player) M {
	for {
		if m, ok := (<-p.received).(M); ok {
			return m
		}
	}
}

func TestEachWorkbenchGetsItsOwnAnswers(t *testing.T) {
	s, p := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	windows := []*Workbench{s.Workbench, bolt.Workbench}

	answers := make(chan string, 3)
	var asked []protocol.UseTool
	for i, w := range append(windows[:2:2], bolt.Workbench) { // two tools can be open in one
		w.UseTool(ToolPlace{}, api.ToolCall{}, true, func(_ api.ToolAnswer, problem string) { answers <- string(rune('a'+i)) + problem })
		asked = append(asked, nextOf[protocol.UseTool](p))
	}
	for _, a := range slices.Backward(asked) {
		require.NoError(t, p.conn.Send(protocol.ToolUsed{ID: a.ID, Problem: "!"}))
	}
	assert.Equal(t, []string{"c!", "b!", "a!"}, []string{<-answers, <-answers, <-answers})

	wanted := protocol.ShowPreview{Space: image.Pt(1, 1)}
	for i, w := range windows {
		wanted.ID, wanted.Speed = i, float64(i)
		w.ShowPreview(wanted)
		assert.Equal(t, wanted, nextOf[protocol.ShowPreview](p))
	}
	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	for i := range windows {
		assert.Equal(t, i, nextOf[protocol.ShowPreview](p).ID, "the new game does not know yet what each one shows")
		require.NoError(t, p.conn.Send(protocol.PreviewPicture{ID: i, Problem: string(rune('a' + i))}))
	}
	require.Eventually(t, func() bool { return bolt.previewPicture().Problem == "b" }, 5*time.Second, time.Millisecond)
	assert.Equal(t, "a", s.previewPicture().Problem)

	bolt.Close()
	assert.Equal(t, protocol.ShowPreview{ID: 1}, nextOf[protocol.ShowPreview](p), "the game can stop")
	assert.EqualError(t, bolt.EditData(Place{}, damage("shared", 3)), "the window is closed")
}

func TestAPreviewTriesOnlyWhatMayChange(t *testing.T) {
	s, p := withWeapons(t)
	s.openEntry(weaponID("bolt"))
	for key, want := range map[api.EntryKey]data.Edit{"bolt-1": nil, "shared": damage("shared", 4)} {
		s.ShowPreview(protocol.ShowPreview{Try: damage(key, 4)})
		assert.Equal(t, want, (<-p.received).(protocol.ShowPreview).Try)
	}
}

func TestUndoTakesWhatTheWorkbenchOwns(t *testing.T) {
	s, _ := withWeapons(t)
	require.NoError(t, s.EditData(Place{}, damage("bolt-1", 2)))
	bolt := s.openEntry(weaponID("bolt"))
	require.NoError(t, s.EditData(Place{}, damage("shared", 3)))
	require.NoError(t, bolt.EditData(Place{}, damage("bolt-2", 4)))
	require.NoError(t, s.Edit(scene.Rename{Entity: s.id, Name: "Tower"}))

	at, ok := bolt.Undo()
	assert.True(t, ok)
	assert.Equal(t, Place{Table: "levels", Key: "bolt-2"}, at)
	assert.Equal(t, int64(2), s.damageOf("bolt-2"))
	bolt.Undo()
	assert.Equal(t, int64(1), s.damageOf("bolt-1"), "also what was done before it was open")
	view := bolt.viewer.view()
	assert.False(t, view.CanUndo)
	assert.True(t, view.CanRedo)
	_, ok = bolt.Undo()
	assert.False(t, ok)

	assert.True(t, s.viewer.view().CanUndo)
	assert.False(t, s.viewer.view().CanRedo, "that belongs to the other one")
	s.Undo()
	assert.Equal(t, []string{"Square", "Child"}, s.names())
	s.Undo()
	assert.Zero(t, s.damageOf("shared"))
	assert.False(t, s.viewer.view().CanUndo)

	// A new edit clears only what its own workbench could redo.
	require.NoError(t, s.EditData(Place{}, damage("shared", 9)))
	assert.False(t, s.viewer.view().CanRedo)
	bolt.Redo()
	bolt.Redo()
	assert.Equal(t, []int64{2, 4}, []int64{s.damageOf("bolt-1"), s.damageOf("bolt-2")})
}

func TestClosingGivesTheStepsBackInTheOrderTheyWereMade(t *testing.T) {
	s, _ := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	require.NoError(t, bolt.EditData(Place{}, damage("bolt-1", 2)))
	require.NoError(t, s.EditData(Place{}, damage("shared", 3)))
	require.NoError(t, bolt.EditData(Place{}, damage("bolt-1", 4)))
	bolt.Undo()
	bolt.Undo()
	bolt.Redo() // now the first step was the last one to be done
	bolt.Redo()
	bolt.Close()
	levels := func() []int64 { return []int64{s.damageOf("bolt-1"), s.damageOf("shared")} }
	history := [][]int64{{1, 0}, {2, 0}, {2, 3}, {4, 3}}
	for i := 2; i >= 0; i-- {
		s.Undo()
		assert.Equal(t, history[i], levels())
	}
	assert.False(t, s.viewer.view().CanUndo)
	assert.False(t, s.viewer.view().Unsaved)
	for _, want := range history[1:] {
		s.Redo()
		assert.Equal(t, want, levels())
	}
}

func TestAStepOfTwoOwnersWaits(t *testing.T) {
	s, _ := withWeapons(t)
	require.NoError(t, s.EditData(Place{}, damage("bolt-1", 2)))
	require.NoError(t, s.EditData(Place{}, damage("bolt-1", 3), damage("shared", 4)))
	bolt := s.openEntry(weaponID("bolt"))

	_, ok := s.Undo()
	assert.False(t, ok)
	assert.Contains(t, s.viewer.view().Problem, "levels bolt-1 belongs to the workbench of weapons bolt")
	_, ok = bolt.Undo()
	assert.False(t, ok)
	assert.Contains(t, bolt.viewer.view().Problem, "levels shared belongs to the main window")
	assert.Equal(t, []int64{3, 4}, []int64{s.damageOf("bolt-1"), s.damageOf("shared")})

	bolt.Close()
	s.Undo()
	assert.NotContains(t, s.viewer.view().Problem, "belongs")
	assert.Equal(t, []int64{2, 0}, []int64{s.damageOf("bolt-1"), s.damageOf("shared")})
	s.Undo()
	assert.Equal(t, int64(1), s.damageOf("bolt-1"))
}

// A refused undo must not go to another scene, or forget steps that a changed template has
// made outdated.
func TestARefusedUndoTouchesNothing(t *testing.T) {
	s, _ := withWeapons(t)
	require.NoError(t, s.Edit(s.holds("staff")))
	require.NoError(t, s.RenameEntry(weaponID("staff"), "cane"))
	require.NoError(t, s.NewScene(sceneNamed("menu"), false))
	require.NoError(t, s.OpenScene(menuScene))
	s.update(func() {
		for _, st := range s.past {
			st.outdated = true
		}
	})
	cane := s.openEntry(weaponID("cane"))
	_, ok := s.Undo()
	assert.False(t, ok)
	assert.Equal(t, menuScene, s.viewer.view().SceneFile)
	assert.Len(t, s.past, 2)

	cane.Close()
	s.Undo()
	assert.Contains(t, s.keys("weapons"), api.EntryKey("staff"))
}

// The place that something comes back to can be gone by then.
func TestWhatComesBackGoesToTheEnd(t *testing.T) {
	s, _ := withWeapons(t)
	_, err := s.AddEntry("levels")
	require.NoError(t, err)
	bolt := s.openEntry(weaponID("bolt"))
	extra, err := bolt.AddPart(weaponID("bolt"), api.PathTo("Turns"))
	require.NoError(t, err)
	part, err := bolt.AddPart(weaponID("bolt"), api.PathTo("Levels"))
	require.NoError(t, err)
	require.NoError(t, bolt.EditData(Place{}, levelsAre("bolt", "bolt-1")))
	require.NoError(t, bolt.EditData(Place{}, data.Move{Table: "levels", Key: part, To: 5}))
	require.NoError(t, bolt.EditData(Place{}, data.Remove{Table: "levels", Key: part}))
	require.NoError(t, s.EditData(Place{}, data.Remove{Table: "levels", Key: "new"}))
	require.NotContains(t, s.keys("levels"), part)
	bolt.Undo()
	assert.Equal(t, part, s.keys("levels")[4], "at the end")
	assert.Empty(t, bolt.viewer.view().Problem)
	assert.Contains(t, s.keys("weapons"), extra)
}

// An undo cannot leave a reference to something that is gone, in either direction.
func TestUndoAcrossWorkbenchesKeepsReferences(t *testing.T) {
	s, _ := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	part, err := bolt.AddPart(weaponID("bolt"), api.PathTo("Levels"))
	require.NoError(t, err)
	require.NoError(t, s.EditData(Place{}, levelsAre("staff", "shared", part)))
	bolt.Undo()
	assert.Contains(t, bolt.viewer.view().Problem, "is used here:\nweapons staff, Levels, item 2")
	assert.Contains(t, s.keys("levels"), part)

	require.NoError(t, s.EditData(Place{}, levelsAre("staff", "shared")))
	bolt.Undo()
	assert.NotContains(t, s.keys("levels"), part)
	s.Undo()
	assert.Contains(t, s.viewer.view().Problem, "weapons staff, Levels, item 2 needs levels "+string(part)+", which is gone and belongs to the workbench of weapons bolt")
	assert.Equal(t, []api.EntryKey{"shared"}, s.levelsOf("staff"))

	bolt.Redo()
	s.Undo()
	assert.Equal(t, []api.EntryKey{"shared", part}, s.levelsOf("staff"))
}

func TestARefusedEditLeavesTheStepsOfOthers(t *testing.T) {
	s, p := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	require.NoError(t, s.Edit(s.speed(3)))
	told := s.change(p)
	require.NoError(t, bolt.EditData(Place{}, damage("bolt-1", 5)))
	require.NoError(t, p.conn.Send(protocol.Refused{ID: told.ID, Reason: "no"}))
	s.waitFor(t, "refused", func(v View) bool { return v.Problem == "no" })
	assert.Empty(t, bolt.viewer.view().Problem, "it was not done there")
	assert.False(t, s.viewer.view().CanUndo)
	assert.Equal(t, int64(5), s.damageOf("bolt-1"))
	bolt.Undo()
	assert.Equal(t, int64(1), s.damageOf("bolt-1"))
}

func TestAWorkbenchClosesWhenItsEntryIsGone(t *testing.T) {
	s, _ := withWeapons(t)
	bolt, wand := s.openEntry(weaponID("bolt")), s.openEntry(weaponID("wand"))
	s.writeData("weapons.toml", "format = 1\n\n[[entry]]\nkey = \"wand\"\n")
	<-bolt.gone
	assert.Same(t, s.Workbench, s.OwnerOf(levelID("bolt-1")))
	assert.Same(t, wand.Workbench, s.OwnerOf(weaponID("wand")))
	assert.Empty(t, wand.gone)
}

// Otherwise one Cmd+Z too many would close the window.
func TestUndoInAWorkbenchKeepsItsEntry(t *testing.T) {
	s, _ := withWeapons(t)
	key, err := s.DuplicateEntry(weaponID("bolt"), false)
	require.NoError(t, err)
	copied := s.openEntry(weaponID(key))
	require.NoError(t, copied.EditData(Place{}, levelsAre(key)))
	copied.Undo()
	assert.False(t, copied.viewer.view().CanUndo)
	copied.Undo()
	assert.Contains(t, s.keys("weapons"), key)
	assert.Empty(t, copied.gone)

	copied.Close()
	s.Undo()
	assert.NotContains(t, s.keys("weapons"), key)
}

func TestAWorkbenchOutlivesTheGame(t *testing.T) {
	s, p := withWeapons(t)
	bolt := s.openEntry(weaponID("bolt"))
	p.quit <- nil
	bolt.waitFor(t, "stopped", inPhase(Stopped))
	require.NoError(t, bolt.EditData(Place{}, damage("bolt-1", 5)))
	assert.Equal(t, int64(5), s.damageOf("bolt-1"))
}
