//go:build dev

package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

const windyScripts = `package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
)

func Host() *script.Host {
	return script.NewHost(breeze.New(breeze.Settings{Strength: 1, Gust: gust}))
}

func gust(seconds float64) float64 { return 1 }

func init() { script.Register(func() script.Script { return &Leaf{} }) }

type Leaf struct{ Moves int }

func (l *Leaf) ScriptName() string { return "Leaf" }

func (l *Leaf) Handlers() []script.Handler { return []script.Handler{script.On(l.move)} }

func (l *Leaf) move(ctx script.Context, m breeze.Moved) { l.Moves++ }

func (l *Leaf) Start(ctx script.Context) { breeze.Carry(ctx, script.Vec2{X: 10}) }

`

const windyScene = `format = 1

[[entity]]
id = "leaf"
name = "Leaf"
position = [0.0, 0.0]

[[entity.component]]
type = "Script"
name = "Leaf"
`

// windy is a game in a module of its own, whose scripts can change.
type windy struct {
	*game
	t    *testing.T
	logs *bytes.Buffer
}

func newWindy(t *testing.T) *windy {
	t.Helper()
	root, err := filepath.Abs("..")
	require.NoError(t, err)
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	require.NoError(t, err)
	// With what the engine requires there is nothing left to tidy up.
	_, requires, _ := strings.Cut(string(mod), "\n")
	t.Chdir(t.TempDir())
	w := &windy{t: t}
	w.write("go.sum", string(sums))
	w.write("go.mod", "module mygame\n"+requires+"\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => "+root+"\n")
	w.write("scenes/main.toml", windyScene)
	w.write("scripts/scripts.go", windyScripts)
	w.logs = logged(t)
	return w
}

func (w *windy) write(name, text string) {
	w.t.Helper()
	require.NoError(w.t, os.MkdirAll(filepath.Dir(name), 0o755))
	require.NoError(w.t, os.WriteFile(name, []byte(text), 0o644))
}

func (w *windy) start() error {
	g, err := newGame(api.GameSettings{Width: 200, Height: 100}, nil)
	if err != nil {
		return err
	}
	w.t.Cleanup(g.scripts.Close)
	w.game = g
	return g.open(api.RefTo[api.SceneRef]("main"))
}

// change writes other scripts and waits until the log has some text.
func (w *windy) change(from, to, until string) {
	w.t.Helper()
	require.Contains(w.t, windyScripts, from)
	w.logs.Reset()
	w.write("scripts/scripts.go", strings.Replace(windyScripts, from, to, 1))
	w.until(until)
}

// until waits until a reload has written some text in the log.
func (w *windy) until(text string) {
	w.t.Helper()
	require.Eventually(w.t, func() bool {
		w.scripts.Reload(w.spawnWished)
		return strings.Contains(w.logs.String(), text)
	}, 20*time.Second, 5*time.Millisecond, w.logs.String())
}

func TestSystemsOfAPreview(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	g.step(0.5)
	v.ask("boards", "one")
	waitForPreview(t, g)
	g.previews.update(g)
	assert.Less(t, blownIn(g.previews.of(0).game), 0.5)
	assert.Equal(t, 0.5, blownIn(g))
}

func TestSystemsReload(t *testing.T) {
	skipIfShort(t)
	w := newWindy(t)
	require.NoError(t, w.start())
	w.step(0.5)
	w.step(0.5)
	require.Equal(t, 10., placeOf(w.game, "leaf"), w.logs.String())

	w.change("Strength: 1", "Strength: 3", "scripts reloaded")
	assert.Equal(t, 1., blownIn(w.game))
	w.step(0.5)
	assert.Equal(t, 25., placeOf(w.game, "leaf"), "new settings, and the same things are carried")

	// What cannot be loaded leaves everything as it is.
	w.change("Strength: 1", "Strength: -1", "scripts not reloaded, keeping the old ones")
	assert.Contains(t, w.ScriptProblem(), "the wind cannot be weaker than 0")
	w.step(0.5)
	assert.Equal(t, 40., placeOf(w.game, "leaf"))
}

func TestSystemsThatDoNotReload(t *testing.T) {
	skipIfShort(t)
	w := newWindy(t)
	require.NoError(t, w.start())
	w.step(0.5)
	w.change("NewHost(", "NewHost(breeze.New(breeze.Settings{}), ", "scripts not reloaded, keeping the old ones")
	assert.Contains(t, w.ScriptProblem(), "breeze.Weather twice")
	w.step(0.5)
	assert.Equal(t, 10., placeOf(w.game, "leaf"), "the old ones go on")

	// The settings can have functions of the scripts, and these can be wrong.
	w.change("return 1 }", "for { } }", "scripts reloaded")
	before := time.Now()
	w.step(0.5)
	assert.Less(t, time.Since(before), 10*time.Second)
	assert.Contains(t, w.ScriptProblem(), "system github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze.Weather: panic")
	w.change("return 1 }", "return 2 }", "scripts reloaded")
	assert.Empty(t, w.ScriptProblem())
	w.step(0.5)
	assert.Equal(t, 20., placeOf(w.game, "leaf"))
}
