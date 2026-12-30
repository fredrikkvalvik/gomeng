package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gomeng runs the program with arguments, and returns what it says.
func gomeng(args ...string) (out, problems string, err error) {
	var said, complained bytes.Buffer
	program := newProgram()
	program.SetOut(&said)
	program.SetErr(&complained)
	program.SetArgs(args)
	err = program.Execute()
	return said.String(), complained.String(), err
}

func TestEveryCommandIsExplained(t *testing.T) {
	var names []string
	for _, c := range newProgram().Commands() {
		names = append(names, c.Name())
		assert.NotEmpty(t, c.Short, c.Name())
		assert.Contains(t, c.Example, "gomeng "+c.Name())
		for _, below := range c.Commands() {
			assert.NotEmpty(t, below.Short, below.CommandPath())
			assert.Contains(t, below.Example, below.CommandPath())
		}
	}
	assert.Equal(t, []string{"new", "edit", "run"}, names[:3], "in the order one needs them")
	out, _, err := gomeng()
	assert.NoError(t, err)
	assert.Contains(t, out, "Make a small game in a new folder")
}

func TestMistakes(t *testing.T) {
	_, problems, err := gomeng("eidt")
	assert.Error(t, err)
	assert.Contains(t, problems, "Did you mean this?\n\tedit")

	out, problems, err := gomeng("run", "a", "b")
	assert.Error(t, err)
	assert.Contains(t, out+problems, "gomeng run [folder]", "how to use it")

	out, problems, err = gomeng("check", "../../examples")
	assert.Error(t, err)
	assert.Contains(t, problems, "there is no Gomeng game here")
	assert.NotContains(t, out+problems, "Usage:", "it was used rightly")
}

func TestCommandsFindTheGame(t *testing.T) {
	t.Chdir("../../examples/mover/scripts")
	out, _, err := gomeng("check")
	assert.NoError(t, err)
	assert.Equal(t, "No problems found.\n", out)
	out, _, err = gomeng("version")
	assert.NoError(t, err)
	assert.Contains(t, out, "The engine of mover: from ")
}

func TestGenerate(t *testing.T) {
	out, _, err := gomeng("gen")
	require.NoError(t, err)
	assert.Contains(t, out, "gomeng generate script Bird")
	assert.Contains(t, out, "Make a script")
	_, problems, err := gomeng("generate", "scirpt", "Bird")
	assert.Error(t, err)
	assert.Contains(t, problems, `unknown command "scirpt"`)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nimport _ \"github.com/fredrikkvalvik/gomeng/engine\"\n"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "scripts"), 0o755))
	t.Chdir(filepath.Join(dir, "scripts"))
	out, _, err = gomeng("generate", "script", "Bird")
	require.NoError(t, err)
	assert.Regexp(t, `^The script is in .*bird\.go\nIn the editor, it is under Add component\.\n$`, out)
	assert.FileExists(t, filepath.Join(dir, "scripts", "bird.go"))
	out, problems, err = gomeng("gen", "script", "Bird")
	assert.Error(t, err)
	assert.Contains(t, problems, "there is a script Bird already")
	assert.NotContains(t, out+problems, "Usage:")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module hop\n\ngo 1.27\n"), 0o644))
	out, _, err = gomeng("generate", "script", "enemies/Boss")
	require.NoError(t, err)
	assert.Contains(t, out, `_ "hop/scripts/enemies"`, "there is no function Host to put it at")
	assert.NotContains(t, out, "Add component")
}

func TestFoldersAreCompleted(t *testing.T) {
	_, how := folders(nil, nil, "")
	assert.Equal(t, cobra.ShellCompDirectiveFilterDirs, how)
}

func TestConfig(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{"HOME", "AppData", "LocalAppData"} {
		t.Setenv(name, home)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))

	out, _, err := gomeng("config", "path")
	require.NoError(t, err)
	file := strings.TrimSpace(out)
	require.True(t, strings.HasPrefix(file, home))
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
	require.NoError(t, os.WriteFile(file, []byte("code-command = \"ed\"\ncolour = 1\n"), 0o644))

	out, problems, err := gomeng("config")
	require.NoError(t, err)
	assert.Regexp(t, `code-command +"ed" +`+regexp.QuoteMeta(file)+` +The command`, out)
	assert.Regexp(t, `panels.left.size +17 +start value +How`, out)
	assert.NotContains(t, out, "open ", "this folder is in no game")
	assert.Contains(t, problems, file+": colour is no setting")
}
