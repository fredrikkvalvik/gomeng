package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/project"
)

func TestChoose(t *testing.T) {
	all, err := choose("")
	require.NoError(t, err)
	assert.Equal(t, situations, all)
	one, err := choose("effect")
	require.NoError(t, err)
	assert.Equal(t, situations[3:], one)
	_, err = choose("nothing")
	assert.ErrorContains(t, err, "idle|playing|selected|effect")
}

func TestProcessorTimes(t *testing.T) {
	const work = 30 * time.Millisecond
	before, _, err := processorTimes()
	require.NoError(t, err)
	for end := time.Now().Add(2 * work); time.Now().Before(end); {
	}
	after, _, err := processorTimes()
	require.NoError(t, err)
	assert.Greater(t, after-before, work)
}

// Nothing else builds the game.
func TestTheGameBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Chdir("../..")
	folder := t.TempDir()
	dir := filepath.Join(folder, "game")
	require.NoError(t, copyGame(dir))
	program, err := project.Build(t.Context(), dir, folder, "built")
	require.NoError(t, err)
	_, err = os.Stat(program)
	assert.NoError(t, err)
}
