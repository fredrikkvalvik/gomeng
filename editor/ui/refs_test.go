package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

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

func TestEnumerate(t *testing.T) {
	assert.Equal(t, "a", enumerate([]string{"a"}))
	assert.Equal(t, "a; b and c", enumerate([]string{"a", "b", "c"}))
	many := strings.Split("a b c d e f g h i", " ")
	assert.Equal(t, "a; b; c; d; e; f; g; h and i", enumerate(many))
	assert.Equal(t, "a; b; c; d; e; f; g; h and 2 more", enumerate(append(many, "j")))
}
