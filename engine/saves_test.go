package engine

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func newKeeper(t *testing.T, dir string) *hand {
	h := newHand(t, touchable("keeper", "Keeper", 50, 50))
	h.g.saves = &saves{dir: dir, values: map[string]api.Value{}}
	return h
}

func (h *hand) does(what string) {
	h.t.Helper()
	h.sets("keeper", "Do", textValue(what))
	h.sets("keeper", "Next", textValue("other"))
	h.g.step(0.1)
}

func (h *hand) hears() string {
	h.t.Helper()
	return field(h.t, h.g, h.g.Entity("keeper"), "Heard").String
}

func TestSaveGame(t *testing.T) {
	h := newKeeper(t, t.TempDir())
	logs := logged(t)
	h.does("look")
	assert.Equal(t, "false", h.hears())
	h.g.Entity("keeper").Transform.Position.X = 77
	h.g.speed = 2
	editing := h.g.editing
	h.does("save")
	assert.Nil(t, h.g.Entity("keeper"), "it went to the other scene after saving")

	t.Chdir("../..")
	next := newKeeper(t, h.g.saves.dir)
	next.does("look")
	assert.Equal(t, "true", next.hears())
	next.does("load")
	assert.Equal(t, 77.0, next.g.Entity("keeper").Transform.Position.X)
	assert.Equal(t, 2.0, next.g.speed)
	assert.EqualValues(t, 2, field(t, next.g, next.g.Entity("keeper"), "Updates").Int, "scripts go on from where they were")
	assert.Equal(t, editing, next.g.editing)
	assert.Empty(t, logs.String())

	next.does("load nothing")
	assert.NotNil(t, next.g.Entity("keeper"))
	assert.Contains(t, logs.String(), "saved game not loaded")
	next.g.step(0.1)
	assert.Equal(t, "no nothing, newer: false", next.hears())
	next.does("delete")
	next.does("delete")
	next.does("look")
	assert.Equal(t, "false", next.hears())
}

func TestStoredValues(t *testing.T) {
	h := newKeeper(t, t.TempDir())
	h.does("recall")
	assert.Equal(t, "false 0 7", h.hears())
	h.does("store")
	t.Chdir("../..")
	next := newKeeper(t, h.g.saves.dir)
	next.does("recall")
	assert.Equal(t, "true 2 1.5", next.hears())

	require.NoError(t, next.g.saves.store("unlocked", api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Gone"}, {Name: "Best", Value: number(3)}}}))
	next.does("recall")
	assert.Equal(t, "true 0 3", next.hears(), "what no longer fits is left out")
}

func TestSavesNeedAnID(t *testing.T) {
	h := newHand(t, touchable("keeper", "Keeper", 50, 50))
	logs := logged(t)
	h.does("store")
	h.does("save")
	assert.Contains(t, logs.String(), "value unlocked not stored: the game has no ID")
	assert.Contains(t, logs.String(), "game not saved")
	_, err := newSaves("../elsewhere")
	assert.ErrorContains(t, err, "must have only")
}

// A player may go back to an older version of the game, or have it on another computer.
func TestSavesOfANewerVersion(t *testing.T) {
	h := newKeeper(t, t.TempDir())
	was := h.g.settings.Version // tests share the game
	t.Cleanup(func() { h.g.settings.Version = was })
	logs := logged(t)
	loads := func(version int) string {
		t.Helper()
		h.g.settings.Version = version
		h.sets("keeper", "Heard", textValue(""))
		h.does("load")
		h.g.step(0.1)
		return h.hears()
	}
	h.g.settings.Version = 2
	require.NoError(t, h.g.saveGame("run"))
	assert.Equal(t, "no run, newer: true", loads(1))
	assert.Contains(t, logs.String(), "version 2, and this is 1")
	assert.Empty(t, loads(2))
	assert.Empty(t, loads(3), "older ones can go on")
}

func TestBrokenSaves(t *testing.T) {
	s := &saves{dir: t.TempDir(), values: map[string]api.Value{}}
	assert.Error(t, s.write("games", "../run", scene.GameState{}))
	require.NoError(t, s.write("games", "run", scene.GameState{Editing: "a"}))
	assert.Error(t, s.write("games", "run", func() {}))
	var state scene.GameState
	require.NoError(t, s.read("games", "run", &state))
	assert.Equal(t, "a", state.Editing, "a failed save leaves the old one")
	files, err := os.ReadDir(filepath.Join(s.dir, "games"))
	require.NoError(t, err)
	assert.Len(t, files, 1, "and nothing else")
	require.NoError(t, os.WriteFile(filepath.Join(s.dir, "games", "run"), []byte("junk"), 0o644))
	assert.Error(t, s.read("games", "run", &state))
}

func TestVolumesAreKept(t *testing.T) {
	s := &saves{dir: t.TempDir()}
	assert.Equal(t, volume{1, 1}, s.loadVolume())
	quiet := volume{0.5, 0}
	s.keepVolume(quiet, 0.3)
	s.keepVolume(quiet, 0.3)
	assert.Equal(t, volume{1, 1}, (&saves{dir: s.dir}).loadVolume(), "it may still change")
	s.keepVolume(quiet, 0.3)
	assert.Equal(t, quiet, (&saves{dir: s.dir}).loadVolume())
}

// Components have changed since the first format of saved games. Records and volumes
// have not, and players keep them.
func TestOldSaves(t *testing.T) {
	h := newKeeper(t, t.TempDir())
	s := h.g.saves
	old := func(kind, name string, v any) {
		t.Helper()
		path := filepath.Join(s.dir, kind, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		file, err := os.Create(path)
		require.NoError(t, err)
		defer file.Close()
		out := gob.NewEncoder(file)
		require.NoError(t, out.Encode(1))
		require.NoError(t, out.Encode(v))
	}
	old("games", "run", scene.GameState{Editing: "a"})
	old("values", "best", number(7))
	old("engine", "volume", volume{0.5, 0.25})

	assert.ErrorContains(t, h.g.loadGame("run"), "has format 1, but this version of the game reads 4")
	assert.NotNil(t, h.g.Entity("keeper"), "the game that runs stays")
	v, ok, err := s.recall("best")
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, number(7), v)
	assert.Equal(t, volume{0.5, 0.25}, s.loadVolume())

	require.NoError(t, h.g.saveGame("run"))
	assert.NoError(t, h.g.loadGame("run"))
}
