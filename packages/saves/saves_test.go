package saves_test

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/packages/saves/testdata/shelf/scripts"
)

// shelf is a game that keeps things.
type shelf struct{ *gametest.Game }

func newShelf(t *testing.T) shelf {
	t.Chdir("testdata/shelf")
	return shelf{gametest.Start(t, scripts.Host())}
}

// does lets the Keeper do something, and returns what it has heard.
func (s shelf) does(what string) (heard string) {
	keeper := s.Find("Keeper")
	s.SetField(keeper, "Tune", "tune.wav")
	s.SetField(keeper, "Do", what)
	s.Step()
	s.Field(keeper, "Heard", &heard)
	return heard
}

func TestStoredValues(t *testing.T) {
	s := newShelf(t)
	assert.Equal(t, "false 0 7 [] 0 false false", s.does("recall"))
	assert.Equal(t, "false 5", s.does("count"))
	assert.Equal(t, "true true", s.does("store"))
	s.Restart()
	assert.Equal(t, "true 2 1.5 [{3}] 2 true true", s.does("recall"))
	assert.Equal(t, "true 0", s.does("count"))
	s.does("delete")
	s.does("delete")
	assert.Equal(t, "false 0 7 [] 0 false false", s.does("recall"))
	assert.Empty(t, s.Logs())
}

func TestMistakesStopTheScript(t *testing.T) {
	s := newShelf(t)
	for what, problem := range map[string]string{
		"store wrong":              "saves: func() cannot be stored",
		"store under a wrong name": `the name "values/my wins" must be a folder, a slash and a file`,
		"recall a wrong name":      `the name "values/my wins" must be a folder, a slash and a file`,
		"delete a wrong name":      `the name "values/my wins" must be a folder, a slash and a file`,
		"recall into nothing":      "saves: Recall needs a pointer to fill, not int",
	} {
		s.Restart()
		s.does(what)
		assert.Contains(t, s.Problem(), problem, what)
	}
}

// write puts a file where a value would be.
func (s shelf) write(t *testing.T, name string, format int, v api.Value) {
	t.Helper()
	path := filepath.Join(s.SaveDir(), "values", name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	file, err := os.Create(path)
	require.NoError(t, err)
	defer file.Close()
	out := gob.NewEncoder(file)
	require.NoError(t, out.Encode(format))
	require.NoError(t, out.Encode(v))
}

// Players keep what an older version of the game has stored.
func TestValuesOfAnOlderVersion(t *testing.T) {
	s := newShelf(t)
	s.write(t, "wins", 1, api.Value{Kind: api.KindInt, Int: 3})
	s.write(t, "unlocked", 1, api.Value{Kind: api.KindStruct, Fields: []api.Field{
		{Name: "Gone", Value: api.Value{Kind: api.KindInt, Int: 1}}, {Name: "Best", Value: api.Value{Kind: api.KindFloat, Float: 3}},
	}})
	assert.Equal(t, "true 3", s.does("count"))
	assert.Equal(t, "true 0 3 [] 0 false false", s.does("recall"), "what no longer fits is left out")
	assert.Empty(t, s.Logs())
}

func TestValuesThatCannotBeUsed(t *testing.T) {
	s := newShelf(t)
	s.write(t, "wins", 2, api.Value{Kind: api.KindInt, Int: 3})
	assert.Equal(t, "false 5", s.does("count"))
	assert.Contains(t, s.Logs(), "it has format 2, but this version of the game reads 1")
	s.write(t, "unlocked", 1, api.Value{Kind: api.KindInt, Int: 3})
	assert.Equal(t, "false 0 7 [] 0 false false", s.does("recall"))
	assert.Contains(t, s.Logs(), "stored value not used")
}
