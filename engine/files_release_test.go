//go:build !dev

package engine

import (
	"io/fs"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
)

// A packed game has all it needs, wherever it is started. Dev builds are never packed.
func TestPackedGame(t *testing.T) {
	const dir = "testdata/world"
	files := fstest.MapFS{}
	for _, part := range []string{"scenes", "templates"} {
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
	g, err := newGame(Config{Width: 200, Height: 100, Scripts: scripts.Host(), Scene: "scenes/main.toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	require.NoError(t, g.open())
	id, err := g.spawn("", "enemy", g.current.scene.Entities()[0].Transform.Position)
	require.NoError(t, err)
	assert.NotEmpty(t, id)
	require.NoError(t, g.switchScene("other"))
	assert.Equal(t, "scenes/other.toml", g.current.file)
	require.NoError(t, g.current.scene.Save("mine.toml"))
	assert.ErrorIs(t, g.switchScene("../mine"), fs.ErrNotExist, "it does not see other files")
}
