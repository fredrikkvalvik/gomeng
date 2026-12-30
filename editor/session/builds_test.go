package session

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOldBuildsAreRemoved(t *testing.T) {
	gone := exec.Command("go", "version")
	require.NoError(t, gone.Run())
	builds := t.TempDir()
	left := filepath.Join(builds, fmt.Sprintf("%d-1", gone.Process.Pid))
	mine := filepath.Join(builds, fmt.Sprintf("%d-1", os.Getpid()))
	other := filepath.Join(builds, "something-else")
	for _, dir := range []string{left, mine, other} {
		require.NoError(t, os.Mkdir(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "game-1"), nil, 0o644))
	}

	require.NoError(t, removeOldBuilds(builds))
	assert.NoDirExists(t, left)
	assert.FileExists(t, filepath.Join(mine, "game-1"), "this one still runs")
	assert.FileExists(t, filepath.Join(other, "game-1"), "it is not a build")
}

func TestClearTheCache(t *testing.T) {
	cache := Cache(filepath.Join(t.TempDir(), "gomeng"))
	size, err := cache.Size()
	require.NoError(t, err, "there is none yet")
	assert.Zero(t, size)

	gone := exec.Command("go", "version")
	require.NoError(t, gone.Run())
	put := func(path string, size int) string {
		path = filepath.Join(string(cache), path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, make([]byte, size), 0o644))
		return path
	}
	mine := put(fmt.Sprintf("builds/%d-1/game-1", os.Getpid()), 1000)
	left := put(fmt.Sprintf("builds/%d-1/game-1", gone.Process.Pid), 200)
	other := put("pictures/hero.png", 30)
	remembered := put(recentFile, 7)
	beside := filepath.Join(filepath.Dir(string(cache)), "go-build")
	require.NoError(t, os.WriteFile(beside, nil, 0o644))

	size, err = cache.Size()
	require.NoError(t, err)
	assert.Equal(t, int64(230), size)
	freed, err := cache.Clear()
	require.NoError(t, err)
	assert.Equal(t, int64(230), freed)
	assert.FileExists(t, mine, "this one still runs")
	assert.NoFileExists(t, left)
	assert.NoFileExists(t, other)
	assert.FileExists(t, beside, "that is not ours")
	assert.FileExists(t, remembered, "Windows has the state in this folder")
}
