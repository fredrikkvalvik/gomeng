package session

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// copyExample makes a copy of an example that is a module of its own, as real
// games are. It returns its directory and what changes a file in it.
func copyExample(t *testing.T, name string) (dir string, edit func(file, old, new string)) {
	t.Helper()
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	dir = t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(filepath.Join(root, "examples", name))))
	edit = func(file, old, new string) {
		t.Helper()
		path := filepath.Join(dir, file)
		text, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Contains(t, string(text), old)
		require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(text), old, new, 1)), 0o644))
	}
	edit("main.go", "github.com/fredrikkvalvik/gomeng/examples/"+name+"/scripts", name+"/scripts")
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.sum"), sums, 0o644))
	module := "module " + name + "\n\ngo 1.27\n\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => " + root + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte(module), 0o644))
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	out, err := tidy.CombinedOutput()
	require.NoError(t, err, "go mod tidy: %s", out)
	return dir, edit
}

func TestAGameWithAnotherEngineIsNotBuilt(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"game/go.mod":                 "module game\n\ngo 1.27\n\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => ../engine\n",
		"game/main.go":                "package main\n\nimport _ \"github.com/fredrikkvalvik/gomeng/engine\"\n\nfunc main() {}\n",
		"engine/go.mod":               "module github.com/fredrikkvalvik/gomeng\n\ngo 1.27\n",
		"engine/engine/engine.go":     "package engine\n",
		"engine/protocol/protocol.go": "package protocol\n\nconst Version = 1\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
	}
	game, err := FromSource(filepath.Join(dir, "game"), NewLog(func([]LogLine) {}))
	require.NoError(t, err)
	game.(*sourceDir).output = t.TempDir()
	_, err = game.Build(t.Context())
	assert.ErrorContains(t, err, "older than this gomeng")
}

// open starts a real game.
func (v *viewer) open(t *testing.T, dir string) *Session {
	t.Helper()
	out := v.output()
	game, err := FromSource(dir, out.Log)
	require.NoError(t, err)
	return Start(game, dir, out)
}

