package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// The files must look like the editor writes them, so that saving one shows only
// the user's own changes in git.
func TestExampleFilesAreAsSaved(t *testing.T) {
	files, err := filepath.Glob("../examples/*/*/*.toml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, path := range files {
		file, err := os.ReadFile(path)
		require.NoError(t, err)
		if filepath.Base(filepath.Dir(path)) == data.Dir {
			entries, err := data.Decode(file)
			require.NoError(t, err, path)
			assert.Equal(t, string(data.Encode(entries)), string(file), path)
			continue
		}
		s, warnings, err := scene.Decode(file)
		require.NoError(t, err)
		assert.Empty(t, warnings, path)
		saved, err := s.Encode()
		require.NoError(t, err)
		assert.Equal(t, string(saved), string(file), path)
	}
}

// skipIfShort marks a test as slow.
func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}
