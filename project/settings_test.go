package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// oldMain starts a game from before the settings had a file.
const oldMain = `package main

import (
	"github.com/fredrikkvalvik/gomeng/engine"
)

var config = engine.Config{
	Title:       "My \"Old\" Game",
	ID:          "old-abcd", // with a comment
	Version:     3,
	Width:       320,
	Height:      180,
	UnitPixels:  16,
	Filter:      engine.Smooth,
	SmallScreen: true,
	Scene:       "menu",
	Global:      "global",
	Scripts:     nil,
}

func main() { engine.Run(config) }
`

const oldSettings = `format = 1
title = "My \"Old\" Game"
playerFolder = "old-abcd"
version = 3
width = 320
height = 180
unitPixels = 16.0
filter = "smooth"
smallScreen = true
start = "menu"
global = "global"
`

func TestAnOlderGameMovesItsSettings(t *testing.T) {
	dir := folder(t, map[string]string{"main.go": oldMain})
	err := HasSettings(dir)
	assert.ErrorContains(t, err, "gomeng update")
	assert.ErrorContains(t, err, oldSettings, "to do it by hand")
	_, checked := Check(t.Context(), dir)
	assert.EqualError(t, checked, err.Error(), "gomeng check says the same")

	moved, err := moveSettings(dir)
	require.NoError(t, err)
	assert.True(t, moved)
	text, err := os.ReadFile(filepath.Join(dir, "game.toml"))
	require.NoError(t, err)
	assert.Equal(t, oldSettings, string(text))
	assert.ErrorContains(t, HasSettings(dir), "take engine.Config out of main.go")

	moved, err = moveSettings(dir)
	require.NoError(t, err)
	assert.False(t, moved, "it replaces none")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644))
	assert.NoError(t, HasSettings(dir))
}

func TestSettingsThatAreMoreThanPlainOnes(t *testing.T) {
	dir := folder(t, map[string]string{"main.go": strings.Replace(oldMain, "320", "2 * tile", 1)})
	moved, err := moveSettings(dir)
	require.NoError(t, err)
	assert.False(t, moved)
	assert.ErrorContains(t, HasSettings(dir), "Width in engine.Config is not a plain value")
	assert.ErrorContains(t, HasSettings(folder(t, map[string]string{"main.go": "package main\n"})), "has no game.toml")
}
