package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func number(n int64) api.Value { return api.Value{Kind: api.KindInt, Int: n} }

func table(t *testing.T) []api.DataTable {
	t.Helper()
	entries, err := Decode("monsters", []byte(monsters))
	require.NoError(t, err)
	return []api.DataTable{{Name: "items"}, {Name: "monsters", Entries: entries}}
}

func TestEditsAndTheirReverse(t *testing.T) {
	bat := api.DataEntry{Key: "rat", Fields: []api.Field{{Name: "Health", Value: number(1)}}}
	for name, c := range map[string]struct {
		edit Edit
		keys []api.EntryKey
	}{
		"change a field":    {SetField{Table: "monsters", Key: "ogre", Field: "Health", Value: number(5)}, []api.EntryKey{"ogre", "bat-2"}},
		"take out a field":  {SetField{Table: "monsters", Key: "ogre", Field: "Armor"}, []api.EntryKey{"ogre", "bat-2"}},
		"a new field":       {SetField{Table: "monsters", Key: "ogre", Field: "Price", Value: number(5), At: 1}, []api.EntryKey{"ogre", "bat-2"}},
		"take out no field": {SetField{Table: "monsters", Key: "ogre", Field: "Price"}, []api.EntryKey{"ogre", "bat-2"}},
		"add":               {Add{Table: "monsters", Entry: bat, At: 1}, []api.EntryKey{"ogre", "rat", "bat-2"}},
		"remove":            {Remove{Table: "monsters", Key: "ogre"}, []api.EntryKey{"bat-2"}},
		"move down":         {Move{Table: "monsters", Key: "ogre", To: 1}, []api.EntryKey{"bat-2", "ogre"}},
		"move up":           {Move{Table: "monsters", Key: "bat-2", To: 0}, []api.EntryKey{"bat-2", "ogre"}},
		"rename":            {Rename{Table: "monsters", Key: "ogre", To: "troll"}, []api.EntryKey{"troll", "bat-2"}},
		"two together": {Together{[]Edit{
			SetField{Table: "monsters", Key: "ogre", Field: "Health", Value: number(5)}, SetField{Table: "monsters", Key: "ogre", Field: "Health", Value: number(6)},
		}}, []api.EntryKey{"ogre", "bat-2"}},
		"rename to the same": {Rename{Table: "monsters", Key: "ogre", To: "ogre"}, []api.EntryKey{"ogre", "bat-2"}},
	} {
		t.Run(name, func(t *testing.T) {
			before := table(t)
			after, undo, err := Apply(before, c.edit)
			require.NoError(t, err)
			assert.Equal(t, table(t), before, "it changed what others may have")
			var keys []api.EntryKey
			for _, e := range after[1].Entries {
				keys = append(keys, e.Key)
			}
			assert.Equal(t, c.keys, keys)
			back, redo, err := Apply(after, undo)
			require.NoError(t, err)
			assert.Equal(t, monsters, string(Encode("monsters", back[1].Entries)))
			again, _, err := Apply(back, redo)
			require.NoError(t, err)
			assert.Equal(t, after, again)
		})
	}
}

func TestATableWithoutAFile(t *testing.T) {
	after, undo, err := Apply(nil, Add{Table: "items", Entry: api.DataEntry{Key: "rope"}})
	require.NoError(t, err)
	assert.Equal(t, []api.DataTable{{Name: "items", Entries: []api.DataEntry{{Key: "rope"}}}}, after)
	back, _, err := Apply(after, undo)
	require.NoError(t, err)
	assert.Empty(t, back[0].Entries)
}

func TestEditsThatCannotBeMade(t *testing.T) {
	for problem, edit := range map[string]Edit{
		"no edit":                     nil,
		`no entry "elf"`:              Remove{Table: "monsters", Key: "elf"},
		`already is an entry "ogre"`:  Add{Table: "monsters", Entry: api.DataEntry{Key: "ogre"}},
		`already is an entry "bat-2"`: Rename{Table: "monsters", Key: "ogre", To: "bat-2"},
		"can only have":               Rename{Table: "monsters", Key: "ogre", To: "Ogre"},
		`no entry "eel"`:              Together{[]Edit{Move{Table: "monsters", Key: "ogre"}, Remove{Table: "monsters", Key: "eel"}}},
		"no place -1":                 Move{Table: "monsters", Key: "ogre", To: -1},
		"no place -2":                 Add{Table: "monsters", Entry: api.DataEntry{Key: "elf"}, At: -2},
		"no place 9":                  SetField{Table: "monsters", Key: "ogre", Field: "New", Value: number(1), At: 9},
	} {
		_, _, err := Apply(table(t), edit)
		assert.ErrorContains(t, err, problem)
	}
}

func TestAPlaceBeyondTheEndIsTheEnd(t *testing.T) {
	after, _, err := Apply(table(t), Add{Table: "monsters", Entry: api.DataEntry{Key: "elf"}, At: 9})
	require.NoError(t, err)
	assert.Equal(t, api.EntryKey("elf"), after[1].Entries[2].Key)
	after, _, err = Apply(after, Move{Table: "monsters", Key: "ogre", To: 9})
	require.NoError(t, err)
	assert.Equal(t, api.EntryKey("ogre"), after[1].Entries[2].Key)
}

func TestPlaceOf(t *testing.T) {
	shape := api.StructShape{Fields: []api.FieldShape{{Name: "Title"}, {Name: "Speed"}, {Name: "Health"}, {Name: "Last"}}}
	e := table(t)[1].Entries[0] // Title, Health, and others that the type does not have
	assert.Equal(t, 1, PlaceOf(shape, e, "Speed"))
	assert.Equal(t, len(e.Fields), PlaceOf(shape, e, "Last"))
	assert.Equal(t, 0, PlaceOf(shape, api.DataEntry{}, "Speed"))
}
