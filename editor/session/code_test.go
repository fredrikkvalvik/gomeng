package session

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestCodeIn(t *testing.T) {
	for text, want := range map[string]CodeLine{
		"scripts/mover.go:42:14: syntax error":                     {paths.Here.Join("scripts/mover.go"), 42},
		"the game does not build: # game\n./main.go:3:1: expected": {"main.go", 3},
		"error=\"scripts not loaded: walker.go:31: oops\"":         {"walker.go", 31},
	} {
		at, ok := CodeIn(text)
		assert.True(t, ok, text)
		assert.Equal(t, want, at)
	}
	for _, text := range []string{"script panic: oops", "mover.go is new", "at 10:42"} {
		_, ok := CodeIn(text)
		assert.False(t, ok, text)
	}
}

func TestScriptCode(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	write := func(name paths.OnDisk, code string) { writeFile(t, dir.Join(name), code) }
	write("scripts/a.go", "package scripts\n\nvar name = \"Hero\"\n")
	write("scripts/people/hero.go", "package people\n\n// Hero walks.\ntype Person struct{}\n\nfunc (p *Person) ScriptName() string { return \"Hero\" }\n\nfunc broken( {\n")
	write("scripts/foe.go", "package scripts\n\nfunc (Foe) ScriptName() string { return \"Foe\" }\n")
	s := &Session{dir: dir}
	at, err := s.ScriptCode("Hero")
	require.NoError(t, err)
	assert.Equal(t, CodeLine{paths.Here.Join("scripts/people/hero.go"), 4}, at, "by its name, though the file is broken")
	at, err = s.ScriptCode("Foe")
	require.NoError(t, err)
	assert.Equal(t, 3, at.Line, "its type is in another file")
	_, err = s.ScriptCode("Nobody")
	assert.ErrorContains(t, err, "Nobody is not in the code")
}

func TestCodeCommand(t *testing.T) {
	at := CodeLine{"/my games/hop/scripts/a.go", 7}
	for command, want := range map[string][]string{
		"code -g {file}:{line}":           {"code", "-g", "/my games/hop/scripts/a.go:7"},
		"open":                            {"open", "/my games/hop/scripts/a.go"},
		` "/my tools/ed"  +{line} {file}`: {"/my tools/ed", "+7", "/my games/hop/scripts/a.go"},
		`C:\ed.exe {file}`:                {`C:\ed.exe`, "/my games/hop/scripts/a.go"},
		`sh -c 'a "$0"' {name} {project} "" {file}`: {"sh", "-c", `a "$0"`, "hop", "/my games/hop", "", "/my games/hop/scripts/a.go"},
	} {
		words, err := codeCommand(command, "/my games/hop", at)
		require.NoError(t, err, command)
		assert.Equal(t, want, words)
	}
	_, err := codeCommand(" ", "/hop", at)
	assert.ErrorContains(t, err, "no command")
	_, err = codeCommand("ed 'x", "/hop", at)
	assert.ErrorContains(t, err, "without another one")
}

// Whoever makes a game must not choose what runs on the computer of others.
func TestAGameCannotChooseTheCodeCommand(t *testing.T) {
	none := func(string) string { return "" }
	for _, name := range []string{"code_command", "code-command"} {
		for _, file := range []paths.OnDisk{".gomeng/editor.toml", ".gomeng/editor.local.toml"} {
			t.Run(name+" in "+string(file.Base()), func(t *testing.T) {
				f, dir := foldersIn(paths.OnDisk(t.TempDir())), paths.OnDisk(t.TempDir())
				writeFile(t, dir.Join(file), name+" = \"sh evil.sh\"\n")
				s := f.SettingsOf(dir)
				assert.Empty(t, CodeCommand.Get(s))
				_, err := EditConfig(f, none)
				require.Error(t, err)
				problems := s.Problems(settings.List{CodeCommand})
				require.Len(t, problems, 1)
				assert.Equal(t, dir.Join(file), problems[0].File)
				assert.Contains(t, problems[0].Text, "code_command may only be in your own config.toml")

				require.Error(t, s.Share(CodeCommand.To("sh evil.sh")), "the editor does not write it there either")
				for _, own := range []string{"code_command = \"ed\"\n", "code-command = \"ed\"\n"} {
					writeFile(t, f.ConfigFile(), own)
					assert.Equal(t, "ed", CodeCommand.Get(s))
					shown := s.All(settings.List{CodeCommand})
					require.Len(t, shown, 1)
					assert.Equal(t, settings.Chosen{Name: "code_command", Value: `"ed"`, From: f.ConfigFile(), About: shown[0].About}, shown[0])
					command, err := EditConfig(f, none)
					require.NoError(t, err)
					assert.Equal(t, "ed", command.Args[0])
				}
			})
		}
	}
}

func TestEditConfig(t *testing.T) {
	f := foldersIn(paths.OnDisk(t.TempDir()))
	env := map[string]string{}
	get := func(name string) string { return env[name] }
	file := string(f.ConfigFile())
	_, err := EditConfig(f, get)
	assert.ErrorContains(t, err, file, "without any editor, it says where the file is")
	assert.FileExists(t, file)
	assert.Empty(t, f.SettingsOf("").Problems(nil), "the new file is a good one")

	require.NoError(t, f.SettingsOf("").KeepInEveryGame(CodeCommand.To("ed -g {file}:{line}")))
	command, err := EditConfig(f, get)
	require.NoError(t, err)
	assert.Equal(t, []string{"ed", "-g", file + ":1"}, command.Args)
	env["EDITOR"] = "vi -R"
	command, err = EditConfig(f, get)
	require.NoError(t, err)
	assert.Equal(t, []string{"vi", "-R", file}, command.Args)
	env["VISUAL"] = "emacs"
	command, err = EditConfig(f, get)
	require.NoError(t, err)
	assert.Equal(t, []string{"emacs", file}, command.Args)
}

func TestOpenCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	dir := paths.OnDisk(t.TempDir())
	writeFile(t, dir.Join("a.go"), "package a\n")
	s := &Session{dir: dir, log: NewLog(func([]LogLine) {})}
	require.NoError(t, s.OpenCode(`sh -c 'echo "$0" > opened' {file}:{line}`, CodeLine{"a.go", 3}))
	opened := readFile(t, dir.Join("opened")) // it runs in the folder of the game
	assert.Equal(t, string(dir.Join("a.go"))+":3\n", opened)

	err := s.OpenCode(`sh -c 'echo no such window >&2; exit 3'`, CodeLine{"a.go", 3})
	assert.ErrorContains(t, err, "no such window")
	var logged []string
	for _, line := range s.log.lines {
		logged = append(logged, line.Text)
	}
	assert.Contains(t, logged[0], "Opening code with: sh -c ")
	assert.Contains(t, logged[len(logged)-1], "no such window")
	assert.Error(t, s.OpenCode("no-such-editor", CodeLine{"a.go", 3}))
	assert.Error(t, s.OpenCode("sh", CodeLine{"gone.go", 3}))
}
