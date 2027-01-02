//go:build dev

package scripting_test

import (
	"bytes"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

const steps = `package steps

// Height is how high the walker walks.
const Height = 1
`

const walker = `package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"

	"mygame/steps"
)

func Host() *script.Host { return script.NewHost() }

func init() {
	script.Register(func() script.Script { return &Walker{} })
	script.RegisterData("shoes", func() Shoe { return Shoe{} })
}

type Shoe struct{ Sole float64 }

type Walker struct {
	Shoe  script.Ref[Shoe]
	steps int
}

func (w *Walker) ScriptName() string { return "Walker" }

func (w *Walker) Update(ctx script.Context, dt float64) {
	w.steps++
	boot, _ := w.Shoe.Get()
	ctx.SetPosition(script.Vec2{X: float64(w.steps), Y: steps.Height + boot.Sole})
}

func (w *Walker) SaveState() ([]byte, error)  { return script.Encode(w.steps) }
func (w *Walker) LoadState(data []byte) error { return script.Decode(data, &w.steps) }
`

// Runs a game that is its own Go module, as real games are, and edits its
// script while it runs.
func TestReloadOnSave(t *testing.T) {
	skipIfShort(t)
	dir, root := t.TempDir(), "../.."
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	abs, err := filepath.Abs(root)
	require.NoError(t, err)
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)
	write("go.sum", string(sums))
	write("go.mod", "module mygame\n\ngo 1.27\n\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => "+abs+"\n")
	write("scripts/walker.go", walker)
	write("steps/steps.go", steps)
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	out, err := tidy.CombinedOutput()
	require.NoError(t, err, "go mod tidy: %s", out)

	m, err := scripting.NewManager(paths.OnDisk(dir), os.DirFS(dir), nil)
	require.NoError(t, err)
	var watched []api.DataTable
	m.WatchData(func(tables []api.DataTable) { watched = tables })
	sole := func() float64 { return watched[0].Entries[0].Fields[0].Value.Float }
	require.NoError(t, m.FollowData())
	e := &entity{}
	_, err = m.Attach("Walker", []api.Field{{Name: "Shoe", Value: valueOf(t, "boot")}}, e)
	require.NoError(t, err)
	runUntil := func(what string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); !done(); time.Sleep(5 * time.Millisecond) {
			require.True(t, time.Now().Before(deadline), "timed out: %s", what)
			m.Reload(nobodyNew)
			m.Update(steady(0.016), nobodyNew)
		}
	}
	runUntil("first steps", func() bool { return e.pos.X >= 3 })

	// A good edit takes effect and the private state survives.
	before := e.pos
	write("scripts/walker.go", strings.Replace(walker, "Y: steps.Height + boot.Sole}", "Y: 1 + steps.Height + boot.Sole}", 1))
	runUntil("good edit", func() bool { return e.pos.Y == 2 })
	assert.Greater(t, e.pos.X, before.X, "state was lost")

	// A broken edit is reported and leaves the old script running.
	var logs bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	write("scripts/walker.go", walker+"\nfunc broken( {")
	runUntil("broken edit", func() bool { return strings.Contains(logs.String(), "walker.go:34") })
	at := e.pos.X
	m.Update(steady(0.016), nobodyNew)
	assert.Equal(t, api.Vec2{X: at + 1, Y: 2}, e.pos, "the old script is not running")

	// A panicking edit is skipped, and fixing it carries on with the state.
	write("scripts/walker.go", strings.Replace(walker, "w.steps++", `panic("oops")`, 1))
	stopped := func() bool { p := e.pos; m.Update(steady(0.016), nobodyNew); return e.pos == p }
	runUntil("panicking edit", stopped)
	at = e.pos.X
	e.pos = api.Vec2{}
	write("scripts/walker.go", strings.Replace(walker, "Y: steps.Height + boot.Sole}", "Y: 2 + steps.Height + boot.Sole}", 1))
	runUntil("fixed edit", func() bool { return e.pos.Y == 3 })
	assert.Greater(t, e.pos.X, at, "state was lost")

	// So does an edit to another package of the game.
	at = e.pos.X
	write("steps/steps.go", strings.Replace(steps, "= 1", "= 5", 1))
	runUntil("edit of a package", func() bool { return e.pos.Y == 7 })
	assert.Greater(t, e.pos.X, at, "state was lost")

	// Data counts as soon as its file is there, and a broken file changes nothing.
	write("data/shoes.toml", "format = 1\n[[entry]]\nkey = \"boot\"\nsole = 0.5\n")
	runUntil("new data", func() bool { return e.pos.Y == 7.5 })
	assert.Equal(t, 0.5, sole(), "who watches the data has it too")
	logs.Reset()
	write("data/shoes.toml", "format = 1\n[[entry]]\nkey = \"boot\"\nsole = \n")
	runUntil("broken data", func() bool { return strings.Contains(m.Problem(), "shoes.toml") })
	assert.Equal(t, 7.5, e.pos.Y)

	// Data that needs new code, whichever is there first.
	at = e.pos.X
	write("data/shoes.toml", "format = 1\n[[entry]]\nkey = \"boot\"\nsole = 1\nheel = 2\n")
	write("scripts/walker.go", strings.NewReplacer("Sole float64", "Sole, Heel float64", "+ boot.Sole", "+ boot.Sole + boot.Heel").Replace(walker))
	runUntil("data and code", func() bool { return e.pos.Y == 8 })
	assert.Empty(t, m.Problem())
	assert.Greater(t, e.pos.X, at, "state was lost")

	// With an editor, the files no longer count, but its data does, also in new code.
	boot := func(sole float64) []api.DataTable {
		fields := []api.Field{{Name: "Sole", Value: valueOf(t, sole)}}
		return []api.DataTable{{Name: "shoes", Entries: []api.DataEntry{{Key: "boot", Fields: fields}}}}
	}
	known := m.Types()
	require.NoError(t, m.SetData(boot(3)))
	assert.Same(t, known, m.Types(), "the scripts are the same")
	runUntil("data of the editor", func() bool { return e.pos.Y == 8 })
	assert.Equal(t, 3.0, sole())
	require.NoError(t, m.EditData(data.SetField{Table: "shoes", Key: "boot", Field: "Sole", Value: valueOf(t, 4.)}))
	assert.Equal(t, 4.0, sole())
	write("data/shoes.toml", "format = 1\n")
	before = e.pos
	types := m.Types()
	write("scripts/walker.go", strings.Replace(walker, "Y: steps.Height", "Y: 10 + steps.Height", 1))
	runUntil("new code", func() bool { return e.pos.Y == 19 })
	assert.NotSame(t, types, m.Types())
	assert.Greater(t, e.pos.X, before.X, "state was lost")
}
