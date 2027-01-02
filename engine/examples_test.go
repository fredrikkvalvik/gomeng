package engine

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	_ "github.com/fredrikkvalvik/gomeng/packages/physics2d"
	_ "github.com/fredrikkvalvik/gomeng/packages/sound"
)

// exampleTypes are the components that the examples use, those of packages too.
func exampleTypes() *scene.Catalogue { return scene.EngineTypes().With(api.Components()) }

// The files must look like the editor writes them, so that saving one shows only
// the user's own changes in git.
func TestExampleFilesAreAsSaved(t *testing.T) {
	settings, err := filepath.Glob("../examples/*/" + string(data.FileOf(api.SettingsTable)))
	require.NoError(t, err)
	require.NotEmpty(t, settings)
	for _, path := range settings {
		dir := filepath.Dir(path)
		game := os.DirFS(dir)
		tables, err := data.Tables(game)
		require.NoError(t, err)
		for _, table := range tables {
			file, err := fs.ReadFile(game, string(data.FileOf(table)))
			require.NoError(t, err)
			entries, err := data.Decode(table, file)
			require.NoError(t, err, "%s: %s", dir, table)
			assert.Equal(t, string(data.Encode(table, entries)), string(file), "%s: %s", dir, table)
		}
		for _, path := range scenesIn(t, game) {
			file, err := fs.ReadFile(game, string(path))
			require.NoError(t, err)
			s, warnings, err := exampleTypes().Decode(game, path, file)
			require.NoError(t, err)
			assert.Empty(t, warnings, "%s: %s", dir, path)
			saved, err := s.Encode()
			require.NoError(t, err)
			assert.Equal(t, string(saved), string(file), "%s: %s", dir, path)
		}
	}
}

// scenesIn returns the files of the scenes and templates of a game.
func scenesIn(t *testing.T, game fs.FS) (files []paths.InGame) {
	for _, in := range []paths.InGame{filekind.SceneDir, filekind.TemplateDir} {
		found, err := fs.Glob(game, string(in)+"/*.toml")
		require.NoError(t, err)
		for _, file := range found {
			files = append(files, paths.NewInGame(file))
		}
	}
	require.NotEmpty(t, files)
	return files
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
		for _, path := range scenesIn(t, g.source) {
			s, _, err := exampleTypes().Load(os.DirFS("."), path)
			require.NoError(t, err)
			for _, lack := range g.lacking(&world{scene: s}) {
				assert.NoError(t, lack.problem, "%s, %s: entity %s", scenes, path, lack.entity)
			}
		}
	}
}

// skipIfShort marks a test as slow.
func skipIfShort(t testing.TB) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}
