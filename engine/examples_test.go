package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	crowd "github.com/fredrikkvalvik/gomeng/examples/crowd/scripts"
	family "github.com/fredrikkvalvik/gomeng/examples/family/scripts"
)

func TestFamilyExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/family")
	g, err := newGame(Config{Scripts: family.Host(), Scene: "scenes/main.toml"})
	require.NoError(t, err)
	parent, child, grandchild := named(g, "Parent"), named(g, "Child"), named(g, "Grandchild")
	before := []api.Vec2{parent.Transform.Position, child.Transform.Position, grandchild.Transform.Position}
	for range 60 {
		g.step(1. / 60)
	}
	assert.NotEqual(t, before[0], parent.Transform.Position)
	assert.NotEqual(t, before[1], child.Transform.Position)
	assert.Equal(t, before[2], grandchild.Transform.Position, "it only follows")
	assert.Empty(t, logs.String())
}

func TestCrowdExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/crowd")
	g, err := newGame(Config{Scripts: crowd.Host(), Scene: "scenes/main.toml"})
	require.NoError(t, err)
	for range 3 {
		g.step(1. / 60)
	}
	assert.Len(t, g.entities(), 1001)
	assert.Empty(t, logs.String())
}

// The files must look like the editor writes them, so that saving one shows only
// the user's own changes in git.
func TestExampleFilesAreAsSaved(t *testing.T) {
	files, err := filepath.Glob("../examples/*/*/*.toml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, path := range files {
		file, err := os.ReadFile(path)
		require.NoError(t, err)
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
