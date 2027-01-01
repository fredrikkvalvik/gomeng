package settings

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// writeFile writes a file as another program would, and the folders that it is in.
func writeFile(t *testing.T, path paths.OnDisk, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(string(path.Folder()), 0o755))
	require.NoError(t, os.WriteFile(string(path), []byte(text), 0o644))
}

func readFile(t *testing.T, path paths.OnDisk) string {
	t.Helper()
	text, err := os.ReadFile(string(path))
	require.NoError(t, err)
	return string(text)
}

func TestTheLocalFileCountsMore(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	s := Of("", dir)
	assert.Equal(t, 17., size.Get(s))
	assert.NoDirExists(t, string(settingsDir.OnDisk(dir)), "looking makes nothing")

	require.NoError(t, s.Share(size.To(20), hidden.To(false)))
	s.Keep(size.To(20), hidden.To(true))
	assert.Equal(t, "[panels]\n[panels.left]\nhidden = true\n", readFile(t, editorLocalFile.OnDisk(dir)), "only what is not as in the project")
	assert.Equal(t, "*.local.toml\n", readFile(t, ignoreFile.OnDisk(dir)))
	assert.Equal(t, 20., size.Get(s))
	assert.True(t, hidden.Get(s))

	// What the project changes later counts, where this computer has nothing else.
	writeFile(t, editorFile.OnDisk(dir), "[panels.left]\nsize = 25\nhidden = false\n")
	assert.Equal(t, 25., size.Get(s))
	assert.True(t, hidden.Get(s))
}

func TestSettingsKeepWhatTheyDoNotKnow(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	s := Of("", dir)
	s.Keep(on.To(true), step.To(8))
	path := editorLocalFile.OnDisk(dir)
	writeFile(t, path, "later = [1, 2]\n"+readFile(t, path))
	s.Keep(open.To("boss.toml"))
	assert.Contains(t, readFile(t, path), "later = [1, 2]")
	assert.True(t, on.Get(s))
	assert.Equal(t, 8., step.Get(s))
	assert.Equal(t, "boss.toml", open.Get(s))

	writeFile(t, path, "open = ")
	s.Keep(open.To("other.toml"))
	assert.Equal(t, "open = ", readFile(t, path), "a file with a mistake is not replaced")
	assert.Empty(t, open.Get(s))
}
