package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

const boltLevels = "data/weapons/bolt/Levels"

var bolt = session.Place{Table: "weapons", Key: "bolt"}

// weaponView has a weapon with levels.
func weaponView(levels ...api.Value) session.View {
	level := api.Shape{Kind: api.KindString, RefersTo: "levels"}
	v := view(5)
	v.SceneFile, v.Scenes = "main.toml", []string{"main.toml", "menu.toml"}
	v.Tables = []session.Table{
		{Name: "levels", Fields: []api.FieldShape{{Name: "Damage", Shape: api.Shape{Kind: api.KindInt}}}, Entries: []api.DataEntry{
			{Key: "one", Fields: []api.Field{{Name: "Damage", Value: number(3)}}}, {Key: "two"},
		}},
		{Name: "weapons", Fields: []api.FieldShape{{Name: "Levels", Shape: api.Shape{Kind: api.KindList, Item: &level}}, {Name: "Best", Shape: level}},
			Entries: []api.DataEntry{
				{Key: "bolt", Fields: []api.Field{{Name: "Levels", Value: list(levels...)}, {Name: "Best", Value: text("two")}}},
				{Key: "wand"},
			}},
	}
	return v
}

// newWeaponScreen has a weapon open that has two levels. Another weapon uses the
// second one too.
func newWeaponScreen(t *testing.T) *screen {
	t.Helper()
	s := newScreen(t)
	s.r.uses = []session.Use{
		{Reference: data.Reference{Table: "levels", Key: "one", Path: []string{"Levels", "item 1"}}, At: bolt, In: "weapons bolt"},
		{Reference: data.Reference{Table: "levels", Key: "two", Path: []string{"Levels", "item 2"}}, At: bolt, In: "weapons bolt"},
		{Reference: data.Reference{Table: "levels", Key: "two", Path: []string{"Best"}}, At: session.Place{Table: "weapons", Key: "wand"}, In: "weapons wand"},
		{Reference: data.Reference{Table: "weapons", Key: "bolt", Path: []string{"Holds"}}, At: session.Place{Scene: "main.toml", Entity: "a"}, In: "main, Hero, Arms"},
	}
	s.show(weaponView(text("one"), text("two")))
	s.m.openTable("weapons")
	s.m.entry.Set("bolt")
	s.frame()
	return s
}

func levelsAre(keys ...string) data.Edit {
	v := api.Value{Kind: api.KindList}
	for _, k := range keys {
		v.List = append(v.List, text(k))
	}
	return data.SetField{Table: "weapons", Key: "bolt", Field: "Levels", Value: v}
}

func (s *screen) levels() *refList { return s.m.refs[boltLevels] }

func TestAListOfReferencesShowsWhatItRefersTo(t *testing.T) {
	s := newWeaponScreen(t)
	rows := s.levels().grid.Visible()
	require.Len(t, rows, 2)
	assert.Equal(t, []string{"1", "one", "", "3"}, rows[0].Cells)
	assert.Equal(t, []string{"2", "two", "weapons wand", ""}, rows[1].Cells)

	require.NoError(t, s.levels().grid.EditCell("1", "Damage"))
	s.frame()
	assert.True(t, s.m.typingInCell())
	s.typeOver(boltLevels+"::cell-editor", "7")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	assert.Equal(t, []data.Edit{data.SetField{Table: "levels", Key: "one", Field: "Damage", Value: number(7)}}, s.r.data)
	assert.Equal(t, bolt, s.r.editedAt, "undo goes to where the user was")
	assert.Error(t, s.levels().grid.EditCell("2", sharedColumn))
}

func TestChangingAListOfReferences(t *testing.T) {
	s := newWeaponScreen(t)
	focus := func() { require.NoError(t, s.ui.Focus(s.levels().rowsID())) }
	s.levels().entry.Set("2")
	s.frame()
	s.press(boltLevels + "-up")
	s.press(boltLevels + "-add")
	s.levels().entry.Set("1")
	s.frame()
	focus()
	s.ui.KeyDown(fluidui.KeyDelete, false)
	focus()
	s.shortcut(fluidui.KeyD, false)
	require.NoError(t, s.levels().set("2", refersColumn, text("one")))
	assert.Equal(t, []data.Edit{levelsAre("two", "one"), levelsAre("two"), levelsAre("one", "one", "two"), levelsAre("one", "one")}, s.r.data)
	assert.Equal(t, []string{"add part weapons bolt Levels"}, s.r.calls, "the weapon itself is not duplicated")
}

// Undo can take away the last row while it is selected.
func TestTheLastRowOfAListGoes(t *testing.T) {
	s := newWeaponScreen(t)
	s.show(weaponView(text("one"), text("two"), text("one")))
	s.levels().entry.Set("3")
	s.frame()
	s.show(weaponView(text("one"), text("two")))
	assert.Len(t, s.levels().grid.Visible(), 2)
	assert.Empty(t, s.levels().grid.Selected())
}

