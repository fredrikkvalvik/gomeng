package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestFoldersOfTheUser(t *testing.T) {
	home := paths.OnDisk(t.TempDir()) // a path that is absolute on this system
	of := func(system string, env map[string]paths.OnDisk) (Folders, paths.OnDisk) {
		f, old, err := foldersOn(system, func(name string) string { return string(env[name]) })
		require.NoError(t, err)
		return f, old
	}
	usual := Folders{home.Join(".config/gomeng"), home.Join(".local/state/gomeng")}

	f, old := of("darwin", map[string]paths.OnDisk{"HOME": home})
	assert.Equal(t, usual, f)
	assert.Equal(t, home.Join("Library/Application Support/gomeng"), old)
	f, old = of("linux", map[string]paths.OnDisk{"HOME": home, "XDG_CONFIG_HOME": "not/absolute"})
	assert.Equal(t, usual, f)
	assert.Equal(t, f.Settings, old)
	f, old = of("linux", map[string]paths.OnDisk{"HOME": home, "XDG_CONFIG_HOME": home.Join("c"), "XDG_STATE_HOME": home.Join("s")})
	assert.Equal(t, Folders{home.Join("c/gomeng"), home.Join("s/gomeng")}, f)
	assert.Equal(t, f.Settings, old)
	f, old = of("windows", map[string]paths.OnDisk{"AppData": home.Join("Roaming"), "LocalAppData": home.Join("Local")})
	assert.Equal(t, Folders{home.Join("Roaming/gomeng"), home.Join("Local/gomeng")}, f)
	assert.Equal(t, f.Settings, old)

	for _, system := range []string{"darwin", "linux", "windows"} {
		_, _, err := foldersOn(system, func(string) string { return "" })
		assert.ErrorContains(t, err, "not set", system)
	}
}

func TestTheFirstStartTakesOverWhatThereWas(t *testing.T) {
	for name, sameFolder := range map[string]bool{"another folder": false, "the same folder, as on Linux": true} {
		t.Run(name, func(t *testing.T) {
			f := foldersIn(paths.OnDisk(t.TempDir()))
			old := paths.OnDisk(t.TempDir()).Join("gomeng")
			if sameFolder {
				old = f.Settings
			}
			require.NoError(t, writeAs(old.Join("code-command"), "ed {file}"))
			require.NoError(t, writeAs(old.Join("recent"), []string{"/games/hop"}))
			writeFile(t, old.Join("new-games"), string(old))
			writeFile(t, old.Join("snapping"), "older")

			require.NoError(t, f.takeOver(old))
			w := NewWorkspace(f, FromSource, Output{})
			assert.Equal(t, "ed {file}", w.CodeCommand())
			assert.Equal(t, []paths.OnDisk{"/games/hop"}, w.Recent())
			assert.Equal(t, old, w.NewGamesIn())
			assert.NoFileExists(t, string(f.State.Join("snapping")))
			assert.Equal(t, "ed {file}", readAs[string](old.Join("code-command")), "the old files stay")

			require.NoError(t, f.KeepCodeCommand("vi"))
			w.remember("/games/other")
			require.NoError(t, f.takeOver(old))
			assert.Equal(t, "vi", f.CodeCommand(), "only the first time")
			assert.Equal(t, []paths.OnDisk{"/games/other", "/games/hop"}, f.recent())
		})
	}
}

func TestTakingOverNothing(t *testing.T) {
	f := foldersIn(paths.OnDisk(t.TempDir()))
	require.NoError(t, f.takeOver(paths.OnDisk(t.TempDir()).Join("gone")))
	assert.Empty(t, f.CodeCommand())
	assert.Empty(t, f.recent())
	assert.NoFileExists(t, string(f.ConfigFile()))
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
		f := foldersIn(paths.OnDisk(t.TempDir()))
		if before != "" {
			writeFile(t, f.ConfigFile(), before)
		}
		require.NoError(t, f.KeepCodeCommand(command))
		assert.Equal(t, after, readFile(t, f.ConfigFile()))
		assert.Equal(t, command, f.CodeCommand())
	}

	for _, before := range []string{"code-command = \"\"\"\nvi\"\"\"\n", "code-command = \n", "[code-command]\nx = 1\n"} {
		f := foldersIn(paths.OnDisk(t.TempDir()))
		writeFile(t, f.ConfigFile(), before)
		assert.ErrorContains(t, f.KeepCodeCommand(command), string(f.ConfigFile()))
		assert.Equal(t, before, readFile(t, f.ConfigFile()), "what the editor cannot change safely stays")
	}
}

func TestTheOtherSettingOfOnesOwnIsKeptToo(t *testing.T) {
	f := foldersIn(paths.OnDisk(t.TempDir()))
	assert.False(t, f.UpdateUnfocused())
	require.NoError(t, f.KeepCodeCommand("ed"))
	require.NoError(t, f.KeepUpdateUnfocused(true))
	assert.True(t, f.UpdateUnfocused())
	assert.Equal(t, "ed", f.CodeCommand())
	assert.Contains(t, readFile(t, f.ConfigFile()), "update-unfocused = true\n")
	require.NoError(t, f.KeepUpdateUnfocused(false))
	assert.False(t, f.UpdateUnfocused())
}

func TestEditConfig(t *testing.T) {
	f := foldersIn(paths.OnDisk(t.TempDir()))
	env := map[string]string{}
	get := func(name string) string { return env[name] }
	file := string(f.ConfigFile())
	_, err := f.EditConfig(get)
	assert.ErrorContains(t, err, file, "without any editor, it says where the file is")
	assert.FileExists(t, file)
	assert.Empty(t, f.SettingsOf("").Problems(), "the new file is a good one")

	require.NoError(t, f.KeepCodeCommand("ed -g {file}:{line}"))
	command, err := f.EditConfig(get)
	require.NoError(t, err)
	assert.Equal(t, []string{"ed", "-g", file + ":1"}, command.Args)
	env["EDITOR"] = "vi -R"
	command, err = f.EditConfig(get)
	require.NoError(t, err)
	assert.Equal(t, []string{"vi", "-R", file}, command.Args)
	env["VISUAL"] = "emacs"
	command, err = f.EditConfig(get)
	require.NoError(t, err)
	assert.Equal(t, []string{"emacs", file}, command.Args)
}
