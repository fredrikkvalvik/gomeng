package data

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const settings = `format = 1
title = "Mine"
playerFolder = "my-game"
version = 3
width = 320
height = 180
unitPixels = 16.0
wholeSteps = true
start = "menu"
global = "all/global"
`

func gameWith(settings string) fstest.MapFS {
	return fstest.MapFS{string(FileOf(api.SettingsTable)): {Data: []byte(settings)}}
}

func TestSettings(t *testing.T) {
	want := api.GameSettings{Title: "Mine", PlayerFolder: "my-game", Version: 3, Width: 320, Height: 180, UnitPixels: 16, Filter: api.Crisp, WholeSteps: true,
		Start: api.RefTo[api.SceneRef]("menu"), Global: api.RefTo[api.SceneRef]("all/global")}
	got, err := LoadSettings(gameWith(settings))
	require.NoError(t, err)
	assert.Equal(t, want, got)
	file, err := EncodeSettings(want)
	require.NoError(t, err)
	assert.Equal(t, settings, string(file))

	tables, err := Load(gameWith(settings))
	require.NoError(t, err)
	require.Len(t, tables, 1)
	assert.Equal(t, settings, string(Encode(tables[0].Name, tables[0].Entries)))

	got, err = LoadSettings(gameWith("format = 1\n"))
	require.NoError(t, err)
	assert.Equal(t, api.NewGameSettings(), got)
}

func TestWrongSettings(t *testing.T) {
	for file, problem := range map[string]string{
		"width = 0":                  "Width: it must be a number from 1 up, not 0",
		"unitPixels = 0":             "UnitPixels: it must be a number more than 0, not 0",
		"playerFolder = \"My Game\"": "PlayerFolder: \"My Game\" must have only the letters a to z",
		"title = 4":                  "Title: it must be text",
		"filter = \"sharp\"":         "it must be one of crisp, smooth",
		"color = 1":                  "there is no field Color",
		"[[entry]]\nkey=\"a\"":       "there is no field Entry",
	} {
		_, err := LoadSettings(gameWith("format = 1\n" + file))
		assert.ErrorContains(t, err, problem, file)
	}
	_, err := LoadSettings(fstest.MapFS{})
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

// Other tables are in another directory, also one that has the same name.
func TestFileOfSettings(t *testing.T) {
	for table, file := range map[api.TableName]paths.InGame{api.SettingsTable: "game.toml", "game": "data/game.toml", "enemies": "data/enemies.toml"} {
		assert.Equal(t, file, FileOf(table))
		assert.Equal(t, table, NameOf(file))
	}
}
