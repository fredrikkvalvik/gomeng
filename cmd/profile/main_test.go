package main

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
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
	begin := time.Now()
	before, _, err := processorTimes()
	require.NoError(t, err)
	// How much of a processor this gets depends on what else the computer does.
	for used := time.Duration(0); used < work; {
		require.Less(t, time.Since(begin), 10*time.Second, "work does not count")
		after, _, err := processorTimes()
		require.NoError(t, err)
		used = after - before
	}
	assert.GreaterOrEqual(t, time.Since(begin)*time.Duration(runtime.NumCPU()), work, "more than there was")
}

// Nothing else builds the game.
func TestTheGameBuilds(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Chdir("../..")
	folder := paths.OnDisk(t.TempDir())
	dir := folder.Join("game")
	require.NoError(t, copyGame(dir))
	program, err := project.Build(t.Context(), dir, folder.Join("built"))
	require.NoError(t, err)
	_, err = os.Stat(string(program))
	assert.NoError(t, err)
}
