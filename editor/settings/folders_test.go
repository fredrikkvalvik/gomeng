package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func foldersIn(dir paths.OnDisk) Folders {
	return Folders{Settings: dir.Join("settings"), State: dir.Join("state")}
}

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

			require.NoError(t, f.takeOver(old, program))
			assert.Equal(t, "ed {file}", program.Get(f.SettingsOf("")))
			assert.Equal(t, []paths.OnDisk{"/games/hop"}, f.RecentGames())
			assert.Equal(t, old, f.PlaceOfNewGames())
			assert.NoFileExists(t, string(f.State.Join("snapping")))
			assert.Equal(t, "ed {file}", readAs[string](old.Join("code-command")), "the old files stay")

			require.NoError(t, f.SettingsOf("").KeepInEveryGame(program.To("vi")))
			require.NoError(t, f.KeepRecentGames([]paths.OnDisk{"/games/other", "/games/hop"}))
			require.NoError(t, f.takeOver(old, program))
			assert.Equal(t, "vi", program.Get(f.SettingsOf("")), "only the first time")
			assert.Equal(t, []paths.OnDisk{"/games/other", "/games/hop"}, f.RecentGames())
		})
	}
}

func TestTakingOverNothing(t *testing.T) {
	f := foldersIn(paths.OnDisk(t.TempDir()))
	require.NoError(t, f.takeOver(paths.OnDisk(t.TempDir()).Join("gone"), program))
	assert.Empty(t, program.Get(f.SettingsOf("")))
	assert.Empty(t, f.RecentGames())
	assert.NoFileExists(t, string(f.ConfigFile()))
}
