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
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestFolderName(t *testing.T) {
	for title, name := range map[string]string{
		"My Game": "my-game", "  Tower: 2! ": "tower-2", "quest": "quest", "Blåbær": "bl-b-r", "../up": "up", "…": "",
	} {
		assert.Equal(t, name, FolderName(title), title)
	}
}

func TestFilesOfANewGame(t *testing.T) {
	dir := paths.OnDisk(t.TempDir()).Join("my-game")
	const title = `The "Best" Game`
	small, err := smallGame()
	require.NoError(t, err)
	require.NoError(t, write(dir, "my-game", title, small))
	for _, name := range []paths.OnDisk{"main.go", "main_test.go", "scripts/scripts.go", "scripts/player.go"} {
		code := read(t, dir.Join(name))
		formatted, err := format.Source([]byte(code))
		require.NoError(t, err)
		assert.Equal(t, string(formatted), code, name)
		assert.NotContains(t, code, small.module, name)
	}
	settings, err := data.LoadSettings(os.DirFS(string(dir)))
	require.NoError(t, err)
	assert.Equal(t, title, settings.Title)
	assert.Regexp(t, `^my-game-[a-z0-9]{4}$`, settings.PlayerFolder)
	assert.Equal(t, "main", settings.Start.String())
	assert.NoError(t, HasSettings(dir))
	assert.FileExists(t, string(dir.Join(".gitignore")))
}

func TestNewGameWritesOverNothing(t *testing.T) {
	works := func(context.Context, paths.OnDisk) error { return nil }
	parent := paths.OnDisk(t.TempDir())
	full := parent.Join("full")
	require.NoError(t, writeFiles(full, map[paths.InGame][]byte{"mine.txt": nil}))
	assert.ErrorContains(t, create(t.Context(), full, "Full", "", works), "has files in it already")
	assert.ErrorContains(t, create(t.Context(), parent.Join("x"), "…", "", works), "needs a letter")

	fails := func(context.Context, paths.OnDisk) error { return errors.New("no internet") }
	assert.ErrorContains(t, create(t.Context(), parent.Join("fresh"), "Fresh", "", fails), "no internet")
	left, err := os.ReadDir(string(parent))
	require.NoError(t, err)
	assert.Len(t, left, 1, "nothing stays behind")
}

// withEngine makes a new game require the engine in a folder.
func withEngine(folder string) func(ctx context.Context, dir paths.OnDisk) error {
	return func(ctx context.Context, dir paths.OnDisk) error {
		return runGo(ctx, dir, "mod", "edit", "-replace="+engineModule+"="+folder, "-require="+engineModule+"@v0.0.0")
	}
}

// The engine here has only what this needs. Its files are read-only, as Go keeps them.
func TestNewGameFromAnExample(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	engine := t.TempDir()
	const hop = engineModule + "/examples/hop"
	for name, text := range map[string]string{
		"go.mod":                                  "module " + engineModule + "\n\ngo 1.27\n",
		"engine/engine.go":                        "package engine\n",
		"examples/hop/main.go":                    "package main\n\nimport (\n\t_ \"" + engineModule + "/engine\"\n\t_ \"" + hop + "/scripts\"\n)\n\nfunc main() {}\n",
		"examples/hop/scripts/a.go":               "package scripts\n\n// From " + hop + "/scripts.\nimport _ \"" + hop + "/scripts/b\"\n",
		"examples/hop/scripts/b/b.go":             "package b\n",
		"examples/hop/game.toml":                  "format = 1\ntitle = \"Hop\"\nplayerFolder = \"hop\"\nversion = 7\nwidth = 99\nstart = \"menu\"\n",
		"examples/hop/assets/build/a.png":         "a picture",
		"examples/hop/build/linux/hop":            "a program",
		"examples/hop/.gomeng/.gitignore":         "*.local.toml\n",
		"examples/hop/.gomeng/editor.toml":        "of the game",
		"examples/hop/.gomeng/editor.local.toml":  "of one person",
		"examples/hop/.DS_Store":                  "of the Finder",
		"examples/walk/main.go":                   "package main\n\nimport _ \"" + engineModule + "/engine\"\n\nfunc main() {}\n",
		"examples/leftover/build/linux/a-program": "of an example that is gone",
	} {
		path := filepath.Join(engine, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o444))
	}
	parent := paths.OnDisk(t.TempDir())
	dir := parent.Join("a-game")
	require.NoError(t, create(t.Context(), dir, "A Game", "hop", withEngine(engine)))

	var files []string
	require.NoError(t, filepath.WalkDir(string(dir), func(path string, entry os.DirEntry, err error) error {
		require.NoError(t, err)
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		require.NoError(t, err)
		assert.NotZero(t, info.Mode()&0o200, "%s is read-only", path)
		name, err := filepath.Rel(string(dir), path)
		files = append(files, filepath.ToSlash(name))
		return err
	}))
	assert.ElementsMatch(t, []string{
		".gitignore", ".gomeng/.gitignore", ".gomeng/editor.toml", "assets/build/a.png", "game.toml", "go.mod",
		"main.go", "mise.toml", "scripts/a.go", "scripts/b/b.go",
	}, files)
	assert.Equal(t, "package main\n\nimport (\n\t_ \"a-game/scripts\"\n\t_ \""+engineModule+"/engine\"\n)\n\nfunc main() {}\n", read(t, dir.Join("main.go")))
	settings, err := data.LoadSettings(os.DirFS(string(dir)))
	require.NoError(t, err)
	assert.Equal(t, "A Game", settings.Title)
	assert.Equal(t, 1, settings.Version)
	assert.Regexp(t, `^a-game-[a-z0-9]{4}$`, settings.PlayerFolder)
	assert.Equal(t, 99, settings.Width)
	assert.Equal(t, "menu", settings.Start.String())

	for _, name := range []string{"hpo", "leftover", "../examples/hop", "hop/scripts", ".", ".."} {
		err := create(t.Context(), parent.Join("other"), "Other", name, withEngine(engine))
		assert.EqualError(t, err, `make a new game: there is no example "`+name+`", only hop, walk`)
	}
	left, err := os.ReadDir(string(parent))
	require.NoError(t, err)
	assert.Len(t, left, 1, "nothing stays behind")
}