// This builds a real game and changes its code while it plays.
func TestTheRealGame(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Setenv(protocol.WindowlessEnv, "1")
	dir, edit := copyExample(t, "mover")
	v := &viewer{}
	session := v.open(t, dir)
	defer session.Close()
	wait := func(what string, done func(View) bool) View {
		t.Helper()
		return v.waitAtMost(t, 30*time.Second, what, done)
	}
	view := wait("running", func(v View) bool { return v.Phase == Running || v.Phase == Stopped })
	require.Empty(t, view.Problem)
	require.Equal(t, Running, view.Phase)
	id := view.Entities[0].ID
	session.Select(id)
	start := v.view().Selected.Transform.Position
	hits := make(chan *protocol.Placement, 1)
	session.Pick(start, func(hit *protocol.Placement) { hits <- hit })
	select {
	case hit := <-hits:
		require.NotNil(t, hit, "the square cannot be clicked")
		assert.Equal(t, id, hit.Entity)
	case <-time.After(5 * time.Second):
		require.Fail(t, "the game did not say what is at a point")
	}

	// What the code says comes from the example and from the engine, wherever Go has them.
	said := func(v View, script, field string) string {
		for _, s := range v.Types.Scripts {
			for _, f := range s.Fields {
				if s.Name == script && f.Name == field {
					return v.Comments.Of(f)
				}
			}
		}
		return ""
	}
	wait("comments", func(v View) bool { return said(v, "Mover", "Speed") != "" })
	at := slices.IndexFunc(scene.TransformFields(), func(f api.FieldShape) bool { return f.Name == "Rotation" })
	view = v.view()
	assert.NotEmpty(t, view.Comments.Of(scene.TransformFields()[at]))
	assert.NotEmpty(t, view.Comments.OfType(view.Components.In("Realtime")), "it has no fields")
	at = slices.IndexFunc(view.Types.Scripts, func(s api.ScriptType) bool { return s.Name == "Mover" })
	assert.NotEmpty(t, view.Comments.OfType(view.Types.Scripts[at].In))

	// A slow script on a small circle, so that starting over would show.
	for field, number := range map[scene.FieldName]float64{"Speed": 0.01, "Radius": 50} {
		require.NoError(t, session.Edit(scene.SetField{Entity: scene.EntityID(id), Component: moverIndex(t, v), Field: field, Value: float(number)}))
	}
	session.SetPlaying(true)
	// It may circle either way, so only how far it has come counts.
	furtherThan := func(at api.Vec2) func(View) bool {
		return func(v View) bool {
			return math.Abs(v.Selected.Transform.Position.Y-start.Y) > math.Abs(at.Y-start.Y)
		}
	}
	before := wait("moved", furtherThan(start)).Selected.Transform.Position

	// Broken compiled code leaves the game alone.
	edit("main.go", "func main() {", "func main() { broken")
	view = wait("build error", func(v View) bool { return strings.Contains(v.Problem, "main.go") })
	assert.Equal(t, Running, view.Phase)

	// Fixed code replaces it, and the script goes on around the same centre.
	edit("main.go", "func main() { broken", "func main() {")
	wait("rebuilding", func(v View) bool { return v.Rebuilding })
	view = wait("replaced", func(v View) bool { return !v.Rebuilding })
	require.Empty(t, view.Problem)
	assert.True(t, view.Playing)
	after := wait("moving on", furtherThan(before)).Selected.Transform.Position
	assert.InDelta(t, start.X+50, after.X, 1, "the script lost its state")

	// A new scene opens in the same game, and what scripts log arrives.
	edit("scripts/mover.go", "Speed  float64 // ", "Speed  float64 // changed: ")
	wait("a changed comment", func(v View) bool { return strings.HasPrefix(said(v, "Mover", "Speed"), "changed: ") })
	edit("scripts/mover.go", "func (m *Mover) Start(ctx script.Context) {", "func (m *Mover) Start(ctx script.Context) { ctx.Log(\"started\"); println(\"printed\");")
	require.NoError(t, session.NewScene("second", false))
	other, err := session.Add(New{})
	require.NoError(t, err)
	require.Eventually(t, func() bool { return slices.Contains(texts(v.log()), "scripts reloaded") }, 10*time.Second, 10*time.Millisecond)
	require.NoError(t, session.Edit(scene.AddComponent{Entity: other, Component: scene.ComponentData{Type: "Script", Fields: []api.Field{
		{Name: "Name", Value: api.Value{Kind: api.KindString, String: "Mover"}},
	}}}))
	session.SetPlaying(true)
	hasLogged := func(text string) func() bool {
		return func() bool { return slices.Contains(texts(v.log()), text) }
	}
	require.Eventually(t, hasLogged("started"), 10*time.Second, 10*time.Millisecond)
	require.Eventually(t, hasLogged("printed"), 10*time.Second, 10*time.Millisecond)
	line := v.log()[slices.Index(texts(v.log()), "started")]
	assert.Equal(t, "Mover", line.Script)
	assert.EqualValues(t, other, line.Entity)
	require.NoError(t, session.OpenScene("main.toml"))

	// Stop brings the scene back.
	session.Stop()
	wait("stopped", func(v View) bool { return v.Selected.Transform.Position == start })

	// The game reports broken scripts, and that they are fixed.
	edit("scripts/mover.go", "func (m *Mover) Start(", "func (m *Mover) Start(broken")
	wait("script error", func(v View) bool { return strings.Contains(v.Problem, "mover.go") })
	edit("scripts/mover.go", "func (m *Mover) Start(broken", "func (m *Mover) Start(")
	wait("scripts fixed", func(v View) bool { return v.Problem == "" })

	// The game takes in scripts that the editor makes, also in a package that is new to it.
	for typed, name := range map[string]string{"big bird": "BigBird", "enemies/Boss": "Boss"} {
		count := len(v.view().Selected.Components)
		made, err := session.NewScript(typed, id)
		require.NoError(t, err)
		require.Empty(t, made.Note)
		view = wait("the new script", func(v View) bool { return len(v.Selected.Components) > count || v.Problem != "" })
		require.Empty(t, view.Problem)
		assert.Equal(t, name, view.Selected.Components[count].Script)
		at, err := session.ScriptCode(name)
		require.NoError(t, err)
		assert.Equal(t, filepath.Base(made.Path), filepath.Base(at.File))
	}

	// A scene built in the editor runs, and is the same after saving and loading.
	added, err := session.Add(New{Parent: scene.EntityID(id)})
	require.NoError(t, err)
	session.Select(string(added))
	text := func(name, s string) []api.Field {
		return []api.Field{{Name: name, Value: api.Value{Kind: api.KindString, String: s}}}
	}
	for i, c := range []scene.ComponentData{
		{Type: "Sprite", Fields: text("Image", "assets/square.png")},
		{Type: "Script", Fields: text("Name", "Mover")},
	} {
		require.NoError(t, session.Edit(scene.AddComponent{Entity: added, Index: i, Component: c}))
	}
	session.SetPlaying(true)
	wait("the new entity moves", func(v View) bool { return v.Selected.Transform.Position != api.Vec2{} })
	require.NoError(t, session.Save(false))
	view = v.view()
	assert.Empty(t, view.Problem)
	assert.False(t, view.Unsaved)
	saved, warnings, err := scene.EngineTypes().Load(os.DirFS(dir), "scenes/main.toml")
	require.NoError(t, err)
	assert.Empty(t, warnings)
	entity := saved.Entity(string(added))
	require.NotNil(t, entity)
	assert.Equal(t, id, entity.Parent().ID())
	assert.Len(t, entity.Components, 2)
	assert.Zero(t, entity.Transform.Position, "movement by scripts must not be saved")
}

