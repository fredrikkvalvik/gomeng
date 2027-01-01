package ui

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestTheUsersOwnSettingsCountInEveryGame(t *testing.T) {
	temp := func() paths.OnDisk { return paths.OnDisk(t.TempDir()) }
	folders := settings.Folders{Settings: temp(), State: temp()}
	m := NewWindow(Outside{Folders: folders}).m
	assert.Equal(t, settings.StartLayout, m.panels.first, "gomeng config shows these")
	m.loadSettings(temp())
	assert.Equal(t, settings.StartLayout, m.panels.layout.Get())

	require.NoError(t, os.WriteFile(string(folders.ConfigFile()), []byte("[panels.left]\nsize = 25\n[snapping]\nstep = 8\n"), 0o644))
	m.loadSettings(temp())
	assert.Equal(t, 25., m.panels.layout.Get().Left.Size)
	assert.Equal(t, 8., m.panel.snapping.step.size.Get())
}

func TestSettingsWithTheirOldNamesCount(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	require.NoError(t, os.Mkdir(string(dir.Join(".gomeng")), 0o755))
	require.NoError(t, os.WriteFile(string(dir.Join(".gomeng/editor.local.toml")), []byte("[snapping]\nstep-3d = 2\n[overlays]\nhide-pictures = true\n"), 0o644))
	s := settings.Of(paths.Nowhere, dir)
	assert.Empty(t, s.Problems(AllSettings))
	values := map[string]string{}
	for _, shown := range s.All(AllSettings) {
		values[shown.Name] = shown.Value
	}
	assert.Equal(t, "2", values["snapping.step_3d"])
	assert.Equal(t, "true", values["overlays.hide_pictures"])
}
