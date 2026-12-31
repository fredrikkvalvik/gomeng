package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFoldersOfTheUser(t *testing.T) {
	home := t.TempDir() // a path that is absolute on this system
	of := func(system string, env map[string]string) (Folders, string) {
		f, old, err := foldersOn(system, func(name string) string { return env[name] })
		require.NoError(t, err)
		return f, old
	}
	usual := Folders{filepath.Join(home, ".config", "gomeng"), filepath.Join(home, ".local", "state", "gomeng")}

	f, old := of("darwin", map[string]string{"HOME": home})
	assert.Equal(t, usual, f)
	assert.Equal(t, filepath.Join(home, "Library", "Application Support", "gomeng"), old)
	f, old = of("linux", map[string]string{"HOME": home, "XDG_CONFIG_HOME": "not/absolute"})
	assert.Equal(t, usual, f)
	assert.Equal(t, f.Settings, old)
	f, old = of("linux", map[string]string{"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, "c"), "XDG_STATE_HOME": filepath.Join(home, "s")})
	assert.Equal(t, Folders{filepath.Join(home, "c", "gomeng"), filepath.Join(home, "s", "gomeng")}, f)
	assert.Equal(t, f.Settings, old)
	f, old = of("windows", map[string]string{"AppData": filepath.Join(home, "Roaming"), "LocalAppData": filepath.Join(home, "Local")})
	assert.Equal(t, Folders{filepath.Join(home, "Roaming", "gomeng"), filepath.Join(home, "Local", "gomeng")}, f)
	assert.Equal(t, f.Settings, old)

	for _, system := range []string{"darwin", "linux", "windows"} {
		_, _, err := foldersOn(system, func(string) string { return "" })
		assert.ErrorContains(t, err, "not set", system)
	}
}

func TestTheFirstStartTakesOverWhatThereWas(t *testing.T) {
	for name, sameFolder := range map[string]bool{"another folder": false, "the same folder, as on Linux": true} {
		t.Run(name, func(t *testing.T) {
			f := foldersIn(t.TempDir())
			old := filepath.Join(t.TempDir(), "gomeng")
			if sameFolder {
				old = f.Settings
			}
			require.NoError(t, writeAs(filepath.Join(old, "code-command"), "ed {file}"))
			require.NoError(t, writeAs(filepath.Join(old, "recent"), []string{"/games/hop"}))
			require.NoError(t, os.WriteFile(filepath.Join(old, "new-games"), []byte(old), 0o644))
			require.NoError(t, os.WriteFile(filepath.Join(old, "snapping"), []byte("older"), 0o644))

			require.NoError(t, f.takeOver(old))
			w := NewWorkspace(f, FromSource, Output{})
			assert.Equal(t, "ed {file}", w.CodeCommand())
			assert.Equal(t, []string{"/games/hop"}, w.Recent())
			assert.Equal(t, old, w.NewGamesIn())
			assert.NoFileExists(t, filepath.Join(f.State, "snapping"))
			assert.Equal(t, "ed {file}", readAs[string](filepath.Join(old, "code-command")), "the old files stay")

			require.NoError(t, f.KeepCodeCommand("vi"))
			w.remember("/games/other")
			require.NoError(t, f.takeOver(old))
			assert.Equal(t, "vi", f.CodeCommand(), "only the first time")
			assert.Equal(t, []string{"/games/other", "/games/hop"}, f.recent())
		})
	}
}

func TestTakingOverNothing(t *testing.T) {
	f := foldersIn(t.TempDir())
	require.NoError(t, f.takeOver(filepath.Join(t.TempDir(), "gone")))
	assert.Empty(t, f.CodeCommand())
	assert.Empty(t, f.recent())
	assert.NoFileExists(t, f.ConfigFile())
}

func TestTheCodeCommandIsKept(t *testing.T) {
	const command = `code -g "{file}":{line}`
	line := `code-command = "code -g \"{file}\":{line}"`
	for before, after := range map[string]string{
		"":                                     line + "\n",
		"# Mine\n\n[panels.left]\nsize = 20\n": "# Mine\n\n" + line + "\n[panels.left]\nsize = 20\n",
		"# Of the panel\n[panels.left]\n":      line + "\n# Of the panel\n[panels.left]\n",
		"# Mine\r\ncode-command = 'a # b'  # the best\r\n[snapping]  # often\r\non = true\r\n": "# Mine\r\n" + line + "  # the best\r\n[snapping]  # often\r\non = true\r\n",
	} {
		f := foldersIn(t.TempDir())
		require.NoError(t, os.MkdirAll(f.Settings, 0o755))
		if before != "" {
			require.NoError(t, os.WriteFile(f.ConfigFile(), []byte(before), 0o644))
		}
		require.NoError(t, f.KeepCodeCommand(command))
		now, err := os.ReadFile(f.ConfigFile())
		require.NoError(t, err)
		assert.Equal(t, after, string(now))
		assert.Equal(t, command, f.CodeCommand())
	}

	for _, before := range []string{"code-command = \"\"\"\nvi\"\"\"\n", "code-command = \n", "[code-command]\nx = 1\n"} {
		f := foldersIn(t.TempDir())
		require.NoError(t, os.MkdirAll(f.Settings, 0o755))
		require.NoError(t, os.WriteFile(f.ConfigFile(), []byte(before), 0o644))
		assert.ErrorContains(t, f.KeepCodeCommand(command), f.ConfigFile())
		now, err := os.ReadFile(f.ConfigFile())
		require.NoError(t, err)
		assert.Equal(t, before, string(now), "what the editor cannot change safely stays")
	}
}

func TestTheOtherSettingOfOnesOwnIsKeptToo(t *testing.T) {
	f := foldersIn(t.TempDir())
	assert.False(t, f.UpdateUnfocused())
	require.NoError(t, f.KeepCodeCommand("ed"))
	require.NoError(t, f.KeepUpdateUnfocused(true))
	assert.True(t, f.UpdateUnfocused())
	assert.Equal(t, "ed", f.CodeCommand())
	now, err := os.ReadFile(f.ConfigFile())
	require.NoError(t, err)
	assert.Contains(t, string(now), "update-unfocused = true\n")
	require.NoError(t, f.KeepUpdateUnfocused(false))
	assert.False(t, f.UpdateUnfocused())
}

func TestEditConfig(t *testing.T) {
	f := foldersIn(t.TempDir())
	env := map[string]string{}
	get := func(name string) string { return env[name] }
	_, err := f.EditConfig(get)
	assert.ErrorContains(t, err, f.ConfigFile(), "without any editor, it says where the file is")
	assert.FileExists(t, f.ConfigFile())
	assert.Empty(t, f.SettingsOf("").Problems(), "the new file is a good one")

	require.NoError(t, f.KeepCodeCommand("ed -g {file}:{line}"))
	command, err := f.EditConfig(get)
	require.NoError(t, err)
	assert.Equal(t, []string{"ed", "-g", f.ConfigFile() + ":1"}, command.Args)
	env["EDITOR"] = "vi -R"
	command, err = f.EditConfig(get)
	require.NoError(t, err)
	assert.Equal(t, []string{"vi", "-R", f.ConfigFile()}, command.Args)
	env["VISUAL"] = "emacs"
	command, err = f.EditConfig(get)
	require.NoError(t, err)
	assert.Equal(t, []string{"emacs", f.ConfigFile()}, command.Args)
}
