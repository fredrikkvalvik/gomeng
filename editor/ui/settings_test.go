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
	assert.Equal(t, startLayout, m.panels.kept.first, "gomeng config shows these")
	m.send(ProjectOpened{Settings: m.settingsOf(temp())})
	assert.Equal(t, startLayout, m.panels.layout.Get())

	require.NoError(t, os.WriteFile(string(folders.ConfigFile()), []byte("[panels.left]\nsize = 25\n[snapping]\nstep = 8\n"), 0o644))
	m.send(ProjectOpened{Settings: m.settingsOf(temp())})
	assert.Equal(t, 25., m.panels.layout.Get().left.size)
	assert.Equal(t, 8., m.panel.snapping.step.size.Get())
}

func TestTheLayoutOfAWorkbench(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	read := func(name paths.OnDisk) string {
		text, err := os.ReadFile(string(dir.Join(".gomeng").Join(name)))
		require.NoError(t, err)
		return string(text)
	}
	main := layoutKeeper{settings: settings.Of(paths.Nowhere, dir), first: startLayout}
	tower := main
	tower.workbench, tower.first.left = "Tower \"1\"", panel{view: "own/Costs", size: 25}
	assert.Equal(t, tower.first, tower.get(), "it has its own start")

	wide := tower.first
	wide.left.size, wide.preview = 40, 50
	tower.keep(wide)
	assert.Equal(t, "[workbenches]\n[workbenches.\"Tower \\\"1\\\"\"]\npreview = 50.0\n[workbenches.\"Tower \\\"1\\\"\".left]\nsize = 40.0\n", read("editor.local.toml"))
	assert.Equal(t, wide, tower.get())
	assert.Equal(t, startLayout, main.get())

	require.NoError(t, main.share(startLayout))
	assert.Contains(t, read("editor.toml"), "[panels.right]\nhidden = false\nsize = 31.0\nview = \"inspector\"\n", "all of it, also what is as at the start")
	hidden := startLayout
	hidden.bottom.hidden = true
	main.keep(hidden)
	assert.Equal(t, hidden, main.get())
	assert.Equal(t, startLayout, main.reset())
	assert.Equal(t, tower.first, tower.reset())
	assert.Empty(t, read("editor.local.toml"))
}

func TestSettingsWithTheirOldNamesCount(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	require.NoError(t, os.Mkdir(string(dir.Join(".gomeng")), 0o755))
	require.NoError(t, os.WriteFile(string(dir.Join(".gomeng/editor.local.toml")), []byte("[snapping]\nstep-3d = 2\n[overlays]\nhide-pictures = true\n[\"panels of Wave\".left]\nsize = 12\n"), 0o644))
	s := settings.Of(paths.Nowhere, dir)
	assert.Empty(t, s.Problems(AllSettings))
	values := map[string]string{}
	for _, shown := range s.All(AllSettings) {
		values[shown.Name] = shown.Value
	}
	assert.Equal(t, "2", values["snapping.step_3d"])
	assert.Equal(t, "true", values["overlays.hide_pictures"])
	assert.Equal(t, "12", values["workbenches.Wave.left.size"])
}
