package settings

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// These stand for the settings of a feature.
var (
	on     = New("snapping.on", false, "If it is on", AnyFile)
	step   = New("snapping.step", 16, "How far", AnyFile, Between(0.5, 100))
	step3D = New("snapping.step_3d", 0.5, "How far in 3D", AnyFile)
	form   = New("words.form", "long", "How to write", AnyFile, OneOf("short", "long"))
	marks  = NewFamily[bool]("marks.chosen.*", "If a mark is chosen", LocalOnly)
	under  = NewFamily[string]("scenes.*", "What a scene is under", ProjectOnly)
	open   = New("open", "", "What was open last", LocalOnly)

	all = slices.Concat(Old, List{on, step, step3D, form, marks, under, open})
)

// settingsWith writes the three files, and returns the settings of a game with them.
func settingsWith(t *testing.T, own, ofGame, ownInGame string) (Settings, Folders) {
	t.Helper()
	f, dir := foldersIn(paths.OnDisk(t.TempDir())), paths.OnDisk(t.TempDir())
	writeFile(t, f.ConfigFile(), own)
	writeFile(t, editorFile.OnDisk(dir), ofGame)
	writeFile(t, editorLocalFile.OnDisk(dir), ownInGame)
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
	want.Left = Panel{View: FilesView, Size: 13.5, Hidden: true}
	assert.Equal(t, want, s.LayoutOf("", firstLayout).Get())
	assert.Equal(t, 8., step.Get(s))
	assert.Equal(t, 0.5, step3D.Get(s))
	assert.Equal(t, 11., f.SettingsOf("").LayoutOf("", firstLayout).Get().Left.Size, "in no game, only the first counts")
	assert.Empty(t, s.Problems(all))

	shown := s.All(all)
	for name, want := range map[string]Chosen{
		"panels.left.size":   {Value: "13.5", From: s.file(yoursInGame)},
		"panels.left.view":   {Value: `"files"`, From: s.file(ofGame)},
		"panels.left.hidden": {Value: "true", From: f.ConfigFile()},
		"panels.right.size":  {Value: "31"},
		"snapping.step":      {Value: "8", From: f.ConfigFile()},
		"code-command":       {Value: `""`},
	} {
		got, ok := chosenIn(shown, name)
		require.True(t, ok, name)
		assert.Equal(t, want.Value, got.Value, name)
		assert.Equal(t, want.From, got.From, name)
		assert.NotEmpty(t, got.About, name)
	}

	// What differs from the user's own settings is kept for the game, and no more.
	s.Keep(on.To(true), step.To(8), step3D.To(0.5))
	assert.Contains(t, readFile(t, editorLocalFile.OnDisk(s.dir)), "[snapping]\non = true\n")
	assert.NotContains(t, readFile(t, editorLocalFile.OnDisk(s.dir)), "step")
}

// Whoever makes a game must not choose what runs on the computer of others.
func TestAGameCannotChooseTheCodeCommand(t *testing.T) {
	const evil = "code-command = \"sh evil.sh\"\n"
	for file, files := range map[paths.InGame][2]string{editorFile: {evil, ""}, editorLocalFile: {"", evil}} {
		t.Run(string(file.Base()), func(t *testing.T) {
			s, f := settingsWith(t, "", files[0], files[1])
			assert.Empty(t, f.CodeCommand())
			got, _ := chosenIn(s.All(all), "code-command")
			assert.Equal(t, `""`, got.Value)
			problems := s.Problems(all)
			require.Len(t, problems, 1)
			assert.Equal(t, file.OnDisk(s.dir), problems[0].File)
			assert.Contains(t, problems[0].Text, "code-command may only be in your own config.toml")

			require.NoError(t, f.KeepCodeCommand("ed"))
			assert.Equal(t, "ed", f.CodeCommand())
			got, _ = chosenIn(s.All(all), "code-command")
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
step_3d = 2
[scenes]
"boss.toml" = "Level 2"
"other.toml" = 7
[words]
form = "wide"
`, "open = \"boss.toml\"\n[scenes]\na = \"b\"\n")
		layout := s.LayoutOf("", firstLayout).Get()
		assert.Equal(t, Panel{View: LogView, Size: 17}, layout.Left)
		assert.Equal(t, firstLayout.Right, layout.Right)
		assert.True(t, on.Get(s))
		assert.Equal(t, 16., step.Get(s))
		assert.Equal(t, 2., step3D.Get(s))
		assert.Equal(t, "long", form.Get(s))
		assert.Equal(t, map[string]string{"boss.toml": "Level 2"}, under.Get(s))
		assert.Equal(t, "boss.toml", open.Get(s))

		var texts []string
		for _, p := range s.Problems(all) {
			texts = append(texts, string(p.File.Base())+": "+p.Text)
		}
		assert.Equal(t, []string{
			"editor.toml: colour is no setting, so it does not count",
			"editor.toml: panels.left.hidden must be true or false, so it does not count",
			"editor.toml: panels.left.size must be a number above 0, so it does not count",
			"editor.toml: panels.right must be a table, written as [panels.right], so it does not count",
			"editor.toml: panels.top.size is no setting, so it does not count",
			"editor.toml: scenes.\"other.toml\" must be a text, written as \"…\", so it does not count",
			"editor.toml: snapping.step must be a number from 0.5 to 100, so it does not count",
			"editor.toml: words.form must be \"short\" or \"long\", so it does not count",
			"editor.local.toml: scenes.a may only be in .gomeng/editor.toml, so it does not count",
		}, texts)
	}
}

func TestAMistakeInTheSyntaxHasItsLine(t *testing.T) {
	s, _ := settingsWith(t, "[snapping]\nstep = = 3\n", "[snapping]\non = true\n", "")
	problems := s.Problems(all)
	require.Len(t, problems, 1)
	assert.Contains(t, problems[0].Text, "line 2")
	assert.True(t, on.Get(s), "the other files still count")
}

func TestSettingsOfEveryWorkbenchAreShown(t *testing.T) {
	s, _ := settingsWith(t, "", "[\"panels of Tower \\\"1\\\"\".left]\nsize = 40\n[scenes]\n\"slime.toml\" = \"Enemies\"\n", "")
	assert.Empty(t, s.Problems(all))
	got, ok := chosenIn(s.All(all), `"panels of Tower \"1\"".left.size`)
	assert.True(t, ok)
	assert.Equal(t, "40", got.Value)
	got, ok = chosenIn(s.All(all), `scenes."slime.toml"`)
	assert.True(t, ok)
	assert.Equal(t, `"Enemies"`, got.Value)

	_, ok = chosenIn(Of("", "").All(all), "open")
	assert.False(t, ok, "outside of a game, there is no last scene")
}