const windPackage = `package wind

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Compile(Name, Gust{}, GustRef{})
	script.RegisterData("gusts", func() Gust { return Gust{Force: 1} })
	script.RegisterPreview(func(p script.Preview, gust script.Ref[Gust]) {})
	script.RegisterWorkbench("Gust", func(w *script.Workbench[Gust]) {
		w.Panel("Force", func(t *script.Tool, g *Gust) {
			if t.Button("Stronger") {
				g.Force *= 2
			}
		})
	})
}

type Gust struct{ Force int }

type GustRef struct{ script.Ref[Gust] }

func Name(on script.Subject) string { return "breeze" }
`

// A package that calls script.Compile is compiled, also in the folder of the game. The editor
// builds the game again when the scripts begin or stop to use it, and when it changes. It also has
// what the package brings for its data.
func TestACompiledPackageOfTheGame(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Setenv(protocol.WindowlessEnv, "1")
	dir, edit := copyExample(t, "mover")
	v := &viewer{}
	session := v.open(t, dir)
	defer session.Close()
	v.waitAtMost(t, 30*time.Second, "running", func(v View) bool { return v.Phase == Running })
	session.SetPlaying(true)

	const gusts = "format = 1\n\n[[entry]]\nkey = \"squall\"\nforce = 4\n"
	require.NoError(t, os.Mkdir(filepath.Join(dir, "wind"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "wind", "wind.go"), []byte(windPackage), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "data"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "data", "gusts.toml"), []byte(gusts), 0o644))
	edit("scripts/mover.go", "import (", "import (\n\t\"mover/wind\"\n")
	edit("scripts/mover.go", "func (m *Mover) Update(ctx script.Context, dt float64) {", "var said bool\n\nfunc (m *Mover) Update(ctx script.Context, dt float64) {\n\tif !said {\n\t\tsaid = true\n\t\tctx.Log(\"in a \" + wind.Name(ctx))\n\t}")
	hasLogged := func(text string) func() bool {
		return func() bool { return slices.Contains(texts(v.log()), text) }
	}
	require.Eventually(t, hasLogged("in a breeze"), 30*time.Second, 10*time.Millisecond, "%v", texts(v.log()))
	edit("wind/wind.go", "breeze", "storm")
	require.Eventually(t, hasLogged("in a storm"), 30*time.Second, 10*time.Millisecond, "%v", texts(v.log()))
	assert.Empty(t, v.view().Problem)

	typeOf := func(view View) *api.DataType {
		at := slices.IndexFunc(view.Types.Data, func(d api.DataType) bool { return d.Name == "gusts" })
		if at < 0 {
			return nil
		}
		return &view.Types.Data[at]
	}
	gust := typeOf(v.view())
	require.NotNil(t, gust)
	assert.True(t, gust.Preview)
	require.NotNil(t, gust.Workbench)
	squall := Place{Table: "gusts", Key: "squall"}
	clicked := api.ToolCall{Tool: gust.Workbench.ID, Key: "squall", Fields: []api.Field{{Name: "Force", Value: whole(4)}}, Act: api.ToolAct{Kind: api.ToolClick, ID: "Force/Stronger"}}
	problems := make(chan string, 1)
	session.UseTool(ToolPlace{Place: squall}, clicked, false, func(_ api.ToolAnswer, problem string) { problems <- problem })
	assert.Empty(t, <-problems)
	require.NoError(t, session.Save(false))
	saved, err := os.ReadFile(filepath.Join(dir, "data", "gusts.toml"))
	require.NoError(t, err)
	assert.Contains(t, string(saved), "force = 8")

	// When nothing imports it any more, all that it added is gone, and the file stays.
	edit("scripts/mover.go", "\t\"mover/wind\"\n", "")
	edit("scripts/mover.go", "wind.Name(ctx)", "\"calm\"")
	require.Eventually(t, hasLogged("in a calm"), 30*time.Second, 10*time.Millisecond, "%v", texts(v.log()))
	view := v.waitAtMost(t, 30*time.Second, "without the package", func(v View) bool { return typeOf(v) == nil && v.Phase == Running && !v.Rebuilding })
	assert.Equal(t, "gusts: the game has no type of data with that name", view.Problem)
	require.NoError(t, session.Save(false))
	after, err := os.ReadFile(filepath.Join(dir, "data", "gusts.toml"))
	require.NoError(t, err)
	assert.Equal(t, string(saved), string(after))
}

