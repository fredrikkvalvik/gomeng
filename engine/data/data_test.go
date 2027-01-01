package data

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const monsters = `format = 1

[[entry]]
key = "ogre"
title = "Ogre"
health = 9
armor = 1.5
levels = [
  { damage = 1, hits = [1, 2] },
  { damage = 3, hits = [] },
]
size = [1.0, 2.5]

[[entry]]
key = "bat-2"
`

func TestKeepsAFileAsItIs(t *testing.T) {
	entries, err := Decode("monsters", []byte(monsters))
	require.NoError(t, err)
	require.Len(t, entries, 2)
	assert.Equal(t, api.EntryKey("ogre"), entries[0].Key)
	var names []api.FieldName
	for _, f := range entries[0].Fields {
		names = append(names, f.Name)
	}
	assert.Equal(t, []api.FieldName{"Title", "Health", "Armor", "Levels", "Size"}, names, "in the order of the file")
	assert.Equal(t, api.FieldName("Damage"), entries[0].Fields[3].Value.List[0].Fields[0].Name)
	assert.Equal(t, monsters, string(Encode("monsters", entries)))
}

func TestRefuses(t *testing.T) {
	for file, problem := range map[string]string{
		"":                                  "format 0 is not supported",
		"format = 2":                        "format 2 is not supported",
		"format = 1\nname = \"x\"":          "name does not belong here",
		"format = 1\n[[entry]]\nhealth = 1": "it has no key",
		"format = 1\n[[entry]]\nkey = \"Ogre King\"":                      "can only have",
		"format = 1\n[[entry]]\nkey = \"a\"\n[[entry]]\nkey = \"a\"":      "another entry has the same key",
		"format = 1\n[[entry]]\nkey = \"a\"\nborn = 2020-01-01T00:00:00Z": "is not supported",
		"format = 1\n[[entry]\n":                                          "line 3",
	} {
		_, err := Decode("monsters", []byte(file))
		assert.ErrorContains(t, err, problem, file)
	}
}

func TestLoad(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	game := os.DirFS(string(dir))
	tables, err := Load(game)
	require.NoError(t, err)
	assert.Empty(t, tables, "a game does not need data")

	require.NoError(t, os.Mkdir(string(Dir.OnDisk(dir)), 0o755))
	write := func(table api.TableName, text string) {
		require.NoError(t, os.WriteFile(string(FileOf(table).OnDisk(dir)), []byte(text), 0o644))
	}
	write("monsters", monsters)
	write("empty", "format = 1\n")
	tables, err = Load(game)
	require.NoError(t, err)
	require.Len(t, tables, 2)
	assert.Equal(t, api.DataTable{Name: "empty"}, tables[0])
	assert.Equal(t, api.TableName("monsters"), tables[1].Name)
	write("empty", strings.Repeat("[", 3))
	_, err = Load(game)
	assert.ErrorContains(t, err, "empty.toml")
}
