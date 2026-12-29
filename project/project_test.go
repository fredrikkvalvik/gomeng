package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// folder makes a game of files, in a module of its own.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "mygame")
	files["go.mod"] = "module mygame\n\ngo 1.27\n" + files["go.mod"]
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	dir, err := realDir(dir)
	require.NoError(t, err)
	return dir
}

func entity(component string) string {
	return "format = 1\n\n[[entity]]\nid = \"abc123\"\nname = \"Hero\"\n\n[[entity.component]]\n" + component + "\n"
}

func TestCheck(t *testing.T) {
	dir := folder(t, map[string]string{
		"main.go": `package main

import "mygame/scripts"

func main() { scripts.Run(nil) }
`,
		"scripts/scripts.go": `package scripts

type context interface {
	SwitchScene(string)
	Spawn(string, int)
	Play(string)
}

func Run(ctx context) {
	ctx.SwitchScene("main")
	ctx.SwitchScene("gone")
	ctx.Spawn("ghost", 1)
	ctx.Play("assets/tune.ogg")
	ctx.Play("assets/Hero.PNG")
	ctx.Play("assets/part" + "1.png")
	ctx.Play("notes/readme.toml")
	_ = "a text that ends with .png"
	_ = engine.Config{Scene: "main", Global: "lost"}
}
`,
		"scripts/scripts_test.go": "package scripts\n\nvar _ = \"assets/only-in-a-test.png\"\n",
		"notes/readme.toml":       "",
		"assets/hero.png":         "",
		"assets/it's.png":         "",
		"assets/hero.psd":         "",
		"assets/.hidden.png":      "",
		"data/foes.toml":          "format = 1\n\n[[entry]]\nkey = \"imp\"\npicture = \"assets/imp.png\"\nmore = [{ sound = \"assets/imp.wav\" }]\n",
		"data/broken.toml":        "format = ",
		"scenes/main.toml":        entity("type = \"Sprite\"\nimage = \"assets/Hero.png\""),
		"assets/tree/tree.gltf":   `{"asset": {"version": "2.0"}, "buffers": [{"uri": "tree.bin", "byteLength": 4}], "images": [{"uri": "Bark.jpg"}, {"uri": "../leaf%20green.png"}]}`,
		"assets/tree/bark.jpg":    "",
		"assets/broken.glb":       "glTF",
		"templates/foe.toml":      entity("type = \"Script\"\nname = \"Foe\"\nfields = { Look = \"assets/foe.png\" }"),
		"scenes/placed.toml": `format = 2

[[entity]]
id = "a"
template = "foe"

[[entity]]
id = "b"
template = "foe"

[[entity.own]]
script = "Foe"
field = "Look"
value = "assets/other.png"

[[entity.own]]
part = "gone"
field = "layer"
value = 1

[[entity]]
id = "c"
template = "nobody"
`,
	})
	require.NoError(t, os.Symlink("hero.png", filepath.Join(dir, "assets", "link.png")))

	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(dir, link))
	problems, err := Check(t.Context(), link)
	require.NoError(t, err)
	var got []string
	for _, p := range problems {
		got = append(got, p.String())
	}
	for _, broken := range []string{"data/broken.toml", "assets/broken.glb"} {
		i := slices.IndexFunc(got, func(p string) bool { return strings.HasPrefix(p, broken) })
		if assert.GreaterOrEqual(t, i, 0, broken) {
			got = slices.Delete(got, i, i+1)
		}
	}
	assert.ElementsMatch(t, []string{
		"assets/it's.png: has a character in its name that a release cannot have: " + unnameable,
		"assets/link.png: is a link to another file, which a release cannot have",
		"assets/tree/tree.gltf: assets/tree/tree.bin is not there",
		"assets/tree/tree.gltf: assets/tree/Bark.jpg is called assets/tree/bark.jpg: capital letters count",
		"assets/tree/tree.gltf: assets/leaf green.png is not there",
		"data/foes.toml: imp: assets/imp.png is not there",
		"data/foes.toml: imp: assets/imp.wav is not there",
		"scenes/main.toml: Hero, Sprite: assets/Hero.png is called assets/hero.png: capital letters count",
		"templates/foe.toml: Hero, Script: assets/foe.png is not there",
		"scenes/placed.toml: Hero, Script: assets/other.png is not there",
		`scenes/placed.toml: entity "Hero" (b): the value set for gone, Layer is not used: the template has no such part`,
		`scenes/placed.toml: entity "nobody" (c): there is no template nobody`,
		"scripts/scripts.go:11: scenes/gone.toml is not there",
		"scripts/scripts.go:12: templates/ghost.toml is not there",
		"scripts/scripts.go:13: assets/tune.ogg is not there",
		"scripts/scripts.go:14: assets/Hero.PNG is called assets/hero.png: capital letters count",
		"scripts/scripts.go:18: scenes/lost.toml is not there",
		"scripts/scripts.go:16: notes/readme.toml is not in a release, which only has the folders assets, data, scenes, templates",
	}, got)

	_, err = Export(t.Context(), dir, Targets()...)
	assert.ErrorContains(t, err, "scenes/gone.toml is not there")
	assert.NoDirExists(t, filepath.Join(dir, Dir))
}

