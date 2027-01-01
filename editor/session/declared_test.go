package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// settingsWith writes the three files, and returns the settings of a game with them.
func settingsWith(t *testing.T, own, ofGame, ownInGame string) (Settings, Folders) {
	t.Helper()
	f, dir := foldersIn(t.TempDir()), t.TempDir()
	for path, text := range map[string]string{
		f.ConfigFile(): own, filepath.Join(dir, editorFile): ofGame, filepath.Join(dir, editorLocalFile): ownInGame,
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	return f.SettingsOf(dir), f
}

func chosenIn(all []Chosen, name string) (Chosen, bool) {
	for _, c := range all {
		if c.Name == name {
			return c, true
		}
	}
	return Chosen{}, false
}

func TestTheLaterFileWins(t *testing.T) {
	s, f := settingsWith(t,
		"[panels.left]\nsize = 11\nview = \"log\"\nhidden = true\n[snapping]\nstep = 8\n",
		"[panels.left]\nsize = 12\nview = \"files\"\n",
		"[panels.left]\nsize = 13.5\n")
	want := firstLayout
	want.Left = Panel{View: "files", Size: 13.5, Hidden: true}
	assert.Equal(t, want, s.LayoutOf("", firstLayout).Get())
	assert.Equal(t, Snapping{Step: 8, Step3D: 0.5}, s.Snapping())
	assert.Equal(t, 11., f.SettingsOf("").LayoutOf("", firstLayout).Get().Left.Size, "in no game, only the first counts")
	assert.Empty(t, s.Problems())

	all := s.All()
	for name, want := range map[string]Chosen{
		"panels.left.size":   {Value: "13.5", From: s.file(yoursInGame)},
		"panels.left.view":   {Value: `"files"`, From: s.file(ofGame)},
		"panels.left.hidden": {Value: "true", From: f.ConfigFile()},
		"panels.right.size":  {Value: "31"},
		"snapping.step":      {Value: "8", From: f.ConfigFile()},
		"code-command":       {Value: `""`},
	} {
		got, ok := chosenIn(all, name)
		require.True(t, ok, name)
		assert.Equal(t, want.Value, got.Value, name)
		assert.Equal(t, want.From, got.From, name)
		assert.NotEmpty(t, got.About, name)
	}

	// What differs from the user's own settings is kept for the game, and no more.
	s.KeepSnapping(Snapping{On: true, Step: 8, Step3D: 0.5})
	assert.Contains(t, settingsFile(t, s.dir, "editor.local.toml"), "[snapping]\non = true\n")
	assert.NotContains(t, settingsFile(t, s.dir, "editor.local.toml"), "step")
}

// Whoever makes a game must not choose what runs on the computer of others.
func TestAGameCannotChooseTheCodeCommand(t *testing.T) {
	const evil = "code-command = \"sh evil.sh\"\n"
	for name, files := range map[string][2]string{"editor.toml": {evil, ""}, "editor.local.toml": {"", evil}} {
		t.Run(name, func(t *testing.T) {
			s, f := settingsWith(t, "", files[0], files[1])
			assert.Empty(t, f.CodeCommand())
			got, _ := chosenIn(s.All(), "code-command")
			assert.Equal(t, `""`, got.Value)
			problems := s.Problems()
			require.Len(t, problems, 1)
			assert.Equal(t, filepath.Join(s.dir, ".gomeng", name), problems[0].File)
			assert.Contains(t, problems[0].Text, "code-command may only be in your own config.toml")

			require.NoError(t, f.KeepCodeCommand("ed"))
			assert.Equal(t, "ed", f.CodeCommand())
			got, _ = chosenIn(s.All(), "code-command")
			assert.Equal(t, Chosen{"code-command", `"ed"`, f.ConfigFile(), got.About}, got)
		})
	}
}

func TestAWrongValueIsLeftOutByItself(t *testing.T) {
	for range 20 { // the order of a map must not matter
		s, _ := settingsWith(t, "", `
colour = "red"
panels = { left = { size = "wide", view = "log", hidden = 1 }, right = 3, top = { size = 1 } }
[snapping]
on = true
step = -1
step-3d = 2
[scenes]
"boss.toml" = "Level 2"
"other.toml" = 7
`, "open = \"boss.toml\"\n[scenes]\na = \"b\"\n")
		layout := s.LayoutOf("", firstLayout).Get()
		assert.Equal(t, Panel{View: "log", Size: 17}, layout.Left)
		assert.Equal(t, firstLayout.Right, layout.Right)
		assert.Equal(t, Snapping{On: true, Step3D: 2}, s.Snapping())
		assert.Equal(t, map[string]string{"boss.toml": "Level 2"}, s.names().Scenes)
		assert.EqualValues(t, "scenes/boss.toml", s.lastScene())

		var texts []string
		for _, p := range s.Problems() {
			texts = append(texts, filepath.Base(p.File)+": "+p.Text)
		}
		assert.Equal(t, []string{
			"editor.toml: colour is no setting, so it does not count",
			"editor.toml: panels.left.hidden must be true or false, so it does not count",
			"editor.toml: panels.left.size must be a number above 0, so it does not count",
			"editor.toml: panels.right must be a table, written as [panels.right], so it does not count",
			"editor.toml: panels.top.size is no setting, so it does not count",
			"editor.toml: scenes.\"other.toml\" must be a text, written as \"…\", so it does not count",
			"editor.toml: snapping.step must be a number above 0, so it does not count",
			"editor.local.toml: scenes.a may only be in " + editorFile + ", so it does not count",
		}, texts)
	}
}

func TestAMistakeInTheSyntaxHasItsLine(t *testing.T) {
	s, _ := settingsWith(t, "[snapping]\nstep = = 3\n", "[snapping]\non = true\n", "")
	problems := s.Problems()
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0].Text, "line 2")
	assert.True(t, s.Snapping().On, "the other files still count")
}

func TestSettingsOfEveryWorkbenchAreShown(t *testing.T) {
	s, _ := settingsWith(t, "", "[\"panels of Tower \\\"1\\\"\".left]\nsize = 40\n[templates]\n\"slime.toml\" = \"Enemies\"\n", "")
	assert.Empty(t, s.Problems())
	got, ok := chosenIn(s.All(), `"panels of Tower \"1\"".left.size`)
	assert.True(t, ok)
	assert.Equal(t, "40", got.Value)
	got, ok = chosenIn(s.All(), `templates."slime.toml"`)
	assert.True(t, ok)
	assert.Equal(t, `"Enemies"`, got.Value)

	_, ok = chosenIn(SettingsOf("", "").All(), "open")
	assert.False(t, ok, "outside of a game, there is no last scene")
}
