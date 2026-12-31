package project

import (
	"context"
	"errors"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/data"
)

func TestFolderName(t *testing.T) {
	for title, name := range map[string]string{
		"My Game": "my-game", "  Tower: 2! ": "tower-2", "quest": "quest", "Blåbær": "bl-b-r", "../up": "up", "…": "",
	} {
		assert.Equal(t, name, FolderName(title), title)
	}
}

func TestFilesOfANewGame(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-game")
	const title = `The "Best" Game`
	require.NoError(t, write(dir, "my-game", title))
	for _, name := range []string{"main.go", "main_test.go", "scripts/scripts.go", "scripts/player.go"} {
		code, err := os.ReadFile(filepath.Join(dir, name))
		require.NoError(t, err)
		formatted, err := format.Source(code)
		require.NoError(t, err)
		assert.Equal(t, string(formatted), string(code), name)
	}
	settings, err := data.LoadSettings(os.DirFS(dir))
	require.NoError(t, err)
	assert.Equal(t, title, settings.Title)
	assert.Regexp(t, `^my-game-[a-z0-9]{4}$`, settings.PlayerFolder)
	assert.Equal(t, "main", settings.Start.String())
	assert.NoError(t, HasSettings(dir))
	assert.FileExists(t, filepath.Join(dir, ".gitignore"))
}

func TestNewGameWritesOverNothing(t *testing.T) {
	works := func(context.Context, string) error { return nil }
	parent := t.TempDir()
	full := filepath.Join(parent, "full")
	require.NoError(t, os.Mkdir(full, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(full, "mine.txt"), nil, 0o644))
	assert.ErrorContains(t, create(t.Context(), full, "Full", works), "has files in it already")
	assert.ErrorContains(t, create(t.Context(), filepath.Join(parent, "x"), "…", works), "needs a letter")

	fails := func(context.Context, string) error { return errors.New("no internet") }
	assert.ErrorContains(t, create(t.Context(), filepath.Join(parent, "fresh"), "Fresh", fails), "no internet")
	left, err := os.ReadDir(parent)
	require.NoError(t, err)
	assert.Len(t, left, 1, "nothing stays behind")
}

// The editor is in the same module, and only it needs a C compiler.
func TestNoGameNeedsTheEditor(t *testing.T) {
	list := exec.Command("go", "list", "-deps", "../engine/...", "../packages/...", "../protocol/...", "../project/...", "../examples/...")
	out, err := list.Output()
	require.NoError(t, explain(err))
	for _, path := range strings.Fields(string(out)) {
		for _, tools := range onlyTools {
			assert.False(t, strings.HasPrefix(path, tools), path)
		}
	}
}

// onlyTools are what no game may get.
var onlyTools = []string{engineModule + "/editor", engineModule + "/cmd", "github.com/wailsapp/", "github.com/spf13/"}

// The engine is the one in this folder, so that this needs no internet.
func TestNewGame(t *testing.T) {
	skipIfShort(t)
	t.Setenv("GOPROXY", "off")
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	dir := filepath.Join(t.TempDir(), "my-game")
	require.NoError(t, os.Mkdir(dir, 0o755), "an empty folder is fine")
	require.NoError(t, create(t.Context(), dir, "My Game", func(ctx context.Context, dir string) error {
		return runGo(ctx, dir, "mod", "edit", "-replace="+engineModule+"="+engine, "-require="+engineModule+"@v0.0.0")
	}))
	for _, name := range append([]string{"enemies/Boss", "enemies/Goblin", "world/towers/Tower"}, tricky...) {
		made, err := NewScript(t.Context(), dir, name)
		require.NoError(t, err, name)
		require.Empty(t, made.Note, name)
	}
	host, err := os.ReadFile(filepath.Join(dir, "scripts", "scripts.go"))
	require.NoError(t, err)
	assert.Contains(t, string(host), "import (\n\t_ \"my-game/scripts/enemies\"\n\t_ \"my-game/scripts/world/towers\"\n\n\t\"github.com/fredrikkvalvik/gomeng/engine/script\"\n\t\"github.com/fredrikkvalvik/gomeng/packages/sound\"\n)")
	var said strings.Builder
	assert.NoError(t, Test(t.Context(), dir, &said), "%s", &said)
	needs, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	require.NoError(t, err)
	for _, tools := range onlyTools[2:] {
		assert.NotContains(t, string(needs), tools)
	}
	releases, err := Export(t.Context(), dir, Target{runtime.GOOS, runtime.GOARCH})
	require.NoError(t, err)
	assert.Equal(t, "my-game", filepath.Base(releases[0]))
}
