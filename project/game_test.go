package project

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestIsAGame(t *testing.T) {
	assert.NoError(t, Is("../examples/mover"))
	assert.ErrorContains(t, Is("../examples/mover/scripts"), "not a Gomeng game")
	assert.ErrorContains(t, Is(paths.OnDisk(t.TempDir())), "not a Gomeng game")
	assert.Error(t, Is("../examples/missing"))
	assert.ErrorContains(t, Is("game_test.go"), "not a folder")

	broken := folder(t, map[paths.InGame]string{"main.go": "package main\n\nimport \"" + engineModule + "/engine\"\n\nfunc main() { engine.Run( }\n"})
	assert.NoError(t, Is(broken), "the editor shows what is wrong with it")
}

func TestFindingTheGame(t *testing.T) {
	mover, err := filepath.Abs("../examples/mover")
	require.NoError(t, err)
	for _, from := range []paths.OnDisk{"../examples/mover", "../examples/mover/scripts", "../examples/mover/assets"} {
		dir, err := Find(from)
		require.NoError(t, err, from)
		assert.EqualValues(t, mover, dir)
	}
	for _, from := range []paths.OnDisk{"..", "../examples", "../editor/ui"} {
		_, err := Find(from)
		assert.ErrorIs(t, err, ErrNoGame, from)
	}
	_, err = Find("../examples/missing")
	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNoGame, "a wrong name is another mistake")
}

func TestWithoutGo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := Build(t.Context(), "../examples/mover", paths.OnDisk(t.TempDir()).Join(gameProgram))
	assert.ErrorContains(t, err, "go is not in PATH")
	assert.ErrorContains(t, Run(t.Context(), "../examples/mover", nil, nil), "go is not in PATH")
	assert.ErrorContains(t, Test(t.Context(), "../examples/mover", &bytes.Buffer{}), "go is not in PATH")
}

// sleeper stands in for a game that plays until somebody ends it.
const sleeper = `package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	dir, _ := os.Getwd()
	fmt.Println("playing in", dir)
	time.Sleep(time.Minute)
}
`

func TestRunEndsTheGameToo(t *testing.T) {
	skipIfShort(t)
	dir := folder(t, map[paths.InGame]string{"main.go": sleeper})
	ctx, stop := context.WithCancel(t.Context())
	out, in, err := os.Pipe()
	require.NoError(t, err)
	ended := make(chan error, 1)
	go func() { ended <- Run(ctx, dir, in, in) }()
	said := make([]byte, 1000)
	n, err := out.Read(said)
	require.NoError(t, err)
	assert.Equal(t, "playing in "+string(dir)+"\n", string(said[:n]))

	stop()
	select {
	case err := <-ended:
		assert.NoError(t, err)
	case <-time.After(2 * time.Second):
		require.Fail(t, "it did not end")
	}
	require.NoError(t, in.Close())
	_, err = out.Read(said)
	assert.Error(t, err, "the game has let go of the pipe, so it is gone")
}

func TestTestingInBothModes(t *testing.T) {
	skipIfShort(t)
	dir := folder(t, map[paths.InGame]string{
		"main.go":    "package main\n\nfunc main() {}\n",
		"a_test.go":  "//go:build dev\n\npackage main\n\nimport \"testing\"\n\nfunc TestIt(t *testing.T) { t.Fatal(\"only with dev\") }\n",
		"sub/sub.go": "package sub\n",
	})
	var out bytes.Buffer
	assert.ErrorContains(t, Test(t.Context(), dir, &out), "the tests failed")
	assert.Regexp(t, `(?s)^With the scripts built in:.*no test files.*With scripts that reload:.*only with dev`, out.String())
}
