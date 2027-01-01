//go:build !dev

package engine

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
)

// A packed game has all it needs, wherever it is started. Dev builds are never packed.
func TestPackedGame(t *testing.T) {
	const dir = "testdata/world"
	files := fstest.MapFS{}
	for _, part := range []string{string(data.FileOf(api.SettingsTable)), "scenes", "templates"} {
		require.NoError(t, fs.WalkDir(os.DirFS(dir), part, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			file, err := os.ReadFile(dir + "/" + path)
			files[path] = &fstest.MapFile{Data: file}
			return err
		}))
	}
	t.Cleanup(func() { Pack(nil) })
	Pack(files)
	t.Chdir(t.TempDir())
	settings, err := data.LoadSettings(gameFiles())
	require.NoError(t, err)
	g, err := newGame(settings, scripts.Host())
	require.NoError(t, err)
	require.NoError(t, g.open(settings.Start))
	id, err := g.spawn("", api.RefTo[api.TemplateRef]("enemy"), g.current.scene.Entities()[0].Transform.Position)
	require.NoError(t, err)
	assert.NotEmpty(t, id)
	require.NoError(t, g.switchScene(api.RefTo[api.SceneRef]("other")))
	assert.EqualValues(t, "scenes/other.toml", g.current.file)
	require.NoError(t, g.current.scene.Save("mine.toml"))
	assert.ErrorIs(t, g.switchScene(api.RefTo[api.SceneRef]("../mine")), fs.ErrNotExist, "it does not see other files")
}
