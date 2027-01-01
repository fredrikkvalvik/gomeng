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

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// folder makes a game of files, in a module of its own.
func folder(t *testing.T, files map[paths.InGame]string) paths.OnDisk {
	t.Helper()
	dir := paths.OnDisk(t.TempDir()).Join("mygame")
	files["go.mod"] = "module mygame\n\ngo 1.27\n" + files["go.mod"]
	content := map[paths.InGame][]byte{}
	for file, text := range files {
		content[file] = []byte(text)
	}
	require.NoError(t, writeFiles(dir, content))
	dir, err := realDir(dir)
	require.NoError(t, err)
	return dir
}

func entity(component string) string {
	return "format = 1\n\n[[entity]]\nid = \"abc123\"\nname = \"Hero\"\n\n[[entity.component]]\n" + component + "\n"
}

func TestCheck(t *testing.T) {
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	dir := folder(t, map[paths.InGame]string{
		"game.toml":             "format = 1\nstart = \"main\"\nglobal = \"lost\"\n",
		"notes/readme.png":      "",
		"go.mod":                "\nrequire " + engineModule + " v0.0.0\n\nreplace " + engineModule + " => " + engine + "\n",
		"assets/hero.png":       "",
		"assets/it's.png":       "",
		"assets/hero.psd":       "",
		"assets/.hidden.png":    "",
		"data/foes.toml":        "format = 1\n\n[[entry]]\nkey = \"imp\"\npicture = \"assets/imp.png\"\nmore = [{ sound = \"assets/imp.wav\" }, { sound = \"notes/readme.png\" }]\n",
		"data/broken.toml":      "format = ",
		"scenes/main.toml":      entity("type = \"Sprite\"\nimage = \"assets/Hero.png\""),
		"assets/tree/tree.gltf": `{"asset": {"version": "2.0"}, "buffers": [{"uri": "tree.bin", "byteLength": 4}], "images": [{"uri": "Bark.jpg"}, {"uri": "../leaf%20green.png"}]}`,
		"assets/tree/bark.jpg":  "",
		"assets/broken.glb":     "glTF",
		"templates/foe.toml":    entity("type = \"Script\"\nname = \"Foe\"\nfields = { Look = \"assets/foe.png\" }"),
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
	require.NoError(t, os.Symlink("hero.png", string(dir.Join("assets/link.png"))))

	link := paths.OnDisk(t.TempDir()).Join("link")
	require.NoError(t, os.Symlink(string(dir), string(link)))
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
		"game.toml: scenes/lost.toml is not there",
		"data/foes.toml: imp: notes/readme.png is not in a release, which only has game.toml, assets, data, scenes, templates",
	}, got)

	_, err = Export(t.Context(), dir, Targets()...)
	assert.ErrorContains(t, err, "scenes/lost.toml is not there")
	assert.NoDirExists(t, string(Dir.OnDisk(dir)))
}

