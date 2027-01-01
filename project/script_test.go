package project

import (
	"go/build"
	"go/format"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// tricky are names that could give a file that Go leaves out, or code that does not compile.
// TestNewGame runs a game with all of them, in both modes.
var tricky = []string{
	"Bird", "big bird", "Walk_test", "Menu_dev", "Menu release", "On_linux", "On-windows", "Fast_amd64", "Linux",
	"Aux", "Script", "Context", "Dt", "Ctx", "Update", "Start", "Type", "String", "Init", "T", "Ærlig", "level 2 boss", "main",
}

const birdCode = `package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Bird{} })
}

// Bird is a script.
type Bird struct {
}

func (b *Bird) ScriptName() string { return "Bird" }

func (b *Bird) Start(ctx script.Context) {}

func (b *Bird) Update(ctx script.Context, dt float64) {}
`

func read(t *testing.T, path paths.OnDisk) string {
	t.Helper()
	content, err := os.ReadFile(string(path))
	require.NoError(t, err)
	return string(content)
}

func TestNewScript(t *testing.T) {
	dir := folder(t, map[paths.InGame]string{"scripts/scripts.go": "package scripts\n"})
	made, err := NewScript(t.Context(), dir, "Bird")
	require.NoError(t, err)
	assert.Equal(t, Script{Name: "Bird", Path: dir.Join("scripts/bird.go")}, made)
	assert.Equal(t, birdCode, read(t, made.Path))
}

func TestNamesOfScripts(t *testing.T) {
	for typed, want := range map[string][2]string{
		"BigBird": {"BigBird", "bigbird.go"}, " big  bird ": {"BigBird", "bigbird.go"}, "big_bird": {"BigBird", "bigbird.go"},
		"Bird_test": {"BirdTest", "birdtest.go"}, "aux": {"Aux", "auxscript.go"}, "ærlig": {"Ærlig", "ærlig.go"}, "level 2 boss": {"Level2Boss", "level2boss.go"},
	} {
		name, err := scriptName(typed)
		require.NoError(t, err, typed)
		assert.Equal(t, want, [2]string{string(name), string(scriptFile(name))}, typed)
	}
	for _, typed := range []string{"", " ", "_", "2nd", "Bird!", "a.b", "../bird", "bird.go", `B"`, "鳥"} {
		_, err := scriptName(typed)
		assert.ErrorContains(t, err, "cannot be the name of a script", typed)
	}
}

func TestGoTakesEveryNewScript(t *testing.T) {
	dir := folder(t, map[paths.InGame]string{"scripts/scripts.go": "package scripts\n"})
	for _, typed := range tricky {
		made, err := NewScript(t.Context(), dir, typed)
		require.NoError(t, err, typed)
		code := read(t, made.Path)
		formatted, err := format.Source([]byte(code))
		require.NoError(t, err, typed)
		assert.Equal(t, string(formatted), code, typed)
		for _, system := range []string{"darwin", "linux", "windows"} {
			on := build.Default
			on.GOOS, on.GOARCH = system, "arm64"
			taken, err := on.MatchFile(string(made.Path.Folder()), string(made.Path.Base()))
			assert.NoError(t, err)
			assert.True(t, taken, "%s on %s", made.Path, system)
		}
	}
}

func TestANewScriptTakesNoNameThatIsThere(t *testing.T) {
	files := map[paths.InGame]string{
		"scripts/scripts.go":      "package play\n\nimport Sums \"math\"\n\nfunc Host() float64 { return Sums.Pi }\n",
		"scripts/a.go":            "package play\n\ntype Walk struct{}\n\nvar Fast, Slow = 1, 2\n\nconst Most = 3\n\nfunc (Walk) Free() {}\n",
		"scripts/a_test.go":       "package play\n\nfunc Helper() {}\n",
		"scripts/b_test.go":       "package play_test\n\nfunc Outside() {}\n",
		"scripts/broken.go":       "package play\n\ntype Half struct{}\n\nfunc oops( {\n",
		"scripts/people/hero.go":  "package people\n\ntype Person struct{}\n\nfunc (p *Person) ScriptName() string { return \"Hero\" }\n",
		"scripts/BigBird.go":      "package play\n",
		"scripts/on_plan9.go":     "package play\n\ntype Rare struct{}\n",
		"scripts/readme/notes.md": "",
	}
	dir := folder(t, files)
	for typed, problem := range map[string]string{
		"Host": "something called Host already", "Walk": "something called Walk already", "Slow": "something called Slow already",
		"Most": "something called Most already", "Helper": "something called Helper already", "Half": "something called Half already",
		"Sums": "something called Sums already", "Rare": "something called Rare already",
		"Hero": "there is a script Hero already", "big bird": "there is a file " + filepath.Join("scripts", "BigBird.go") + " already", "A": "there is a file",
	} {
		_, err := NewScript(t.Context(), dir, typed)
		assert.ErrorContains(t, err, problem, typed)
	}
	for path, content := range files {
		assert.Equal(t, content, read(t, path.OnDisk(dir)))
	}
	for _, typed := range []string{"Outside", "Free", "Person"} {
		made, err := NewScript(t.Context(), dir, typed)
		require.NoError(t, err, typed)
		assert.Contains(t, read(t, made.Path), "package play\n", "the name that the others have")
	}
	_, err := NewScript(t.Context(), paths.OnDisk(t.TempDir()), "Bird")
	assert.ErrorIs(t, err, os.ErrNotExist, "without a folder scripts")
}
