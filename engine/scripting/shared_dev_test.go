//go:build dev

package scripting_test

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// forest is a package that somebody shares: a brush that plants trees, in 2D and in 3D. The
// template is one of the game.
const forest = `package forest

import "github.com/fredrikkvalvik/gomeng/engine/script"

type Forest struct{ Tree script.TemplateRef }

func (f *Forest) ScriptName() string             { return "Forest" }
func init() {
	script.Register(func() script.Script { return &Forest{} })
	script.RegisterTool("Plant", plant)
}

func plant(t *script.Tool, f *Forest) {
	size := t.Slider("Size", 3, 1, 20)
	if t.In3D() {
		stroke, _ := t.Brush3D(size)
		for _, at := range stroke {
			t.Spawn3D(f.Tree, at)
		}
		return
	}
	stroke, _ := t.Brush(size)
	for _, at := range stroke {
		t.Spawn(f.Tree, at)
	}
}
`

const forestGame = `package scripts

import (
	_ "example.com/forest"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func Host() *script.Host { return script.NewHost() }
`

// plantOnce is a program that uses the tool in a build without the interpreter.
const plantOnce = `package main

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"mygame/scripts"
)

func main() {
	tree := []api.Field{{Name: "Tree", Value: api.Value{Kind: api.KindString, String: "pine"}}}
	call := api.ToolCall{Tool: "example.com/forest.Forest/Plant", Fields: tree, In3D: IN3D, Act: api.ToolAct{Kind: api.ToolStroke, Places: []api.Vec3{{X: 1, Y: 2, Z: 3}}}}
	answer, err := scripts.Host().RunTool(call)
	fmt.Print(answer.Spawn, answer.Brush, err)
}
`

// modules writes Go modules into a new folder, which can import each other.
func modules(t *testing.T, all map[string]map[string]string) (dir string) {
	t.Helper()
	dir = t.TempDir()
	engine, err := filepath.Abs("../..")
	require.NoError(t, err)
	sums, err := os.ReadFile(filepath.Join(engine, "go.sum"))
	require.NoError(t, err)
	shared := map[string]string{} // the names of those that others import; found first, as each gets a go.mod below
	for module, files := range all {
		if strings.HasPrefix(files["go.mod"], "module") {
			shared[module] = strings.Fields(files["go.mod"])[1]
		}
	}
	for module, files := range all {
		files["go.sum"] = string(sums)
		name := cmp.Or(shared[module], "mygame")
		files["go.mod"] = "module " + name + "\n\ngo 1.27\n\nreplace github.com/fredrikkvalvik/gomeng => " + engine + "\n"
		for other, path := range shared {
			if other != module {
				files["go.mod"] += "replace " + path + " => ../" + other + "\n"
			}
		}
		for file, text := range files {
			path := filepath.Join(dir, module, file)
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
			require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
		}
	}
	for module := range all {
		runGo(t, filepath.Join(dir, module), "mod", "tidy")
	}
	return dir
}

func runGo(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go %s: %s", strings.Join(args, " "), out)
	return string(out)
}

func TestAToolFromAnotherModule(t *testing.T) {
	skipIfShort(t)
	game := func(in3D string) map[string]string {
		return map[string]string{"scripts/scripts.go": forestGame, "main.go": strings.Replace(plantOnce, "IN3D", in3D, 1)}
	}
	dir := modules(t, map[string]map[string]string{
		"forest": {"go.mod": "module example.com/forest", "forest.go": forest},
		"flat":   game("false"),
		"deep":   game("true"),
	})
	for name, want := range map[string]api.Vec3{"flat": {X: 1, Y: 2}, "deep": {X: 1, Y: 2, Z: 3}} {
		t.Run(name, func(t *testing.T) {
			host, err := scripting.Load(paths.OnDisk(dir).Join(paths.OnDisk(name)), "mygame/scripts")
			require.NoError(t, err)
			types, err := host.Types()
			require.NoError(t, err)
			require.Len(t, types.Scripts, 1)
			require.Len(t, types.Scripts[0].Tools, 1)
			tool := types.Scripts[0].Tools[0]
			assert.Equal(t, "Plant", tool.Name)
			assert.Equal(t, api.ToolID("example.com/forest.Forest/Plant"), tool.ID, "or the program below has another one")
			tree := []api.Field{{Name: "Tree", Value: valueOf(t, "pine")}}
			answer, err := host.RunTool(api.ToolCall{Tool: tool.ID, Fields: tree, In3D: name == "deep", Act: api.ToolAct{Kind: api.ToolStroke, Places: []api.Vec3{{X: 1, Y: 2, Z: 3}}}})
			require.NoError(t, err)
			assert.Equal(t, 3.0, answer.Brush)
			require.Len(t, answer.Spawn, 1)
			assert.Equal(t, api.ToolChild{Template: api.RefTo[api.TemplateRef]("pine"), Place: want}, answer.Spawn[0])
			assert.Equal(t, fmt.Sprint(answer.Spawn, answer.Brush, nil), runGo(t, filepath.Join(dir, name), "run", "."), "a release answers the same")
		})
	}
}

func TestTwoPackagesWithTheSameName(t *testing.T) {
	skipIfShort(t)
	dir := modules(t, map[string]map[string]string{
		"forest": {"go.mod": "module example.com/forest", "forest.go": forest},
		"game": {
			"scripts/scripts.go": strings.Replace(forestGame, `_ "example.com/forest"`, "_ \"example.com/forest\"\n\t_ \"mygame/wood\"", 1),
			"wood/wood.go":       strings.Replace(forest, "package forest", "package wood", 1),
			"main.go":            strings.Replace(plantOnce, "IN3D", "false", 1),
		},
	})
	const problem = "two scripts are named Forest: example.com/forest.Forest and mygame/wood.Forest"
	_, err := scripting.Load(paths.OnDisk(dir).Join("game"), "mygame/scripts")
	require.ErrorContains(t, err, problem)
	release := exec.Command("go", "run", ".")
	release.Dir = filepath.Join(dir, "game")
	out, err := release.CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(out), problem)
}

// Nothing would call it, and it is not a mistake for the compiler.
func TestAnUpdateThatDoesNotFit(t *testing.T) {
	dir := modules(t, map[string]map[string]string{"game": {"scripts/scripts.go": `package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() { script.Register(func() script.Script { return &Gem{} }) }

type Gem struct{}

func (g *Gem) ScriptName() string { return "Gem" }

func (g *Gem) Update(ctx script.Context) {}

func Host() *script.Host { return script.NewHost() }
`}})
	_, err := scripting.Load(paths.OnDisk(dir).Join("game"), "mygame/scripts")
	assert.ErrorContains(t, err, "Update of Gem must be Update(ctx script.Context, dt float64)")
}

// skipIfShort marks a test as slow.
func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}
