package project

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestTheEngineOfAnExample(t *testing.T) {
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	e, err := EngineOf(t.Context(), "../examples/mover")
	require.NoError(t, err)
	assert.Equal(t, "from "+engine, e.String())
}

func TestTheEngineOfAGame(t *testing.T) {
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	replaced := folder(t, map[paths.InGame]string{
		"main.go": "package main\n",
		"go.mod":  "\nrequire " + engineModule + " v0.0.0\n\nreplace " + engineModule + " => " + engine + "\n",
	})
	e, err := EngineOf(t.Context(), replaced)
	require.NoError(t, err)
	assert.Equal(t, "from "+engine, e.String())

	_, err = EngineOf(t.Context(), folder(t, map[paths.InGame]string{"main.go": "package main\n"}))
	assert.ErrorContains(t, err, "find the engine of the game")
}
