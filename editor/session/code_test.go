package session

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodeIn(t *testing.T) {
	for text, want := range map[string]CodeLine{
		"scripts/mover.go:42:14: syntax error":                     {filepath.FromSlash("scripts/mover.go"), 42},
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
	dir := t.TempDir()
	write := func(name, code string) {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(code), 0o644))
	}
	write("scripts/a.go", "package scripts\n\nvar name = \"Hero\"\n")
	write("scripts/people/hero.go", "package people\n\n// Hero walks.\ntype Person struct{}\n\nfunc (p *Person) ScriptName() string { return \"Hero\" }\n\nfunc broken( {\n")
	write("scripts/foe.go", "package scripts\n\nfunc (Foe) ScriptName() string { return \"Foe\" }\n")
	s := &Session{dir: dir}
	at, err := s.ScriptCode("Hero")
	require.NoError(t, err)
	assert.Equal(t, CodeLine{filepath.Join("scripts", "people", "hero.go"), 4}, at, "by its name, though the file is broken")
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

func TestOpenCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644))
	s := &Session{dir: dir, log: NewLog(func([]LogLine) {})}
	require.NoError(t, s.OpenCode(`sh -c 'echo "$0" > opened' {file}:{line}`, CodeLine{"a.go", 3}))
	opened, err := os.ReadFile(filepath.Join(dir, "opened"))
	require.NoError(t, err, "it runs in the folder of the game")
	assert.Equal(t, filepath.Join(dir, "a.go")+":3\n", string(opened))

	err = s.OpenCode(`sh -c 'echo no such window >&2; exit 3'`, CodeLine{"a.go", 3})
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

func TestCodeCommandIsKept(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gomeng")
	w := NewWorkspace(dir, FromSource, Output{})
	assert.Empty(t, w.CodeCommand())
	require.NoError(t, w.KeepCodeCommand("ed {file}"))
	assert.Equal(t, "ed {file}", NewWorkspace(dir, FromSource, Output{}).CodeCommand())
}