func TestCheckReferences(t *testing.T) {
	refers := func(to api.RefKind) api.Shape { return api.Shape{Kind: api.KindString, Refers: to} }
	foe := `
[[entity.component]]
type = "Script"
name = "Foe"
fields = `
	dir := folder(t, map[paths.InGame]string{
		"game.toml":              "format = 1\nstart = \"main\"\n",
		"data/foes.toml":         "format = 1\n\n[[entry]]\nkey = \"imp\"\nbody = \"spawned\"\n\n[[entry]]\nkey = \"orc\"\nbody = \"gone\"\n\n[[entry]]\nkey = \"owl\"\nbody = \"pixel\"\n",
		"scenes/main.toml":       entity("type = \"Script\"\nname = \"Foe\"\nfields = { Kind = \"elf\", Leads = { entity = \"gone\" } }") + "\n[[entity]]\nid = \"b\"\ntemplate = \"placed\"\n",
		"templates/unused.toml":  entity("type = \"Script\"\nname = \"Foe\"\nfields = { Kind = \"imp\", Leads = { entity = \"abc123\" } }") + "\n[[entity]]\nid = \"b\"\nname = \"Pal\"\nparent = \"abc123\"\n" + foe + "{ Kind = \"imp\" }\n",
		"templates/placed.toml":  entity("type = \"Script\"\nname = \"Foe\""),
		"templates/spawned.toml": entity("type = \"Script\"\nname = \"Foe\"\nfields = { Kind = \"imp\" }"),
	})
	c, err := checkFiles(dir)
	require.NoError(t, err)
	require.Empty(t, c.problems)
	require.NoError(t, c.checkReferences(api.Types{
		Data: []api.DataType{{Name: "foes", Struct: 0}, {Name: api.SettingsTable, Struct: 1}},
		Structs: []api.StructShape{
			{Fields: []api.FieldShape{{Name: "Body", Shape: refers(api.RefKind{What: api.RefTemplate})}}},
			{Fields: []api.FieldShape{{Name: "Start", Shape: refers(api.RefKind{What: api.RefScene})}}},
		},
		Scripts: []api.ScriptType{{Name: "Foe", Fields: []api.FieldShape{
			{Name: "Kind", Shape: refers(api.RefKind{What: api.RefData, Table: "foes"})},
			{Name: "Leads", Shape: api.Shape{Kind: api.KindEntity, Refers: api.RefKind{What: api.RefEntity}}},
			{Name: "Next", Shape: refers(api.RefKind{What: api.RefScene}), Optional: true},
		}}},
	}))
	var got []string
	for _, p := range c.problems {
		got = append(got, p.String())
	}
	assert.ElementsMatch(t, []string{
		`data/foes.toml: orc, Body: there is no template "gone"`,
		`data/foes.toml: owl, Body: there is no template "pixel"`, // only a font has that without a file
		`scenes/main.toml: Hero, Foe, Kind: there is no entry of foes "elf"`,
		"scenes/main.toml: Hero, Foe, Leads: the entity is not there",
		"scenes/main.toml: Hero, Foe, Kind: it is empty",
		"scenes/main.toml: Hero, Foe, Leads: it is empty",
		"templates/unused.toml: Pal, Foe, Leads: it is empty",
		"templates/spawned.toml: Hero, Foe, Leads: it is empty",
	}, got, "what a template that is only placed lacks can be set where it is")
}

func TestCheckExamples(t *testing.T) {
	skipIfShort(t) // it builds them
	examples, err := filepath.Glob("../examples/*/main.go")
	require.NoError(t, err)
	require.NotEmpty(t, examples)
	for _, main := range examples {
		example := paths.OnDisk(main).Folder()
		t.Run(string(example.Base()), func(t *testing.T) {
			t.Parallel()
			problems, err := Check(t.Context(), example)
			require.NoError(t, err)
			assert.Empty(t, problems)
		})
	}
}

// The release lists its files instead of opening a window.
func TestExport(t *testing.T) {
	skipIfShort(t)
	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	mod, err := os.ReadFile("../go.mod")
	require.NoError(t, err)
	sums, err := os.ReadFile("../go.sum")
	require.NoError(t, err)
	_, required, _ := strings.Cut(string(mod), "\nrequire")
	dir := folder(t, map[paths.InGame]string{
		"go.mod":             "\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => " + engine + "\n\nrequire" + required,
		"go.sum":             string(sums),
		"scripts/scripts.go": "package scripts\n\nimport \"" + engineModule + "/engine/script\"\n\nfunc Host() *script.Host { return script.NewHost() }\n",
		"main_dev.go": `//go:build dev

package main

import (
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"

	"mygame/scripts"
)

func main() {
	if err := engine.Run(scripts.Host()); err != nil {
		log.Fatal(err)
	}
}
`,
		"main_release.go": `//go:build !dev

package main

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
		"game.toml":          "format = 1\nstart = \"main\"\n",
		"data/.DS_Store":     "x",
	})
	here := Target{runtime.GOOS, runtime.GOARCH}
	link := paths.OnDisk(t.TempDir()).Join("link")
	require.NoError(t, os.Symlink(string(dir), string(link)))
	releases, err := Export(t.Context(), link, Target{"windows", "amd64"}, here)
	require.NoError(t, err)
	require.Len(t, releases, 2)
	assert.Equal(t, dir.Join("build/windows/mygame.exe"), releases[0])
	run := exec.Command(string(releases[1]))
	run.Dir = t.TempDir()
	out, err := run.CombinedOutput()
	require.NoError(t, err, string(out))
	assert.Equal(t, "assets/my hæro.png\nassets/tree.bin\nassets/tree.gltf\ngame.toml\nscenes/main.toml\n", string(out))

	require.NoError(t, os.WriteFile(string(dir.Join("wrong.go")), []byte("package main\n\nvar x int = nothing\n"), 0o644))
	_, err = Export(t.Context(), dir, here)
	assert.ErrorContains(t, err, "undefined: nothing")
	assert.FileExists(t, string(releases[1]), "the old one stays")
}