func TestCheckExamples(t *testing.T) {
	examples, err := filepath.Glob("../examples/*/main.go")
	require.NoError(t, err)
	require.NotEmpty(t, examples)
	for _, main := range examples {
		t.Run(filepath.Base(filepath.Dir(main)), func(t *testing.T) {
			t.Parallel()
			problems, err := Check(t.Context(), filepath.Dir(main))
			require.NoError(t, err)
			assert.Empty(t, problems)
		})
	}
}

// The game lists its files instead of opening a window.
func TestExport(t *testing.T) {
	skipIfShort(t)
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	mod, err := os.ReadFile("../go.mod")
	require.NoError(t, err)
	sums, err := os.ReadFile("../go.sum")
	require.NoError(t, err)
	_, required, _ := strings.Cut(string(mod), "\nrequire")
	dir := folder(t, map[string]string{
		"go.mod": "\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => " + engine + "\n\nrequire" + required,
		"go.sum": string(sums),
		"main.go": `package main

import (
	"fmt"
	"io/fs"

	_ "github.com/fredrikkvalvik/gomeng/engine"
)

var files fs.FS = gomengFiles

func main() {
	fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if !entry.IsDir() {
			fmt.Println(name)
		}
		return err
	})
}
`,
		"assets/my hæro.png": "x",
		"assets/hero.psd":    "x",
		"assets/tree.gltf":   `{"asset": {"version": "2.0"}, "buffers": [{"uri": "tree.bin", "byteLength": 1}]}`,
		"assets/tree.bin":    "x",
		"scenes/main.toml":   "format = 1\n",
		"data/.DS_Store":     "x",
	})
	here := Target{runtime.GOOS, runtime.GOARCH}
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(dir, link))
	paths, err := Export(t.Context(), link, Target{"windows", "amd64"}, here)
	require.NoError(t, err)
	require.Len(t, paths, 2)
	assert.Equal(t, filepath.Join(dir, "build", "windows", "mygame.exe"), paths[0])
	run := exec.Command(paths[1])
	run.Dir = t.TempDir()
	out, err := run.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Equal(t, "assets/my hæro.png\nassets/tree.bin\nassets/tree.gltf\nscenes/main.toml\n", string(out))

	require.NoError(t, os.WriteFile(filepath.Join(dir, "wrong.go"), []byte("package main\n\nvar x int = nothing\n"), 0o644))
	_, err = Export(t.Context(), dir, here)
	assert.ErrorContains(t, err, "undefined: nothing")
	assert.FileExists(t, paths[1], "the old one stays")
}
