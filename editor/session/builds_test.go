package session

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestOldBuildsAreRemoved(t *testing.T) {
	gone := exec.Command("go", "version")
	require.NoError(t, gone.Run())
	builds := paths.OnDisk(t.TempDir())
	left := builds.Join(buildOf(gone.Process.Pid))
	mine := builds.Join(buildOf(os.Getpid()))
	other := builds.Join("something-else")
	for _, dir := range []paths.OnDisk{left, mine, other} {
		writeFile(t, dir.Join("game-1"), "")
	}

	require.NoError(t, removeOldBuilds(builds))
	assert.NoDirExists(t, string(left))
	assert.FileExists(t, string(mine.Join("game-1")), "this one still runs")
	assert.FileExists(t, string(other.Join("game-1")), "it is not a build")
}

// buildOf returns the folder that a process makes its first build in.
func buildOf(process int) paths.OnDisk { return paths.OnDisk(fmt.Sprintf("%d-1", process)) }

func TestClearTheCache(t *testing.T) {
	cache := Cache{paths.OnDisk(t.TempDir()).Join("gomeng")}
	size, err := cache.Size()
	require.NoError(t, err, "there is none yet")
	assert.Zero(t, size)

	gone := exec.Command("go", "version")
	require.NoError(t, gone.Run())
	put := func(path paths.OnDisk, size int) string {
		path = cache.Dir.Join(path)
		writeFile(t, path, strings.Repeat("x", size))
		return string(path)
	}
	mine := put(buildsFolder.Join(buildOf(os.Getpid())).Join("game-1"), 1000)
	left := put(buildsFolder.Join(buildOf(gone.Process.Pid)).Join("game-1"), 200)
	other := put("pictures/hero.png", 30)
	remembered := put(settings.Folders{}.Remembered()[0], 7)
	beside := cache.Dir.Folder().Join("go-build")
	writeFile(t, beside, "")

	size, err = cache.Size()
	require.NoError(t, err)
	assert.Equal(t, int64(230), size)
	freed, err := cache.Clear()
	require.NoError(t, err)
	assert.Equal(t, int64(230), freed)
	assert.FileExists(t, mine, "this one still runs")
	assert.NoFileExists(t, left)
	assert.NoFileExists(t, other)
	assert.FileExists(t, string(beside), "that is not ours")
	assert.FileExists(t, remembered, "Windows has the state in this folder")
}
