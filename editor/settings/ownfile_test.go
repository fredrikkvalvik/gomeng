package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestOnlyTheLineOfASettingChanges(t *testing.T) {
	const command = `code -g "{file}":{line}`
	line := `code_command = "code -g \"{file}\":{line}"`
	for before, after := range map[string]string{
		"":                                     line + "\n",
		"# Mine\n\n[panels.left]\nsize = 20\n": "# Mine\n\n" + line + "\n[panels.left]\nsize = 20\n",
		"# Of the panel\n[panels.left]\n":      line + "\n# Of the panel\n[panels.left]\n",
		"# Mine\r\ncode_command = 'a # b'  # the best\r\n[snapping]  # often\r\non = true\r\n": "# Mine\r\n" + line + "  # the best\r\n[snapping]  # often\r\non = true\r\n",
		// The line gets the new name, and the others stay as they are.
		"update-unfocused = true # two screens\n\ncode-command = 'vi' # old\n[snapping]\nstep-3d = 2\n": "update-unfocused = true # two screens\n\n" + line + " # old\n[snapping]\nstep-3d = 2\n",
		"code-command = 'old'\ncode_command = 'new'\n":                                                  "code-command = 'old'\n" + line + "\n",
	} {
		f := foldersIn(paths.OnDisk(t.TempDir()))
		if before != "" {
			writeFile(t, f.ConfigFile(), before)
		}
		s := f.SettingsOf(paths.Nowhere)
		require.NoError(t, s.KeepInEveryGame(program.To(command)), before)
		assert.Equal(t, after, readFile(t, f.ConfigFile()))
		assert.Equal(t, command, program.Get(s))
	}
}

func TestWhatCannotBeChangedSafelyStays(t *testing.T) {
	for _, before := range []string{"code_command = \"\"\"\nvi\"\"\"\n", "code-command = \"\"\"\nvi\"\"\"\n", "code_command = \n", "[code_command]\nx = 1\n"} {
		f := foldersIn(paths.OnDisk(t.TempDir()))
		writeFile(t, f.ConfigFile(), before)
		err := f.SettingsOf(paths.Nowhere).KeepInEveryGame(always.To(true), program.To("ed"))
		assert.ErrorContains(t, err, string(f.ConfigFile()))
		assert.Equal(t, before, readFile(t, f.ConfigFile()), "not even the other setting is written")
	}

	f := foldersIn(paths.OnDisk(t.TempDir()))
	s := f.SettingsOf(paths.Nowhere)
	assert.ErrorContains(t, s.KeepInEveryGame(step.To(8)), "cannot change snapping.step", "it is in a table")
	assert.ErrorContains(t, s.KeepInEveryGame(open.To("boss")), "open may only be in .gomeng/editor.local.toml")
	assert.NoFileExists(t, string(f.ConfigFile()))
}

func TestSettingsForEveryGameAreKept(t *testing.T) {
	f := foldersIn(paths.OnDisk(t.TempDir()))
	s := f.SettingsOf(paths.Nowhere)
	require.NoError(t, s.KeepInEveryGame(program.To(""), always.To(false)))
	assert.NoFileExists(t, string(f.ConfigFile()), "nothing has changed")
	require.NoError(t, s.KeepInEveryGame(program.To("ed"), always.To(true)))
	assert.Equal(t, "update_unfocused = true\ncode_command = \"ed\"\n", readFile(t, f.ConfigFile()))
	require.NoError(t, s.KeepInEveryGame(program.To("ed"), always.To(false)))
	assert.Equal(t, "ed", program.Get(s))
	assert.False(t, always.Get(s))
}
