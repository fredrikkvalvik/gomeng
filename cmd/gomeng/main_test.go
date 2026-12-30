package main

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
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

func TestFoldersAreCompleted(t *testing.T) {
	_, how := folders(nil, nil, "")
	assert.Equal(t, cobra.ShellCompDirectiveFilterDirs, how)
}
