package settings

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

var firstLayout = Layout{Left: Panel{View: ProjectView, Size: 17}, Right: Panel{View: InspectorView, Size: 30}, Bottom: Panel{View: FilesView, Size: 30}}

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
	s := Of("", dir).LayoutOf("", firstLayout)
	assert.Equal(t, firstLayout, s.Get())
	assert.NoDirExists(t, string(settingsDir.OnDisk(dir)), "looking makes nothing")

	shared := firstLayout
	shared.Left.Size, shared.Bottom.View = 20, "data/towers"
	require.NoError(t, s.Share(shared))
	mine := shared
	mine.Bottom.Hidden = true
	s.Keep(mine)
	assert.Equal(t, "[panels]\n[panels.bottom]\nhidden = true\n", readFile(t, editorLocalFile.OnDisk(dir)), "only what is not as in the project")
	assert.Equal(t, "*.local.toml\n", readFile(t, ignoreFile.OnDisk(dir)))
	assert.Equal(t, mine, s.Get())

	tower := Of("", dir).LayoutOf("Tower \"1\"", firstLayout)
	assert.Equal(t, firstLayout, tower.Get(), "every workbench has its own")
	wide := firstLayout
	wide.Left.Size = 40
	tower.Keep(wide)
	assert.Equal(t, wide, tower.Get())
	assert.Equal(t, firstLayout, tower.Reset())

	// What the project changes later counts, where this computer has nothing else.
	writeFile(t, editorFile.OnDisk(dir), "[panels.left]\nsize = 25\n[panels.bottom]\nhidden = false\n")
	now := s.Get()
	assert.Equal(t, 25., now.Left.Size)
	assert.True(t, now.Bottom.Hidden)

	now = s.Reset()
	assert.Equal(t, 25., now.Left.Size)
	assert.False(t, now.Bottom.Hidden)
	assert.NotContains(t, readFile(t, editorLocalFile.OnDisk(dir)), "panels")
}

func TestHowAColorIsWritten(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	s := Of("", dir)
	assert.Equal(t, RGBA, s.Colors().Numbers)
	s.KeepColors(Colors{Numbers: HSLA})
	assert.Equal(t, HSLA, s.Colors().Numbers)
	s.KeepColors(Colors{Numbers: RGBA})
	assert.NotContains(t, readFile(t, editorLocalFile.OnDisk(dir)), "colors")

	s.KeepColors(Colors{Numbers: "cmyk"})
	assert.Equal(t, RGBA, s.Colors().Numbers, "a way that there is not")
}

func TestSettingsKeepWhatTheyDoNotKnow(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	s := Of("", dir)
	s.KeepSnapping(Snapping{On: true, Step: 8, Step3D: 0.5})
	path := editorLocalFile.OnDisk(dir)
	writeFile(t, path, "later = [1, 2]\n"+readFile(t, path))
	s.KeepScene("scenes/boss.toml")
	assert.Contains(t, readFile(t, editorLocalFile.OnDisk(dir)), "later = [1, 2]")
	assert.Equal(t, Snapping{On: true, Step: 8, Step3D: 0.5}, s.Snapping())
	assert.EqualValues(t, "scenes/boss.toml", s.LastScene())
	assert.Contains(t, readFile(t, editorLocalFile.OnDisk(dir)), "open = \"boss.toml\"")

	writeFile(t, path, "open = ")
	s.KeepScene("scenes/other.toml")
	assert.Equal(t, "open = ", readFile(t, editorLocalFile.OnDisk(dir)), "a file with a mistake is not replaced")
	assert.Empty(t, s.LastScene())
}