const gateScript = `package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() { script.Register(func() script.Script { return &Gate{} }) }

// Gate spawns somebody, and goes to another scene a little later.
type Gate struct {
	Template script.TemplateRef
	Next     script.SceneRef
	Time     float64
}

func (g *Gate) ScriptName() string { return "Gate" }

func (g *Gate) Start(ctx script.Context) { ctx.Spawn(g.Template, script.Vec2{X: 9}) }

func (g *Gate) Update(ctx script.Context, dt float64) {
	if g.Time += dt; g.Time > 0.5 {
		ctx.SwitchScene(g.Next)
	}
}
`

const gateScene = `
[[entity]]
id = "gate11"
name = "Gate"
position = [0.0, 0.0]

[[entity.component]]
type = "Script"
name = "Gate"
fields = { Next = "won", Template = "" }
`

// A template that is made in the editor is there in a real game, which then goes to a scene
// that is not open in the editor.
func TestARealTemplate(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Setenv(protocol.WindowlessEnv, "1")
	dir, _ := copyExample(t, "mover")
	write := func(path, text string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, path), []byte(text), 0o644))
	}
	main, err := os.ReadFile(filepath.Join(dir, "scenes/main.toml"))
	require.NoError(t, err)
	write("scripts/gate.go", gateScript)
	write("scenes/main.toml", string(main)+gateScene)
	write("scenes/won.toml", "format = 1\n\n[[entity]]\nid = \"star11\"\nname = \"Star\"\nposition = [5.0, 0.0]\n")
	v := &viewer{}
	session := v.open(t, dir)
	defer session.Close()
	wait := func(what string, done func(View) bool) View {
		t.Helper()
		return v.waitAtMost(t, 30*time.Second, what, done)
	}
	view := wait("running", func(v View) bool { return v.Phase == Running || v.Phase == Stopped })
	require.Empty(t, view.Problem)
	find := func(v View, name string) string {
		for _, e := range v.Entities {
			if e.Name == name {
				return e.ID
			}
		}
		return ""
	}
	text := func(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }

	require.NoError(t, session.NewTemplate("boss"))
	boss := scene.EntityID(find(v.view(), "boss"))
	for _, edit := range []scene.Edit{
		scene.AddComponent{Entity: boss, Index: 0, Component: scene.ComponentData{Type: "Sprite", Fields: []api.Field{{Name: "Image", Value: text("assets/square.png")}}}},
		scene.AddComponent{Entity: boss, Index: 1, Component: scene.ComponentData{Type: "Script", Fields: []api.Field{{Name: "Name", Value: text("Mover")}}}},
		scene.SetField{Entity: boss, Component: 1, Field: "Radius", Value: api.Value{Kind: api.KindFloat, Float: 7}},
	} {
		require.NoError(t, session.Edit(edit))
	}
	require.NoError(t, session.Save(false))
	require.NoError(t, session.OpenScene("main.toml"))
	gate := find(v.view(), "Gate")
	require.NoError(t, session.Edit(scene.SetField{Entity: scene.EntityID(gate), Component: 0, Field: "Template", Value: text("boss")}))
	edited := v.view().Entities

	session.SetPlaying(true)
	view = wait("the boss", func(v View) bool { return find(v, "boss") != "" })
	session.Select(find(view, "boss"))
	wait("its values", func(v View) bool {
		return v.Selected != nil && slices.ContainsFunc(v.Selected.Components, func(c protocol.ComponentState) bool {
			return slices.ContainsFunc(c.Fields, func(f api.Field) bool { return f.Name == "Radius" && f.Value.Float == 7 })
		})
	})
	view = wait("the star", func(v View) bool { return v.Elsewhere == "won.toml" && find(v, "Star") != "" })
	assert.Equal(t, edited, view.Entities[:len(edited)], "the edited scene stays in view")
	session.Stop()
	view = wait("stopped", func(v View) bool { return v.Elsewhere == "" })
	assert.Equal(t, edited, view.Entities)
	assert.Empty(t, view.Problem)
}

// moverIndex finds the script among the selected entity's components.
func moverIndex(t *testing.T, v *viewer) int {
	t.Helper()
	for i, c := range v.view().Selected.Components {
		if c.Script == "Mover" {
			return i
		}
	}
	require.Fail(t, "the mover example has no script")
	return -1
}