// The session shows the new entry before it answers.
func TestSelectsWhatWasAddedToAList(t *testing.T) {
	s := newWeaponScreen(t)
	s.r.onPart = func() { s.m.show(weaponView(text("one"), text("two"), text("one"))) }
	s.press(boltLevels + "-add")
	s.frame()
	require.Len(t, s.levels().grid.Visible(), 3)
	assert.Equal(t, "3", s.levels().grid.Selected())
}

func TestFollowingReferences(t *testing.T) {
	s := newWeaponScreen(t)
	at := func() session.Place { return session.Place{Table: s.m.table.Get(), Key: s.m.entry.Get()} }
	s.press("data/weapons/bolt/Best/8/go")
	assert.Equal(t, session.Place{Table: "levels", Key: "two"}, at())
	s.press("data/levels/two/used/1")
	assert.Equal(t, session.Place{Table: "weapons", Key: "wand"}, at())
	s.press("back")
	assert.Equal(t, session.Place{Table: "levels", Key: "two"}, at())
	s.press("back")
	assert.Equal(t, bolt, at())

	s.press("data/weapons/bolt/used/0")
	assert.Equal(t, "", s.m.table.Get(), "that one is in the scene")
	assert.Equal(t, "a", s.r.selected)

	s.m.visit(session.Place{Table: "weapons"})
	s.frame()
	s.press("back")
	assert.Equal(t, "", s.m.table.Get())
}

func TestGoingToAnotherScene(t *testing.T) {
	s := newWeaponScreen(t)
	s.m.follow(session.Place{Scene: "menu.toml", Entity: "b"})
	assert.Equal(t, []string{"open menu.toml"}, s.r.calls)
	assert.Equal(t, "b", s.r.selected)
}

func TestMakingAReferredEntry(t *testing.T) {
	s := newWeaponScreen(t)
	s.press("data/weapons/bolt/Best/8/new")
	assert.Equal(t, []string{"add part weapons bolt Best"}, s.r.calls)
}

func TestRenamingShowsTheUsesFirst(t *testing.T) {
	s := newWeaponScreen(t)
	s.r.inCode = []session.CodeLine{{File: "scripts/hero.go", Line: 3}}
	s.m.showOther()
	require.NoError(t, s.m.renameEntry("weapons", "bolt", "arrow"))
	s.frame()
	assert.Empty(t, s.r.calls)
	assert.Contains(t, s.m.question.Get(), "main, Hero, Arms, Holds")
	assert.Contains(t, s.m.question.Get(), "scripts/hero.go:3")
	s.press("renaming-go")
	assert.Equal(t, []string{"rename weapons bolt arrow"}, s.r.calls)
	assert.Equal(t, "arrow", s.m.entry.Get())

	require.NoError(t, s.m.renameEntry("weapons", "wand", "rod"))
	assert.Len(t, s.r.calls, 2, "nothing uses that one, so there is nothing to ask")
}

func TestRenamingToATakenKeyDoesNotAsk(t *testing.T) {
	s := newWeaponScreen(t)
	s.m.showOther()
	require.NoError(t, s.m.renameEntry("weapons", "bolt", "wand"))
	assert.Equal(t, []string{"rename weapons bolt wand"}, s.r.calls, "the session refuses it")
	assert.Empty(t, s.m.question.Get())
}

func TestDuplicatingAsksAboutParts(t *testing.T) {
	for answer, call := range map[string]string{
		"copying-share":  "duplicate in weapons bolt false",
		"copying-go":     "duplicate in weapons bolt true",
		"copying-cancel": "",
	} {
		s := newWeaponScreen(t)
		s.r.parts = []session.Part{{Table: "levels", Key: "one"}}
		s.m.duplicateEntry()
		s.frame()
		assert.Contains(t, s.m.question.Get(), "levels one")
		assert.Empty(t, s.r.calls)
		s.press(answer)
		if call == "" {
			assert.Empty(t, s.r.calls)
		} else {
			assert.Equal(t, []string{call}, s.r.calls)
		}
		assert.False(t, s.m.asking())
	}
}

func TestEnumerate(t *testing.T) {
	assert.Equal(t, "a", enumerate([]string{"a"}))
	assert.Equal(t, "a; b and c", enumerate([]string{"a", "b", "c"}))
	many := strings.Split("a b c d e f g h i", " ")
	assert.Equal(t, "a; b; c; d; e; f; g; h and i", enumerate(many))
	assert.Equal(t, "a; b; c; d; e; f; g; h and 2 more", enumerate(append(many, "j")))
}
