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
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

const walker = `package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func Host() *script.Host { return script.NewHost() }

func init() { script.Register(func() script.Script { return &Walker{} }) }

type Walker struct{ steps int }

func (w *Walker) ScriptName() string { return "Walker" }

func (w *Walker) Update(ctx script.Context, dt float64) {
	w.steps++
	ctx.SetPosition(script.Vec2{X: float64(w.steps), Y: 1})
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
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	out, err := tidy.CombinedOutput()
	require.NoError(t, err, "go mod tidy: %s", out)

	m, err := scripting.NewManager(dir, nil)
	require.NoError(t, err)
	e := &entity{}
	require.NoError(t, m.Attach("Walker", e))
	runUntil := func(what string, done func() bool) {
		t.Helper()
		for deadline := time.Now().Add(20 * time.Second); !done(); time.Sleep(5 * time.Millisecond) {
			require.True(t, time.Now().Before(deadline), "timed out: %s", what)
			m.Update(0.016)
		}
	}
	runUntil("first steps", func() bool { return e.pos.X >= 3 })

	// A good edit takes effect and the private state survives.
	before := e.pos
	write("scripts/walker.go", strings.Replace(walker, "Y: 1}", "Y: 2}", 1))
	runUntil("good edit", func() bool { return e.pos.Y == 2 })
	assert.Greater(t, e.pos.X, before.X, "state was lost")

	// A broken edit is reported and leaves the old script running.
	var logs bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	write("scripts/walker.go", walker+"\nfunc broken( {")
	settle := time.Now().Add(2 * time.Second)
	at := e.pos.X
	runUntil("broken edit", func() bool { return time.Now().After(settle) })
	assert.Greater(t, e.pos.X, at, "the old script stopped")
	assert.Equal(t, 2.0, e.pos.Y, "the old script was replaced")
	assert.Contains(t, logs.String(), "walker.go:21", "the log does not say where the error is")

	// A panicking edit is skipped, and fixing it carries on with the state.
	write("scripts/walker.go", strings.Replace(walker, "w.steps++", `panic("oops")`, 1))
	stopped := func() bool { p := e.pos; m.Update(0.016); return e.pos == p }
	runUntil("panicking edit", stopped)
	at = e.pos.X
	e.pos = api.Vec2{}
	write("scripts/walker.go", strings.Replace(walker, "Y: 1}", "Y: 3}", 1))
	runUntil("fixed edit", func() bool { return e.pos.Y == 3 })
	assert.Greater(t, e.pos.X, at, "state was lost")
}
