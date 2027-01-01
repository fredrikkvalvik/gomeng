package engine

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func TestDisk(t *testing.T) {
	d := diskIn(paths.OnDisk(t.TempDir()))
	_, err := d.read("sound/volume")
	assert.ErrorIs(t, err, fs.ErrNotExist)
	content := []byte("loud")
	require.NoError(t, d.write("sound/volume", content))
	require.NoError(t, d.write("sound/volume", []byte("quiet")))
	content[0] = 'X'
	for _, d := range []*disk{d, diskIn(d.dir)} {
		found, err := d.read("sound/volume")
		require.NoError(t, err)
		assert.Equal(t, "quiet", string(found))
		found[0] = 'X'
		found, _ = d.read("sound/volume")
		assert.Equal(t, "quiet", string(found), "nobody changes what it has")
	}
	files, err := os.ReadDir(string(d.dir.Join("sound")))
	require.NoError(t, err)
	assert.Len(t, files, 1, "and nothing else")

	require.NoError(t, d.delete("sound/volume"))
	require.NoError(t, d.delete("sound/volume"))
	_, err = d.read("sound/volume")
	assert.ErrorIs(t, err, fs.ErrNotExist)
	for _, wrong := range []string{"volume", "../volume", "sound/..", "sound/a/b", "/volume", ""} {
		assert.ErrorContains(t, d.write(wrong, nil), "must be a folder, a slash and a file", wrong)
	}
	_, err = newDisk("../elsewhere")
	assert.ErrorContains(t, err, "must have only")
}

func TestDiskOfAPreview(t *testing.T) {
	d := noDisk()
	require.NoError(t, d.write("sound/volume", []byte("loud")))
	found, err := d.read("sound/volume")
	require.NoError(t, err)
	assert.Equal(t, "loud", string(found))
	require.NoError(t, d.delete("sound/volume"))
	_, err = d.read("sound/volume")
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestDiskForPackages(t *testing.T) {
	g := newSmall(t, "")
	logs := logged(t)
	disk := script.Loaded[script.Disk](systemGame{g})
	_, ok := disk.Read("sound/volume")
	assert.False(t, ok)
	assert.Empty(t, logs.String())
	assert.False(t, disk.Write("sound/volume", nil))
	assert.False(t, disk.Write("sound/volume", nil))
	assert.Equal(t, 1, strings.Count(logs.String(), "the game has no playerFolder in game.toml"), logs.String())

	g.disk = diskIn(paths.OnDisk(t.TempDir()))
	assert.True(t, disk.Write("sound/volume", []byte("loud")))
	found, ok := disk.Read("sound/volume")
	assert.True(t, ok)
	assert.Equal(t, "loud", string(found))
	assert.True(t, disk.Delete("sound/volume"))
	_, ok = disk.Read("sound/volume")
	assert.False(t, ok)

	const problem = `the name "volume" must be a folder, a slash and a file: "" must have only the letters a to z, digits, - and _`
	assert.PanicsWithValue(t, problem, func() { disk.Write("volume", nil) })
	assert.PanicsWithValue(t, problem, func() { disk.Read("volume") })
	assert.PanicsWithValue(t, problem, func() { disk.Delete("volume") })
}