func TestEveryExampleAsANewGame(t *testing.T) {
	skipIfShort(t)
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "-short") // the slow tests of the examples run where they are
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	mains, err := filepath.Glob("../examples/*/main.go")
	require.NoError(t, err)
	require.NotEmpty(t, mains)
	for _, main := range mains {
		example := filepath.Base(filepath.Dir(main))
		t.Run(example, func(t *testing.T) {
			dir := paths.OnDisk(t.TempDir()).Join("my-game")
			require.NoError(t, create(t.Context(), dir, "My Game", example, withEngine(engine)))
			var said strings.Builder
			assert.NoError(t, Test(t.Context(), dir, &said), "%s", &said)
			_, err := Export(t.Context(), dir, Target{runtime.GOOS, runtime.GOARCH}) // which checks it too
			assert.NoError(t, err)
		})
	}
}

// The editor is in the same module, and only it needs a C compiler.
func TestNoGameNeedsTheEditor(t *testing.T) {
	list := exec.Command("go", "list", "-deps", "../engine/...", "../packages/...", "../protocol/...", "../project/...", "../examples/...")
	out, err := list.Output()
	require.NoError(t, explain(err))
	for path := range strings.FieldsSeq(string(out)) {
		for _, tools := range onlyTools {
			assert.False(t, strings.HasPrefix(path, tools), path)
		}
	}
}

// onlyTools are what no game may get.
var onlyTools = []string{engineModule + "/editor", engineModule + "/cmd", "github.com/wailsapp/", "github.com/spf13/", "golang.org/x/tools/go/analysis"}

// The engine is the one in this folder, so that this needs no internet.
func TestNewGame(t *testing.T) {
	skipIfShort(t)
	t.Setenv("GOPROXY", "off")
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	dir := paths.OnDisk(t.TempDir()).Join("my-game")
	require.NoError(t, os.Mkdir(string(dir), 0o755), "an empty folder is fine")
	require.NoError(t, create(t.Context(), dir, "My Game", "", withEngine(engine)))
	for _, name := range append([]string{"enemies/Boss", "enemies/Goblin", "world/towers/Tower"}, tricky...) {
		made, err := NewScript(t.Context(), dir, name)
		require.NoError(t, err, name)
		require.Empty(t, made.Note, name)
	}
	assert.Contains(t, read(t, dir.Join("scripts/scripts.go")), "import (\n\t_ \"my-game/scripts/enemies\"\n\t_ \"my-game/scripts/world/towers\"\n\n\t\"github.com/fredrikkvalvik/gomeng/engine/script\"\n\t\"github.com/fredrikkvalvik/gomeng/packages/sound\"\n)")
	var said strings.Builder
	assert.NoError(t, Test(t.Context(), dir, &said), "%s", &said)
	needs := read(t, goMod.OnDisk(dir))
	for _, tools := range onlyTools[2:] {
		assert.NotContains(t, needs, tools)
	}
	releases, err := Export(t.Context(), dir, Target{runtime.GOOS, runtime.GOARCH})
	require.NoError(t, err)
	assert.Equal(t, paths.OnDisk("my-game"), releases[0].Base())
}
