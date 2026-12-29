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
