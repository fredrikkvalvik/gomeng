package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var firstLayout = Layout{Left: Panel{View: "project", Size: 17}, Right: Panel{View: "inspector", Size: 30}, Bottom: Panel{View: "files", Size: 30}}

func settingsFile(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".gomeng", name))
	require.NoError(t, err)
	return string(data)
}

func TestTheLocalFileCountsMore(t *testing.T) {
	dir := t.TempDir()
	s := SettingsOf("", dir).LayoutOf("", firstLayout)
	assert.Equal(t, firstLayout, s.Get())
	assert.NoDirExists(t, filepath.Join(dir, ".gomeng"), "looking makes nothing")

	shared := firstLayout
	shared.Left.Size, shared.Bottom.View = 20, "data/towers"
	require.NoError(t, s.Share(shared))
	mine := shared
	mine.Bottom.Hidden = true
	s.Keep(mine)
	assert.Equal(t, "[panels]\n[panels.bottom]\nhidden = true\n", settingsFile(t, dir, "editor.local.toml"), "only what is not as in the project")
	assert.Equal(t, "*.local.toml\n", settingsFile(t, dir, ".gitignore"))
	assert.Equal(t, mine, s.Get())

	tower := SettingsOf("", dir).LayoutOf("Tower \"1\"", firstLayout)
	assert.Equal(t, firstLayout, tower.Get(), "every workbench has its own")
	wide := firstLayout
	wide.Left.Size = 40
	tower.Keep(wide)
	assert.Equal(t, wide, tower.Get())
	assert.Equal(t, firstLayout, tower.Reset())

	// What the project changes later counts, where this computer has nothing else.
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gomeng", "editor.toml"), []byte("[panels.left]\nsize = 25\n[panels.bottom]\nhidden = false\n"), 0o644))
	now := s.Get()
	assert.Equal(t, 25., now.Left.Size)
	assert.True(t, now.Bottom.Hidden)

	now = s.Reset()
	assert.Equal(t, 25., now.Left.Size)
	assert.False(t, now.Bottom.Hidden)
	assert.NotContains(t, settingsFile(t, dir, "editor.local.toml"), "panels")
}

func TestHowAColorIsWritten(t *testing.T) {
	dir := t.TempDir()
	s := SettingsOf("", dir)
	assert.Equal(t, RGBA, s.Colors().Numbers)
	s.KeepColors(Colors{Numbers: HSLA})
	assert.Equal(t, HSLA, s.Colors().Numbers)
	s.KeepColors(Colors{Numbers: RGBA})
	assert.NotContains(t, settingsFile(t, dir, "editor.local.toml"), "colors")

	s.KeepColors(Colors{Numbers: "cmyk"})
	assert.Equal(t, RGBA, s.Colors().Numbers, "a way that there is not")
}

func TestSettingsKeepWhatTheyDoNotKnow(t *testing.T) {
	dir := t.TempDir()
	s := SettingsOf("", dir)
	s.KeepSnapping(Snapping{On: true, Step: 8, Step3D: 0.5})
	path := filepath.Join(dir, ".gomeng", "editor.local.toml")
	require.NoError(t, os.WriteFile(path, []byte("later = [1, 2]\n"+settingsFile(t, dir, "editor.local.toml")), 0o644))
	s.keepScene("scenes/boss.toml")
	assert.Contains(t, settingsFile(t, dir, "editor.local.toml"), "later = [1, 2]")
	assert.Equal(t, Snapping{On: true, Step: 8, Step3D: 0.5}, s.Snapping())
	assert.EqualValues(t, "scenes/boss.toml", s.lastScene())
	assert.Contains(t, settingsFile(t, dir, "editor.local.toml"), "open = \"boss.toml\"")

	require.NoError(t, os.WriteFile(path, []byte("open = "), 0o644))
	s.keepScene("scenes/other.toml")
	assert.Equal(t, "open = ", settingsFile(t, dir, "editor.local.toml"), "a file with a mistake is not replaced")
	assert.Empty(t, s.lastScene())
}
