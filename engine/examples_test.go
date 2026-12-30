package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	_ "github.com/fredrikkvalvik/gomeng/packages/physics2d"
	_ "github.com/fredrikkvalvik/gomeng/packages/sound"
)

// exampleTypes are the components that the examples use, those of packages too.
func exampleTypes() *scene.Catalogue { return scene.EngineTypes().With(api.Components()) }

// The files must look like the editor writes them, so that saving one shows only
// the user's own changes in git.
func TestExampleFilesAreAsSaved(t *testing.T) {
	files, err := filepath.Glob("../examples/*/*/*.toml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	settings, err := filepath.Glob("../examples/*/" + api.SettingsTable)
	require.NoError(t, err)
	for _, path := range append(files, settings...) {
		if isForEditor(path) {
			continue
		}
		file, err := os.ReadFile(path)
		require.NoError(t, err)
		if table := data.NameOf(path); filepath.Base(filepath.Dir(path)) == data.Dir || table == api.SettingsTable {
			entries, err := data.Decode(table, file)
			require.NoError(t, err, path)
			assert.Equal(t, string(data.Encode(table, entries)), string(file), path)
			continue
		}
		s, warnings, err := exampleTypes().Decode(os.DirFS(filepath.Dir(filepath.Dir(path))), filepath.Base(filepath.Dir(path))+"/"+filepath.Base(path), file)
		require.NoError(t, err)
		assert.Empty(t, warnings, path)
		saved, err := s.Encode()
		require.NoError(t, err)
		assert.Equal(t, string(saved), string(file), path)
	}
}

// A game that shows nothing somewhere only warns, so look at every scene and template.
func TestExamplesHaveWhatTheyShow(t *testing.T) {
	examples, err := filepath.Glob("../examples/*/scenes")
	require.NoError(t, err)
	require.NotEmpty(t, examples)
	start, err := os.Getwd()
	require.NoError(t, err)
	for _, scenes := range examples {
		t.Chdir(filepath.Join(start, filepath.Dir(scenes)))
		tables, err := data.Load(os.DirFS("."))
		require.NoError(t, err)
		g := &game{source: os.DirFS("."), images: images{}, models: models{}, components: exampleTypes(), disk: noDisk()}
		g.useData(tables)
		files, err := filepath.Glob("*/*.toml")
		require.NoError(t, err)
		for _, path := range files {
			if filepath.Dir(path) == data.Dir || isForEditor(path) {
				continue
			}
			s, _, err := exampleTypes().Load(os.DirFS("."), path)
			require.NoError(t, err)
			for _, lack := range g.lacking(&world{scene: s}) {
				assert.NoError(t, lack.problem, "%s: entity %s", filepath.Join(scenes, path), lack.entity)
			}
		}
	}
}

// isForEditor says if a file has settings of the editor, which are there once somebody has
// opened the game in it.
func isForEditor(path string) bool { return filepath.Base(filepath.Dir(path)) == ".gomeng" }

// skipIfShort marks a test as slow.
func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}
