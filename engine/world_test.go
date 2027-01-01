package engine

import (
	"bytes"
	"fmt"
	"image"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// small is a game with templates and a global scene.
var small = sync.OnceValues(func() (*game, error) {
	settings, err := data.LoadSettings(os.DirFS("."))
	if err != nil {
		return nil, err
	}
	return newGame(settings, scripts.Host())
})

// newSmall returns the game at its start, as if the editor had opened its
// scene. do says what the entity First does in its first update.
func newSmall(t testing.TB, do string) *game {
	t.Helper()
	t.Chdir("testdata/world")
	g, err := small()
	require.NoError(t, err)
	g.disk, err = newDisk("") // it is the same game in every test
	require.NoError(t, err)
	g.source, g.sounds.source, g.fonts.source = anywhere{}, anywhere{}, anywhere{} // also what a test makes
	g.editor, g.over, g.alone = editorlink.None, false, false
	clear(g.warned)
	clear(g.models)
	g.overlays = overlays{}
	require.NoError(t, g.Load(fromFile(t, "scenes/main.toml")))
	verb, what, _ := strings.Cut(do, " ")
	setFirst(t, g, "Do", textValue(verb))
	switch verb {
	case "spawn", "adopt":
		setFirst(t, g, "Made", textValue(what))
		setFirst(t, g, "Whom", entityValue("second"))
	case "destroy", "dress":
		setFirst(t, g, "Whom", entityValue(api.EntityID(what)))
	case "switch":
		setFirst(t, g, "Next", textValue(what))
	}
	return g
}

// setFirst sets a field of the script on the entity First.
func setFirst(t testing.TB, g *game, field api.FieldName, to api.Value) {
	t.Helper()
	require.NoError(t, g.Apply(scene.SetField{Entity: "first1", Component: 0, Field: field, Value: to}))
}

func textValue(s string) api.Value { return api.Value{Kind: api.KindString, String: s} }

func entityValue(id api.EntityID) api.Value { return id.Ref().Value() }

// entityRef makes a text in a test point to an entity.
func entityRef(id api.EntityID) api.EntityRef { return id.Ref() }

// isEntity is assert.Equal for IDs, with types that the compiler checks.
func isEntity(t *testing.T, want, got api.EntityID, why ...any) {
	t.Helper()
	assert.Equal(t, want, got, why...)
}

// field returns a field of the first script on an entity, as it is now.
func field(t *testing.T, g *game, e *scene.Entity, name api.FieldName) api.Value {
	t.Helper()
	require.NotNil(t, e)
	fields, err := g.ScriptFields(e.Components[0])
	require.NoError(t, err)
	for _, f := range fields {
		if f.Name == name {
			return f.Value
		}
	}
	require.Fail(t, "no field "+string(name))
	return api.Value{}
}

func named(g *game, name string) *scene.Entity {
	return g.find(func(e *scene.Entity) bool { return e.Name == name })
}

func births(t *testing.T, g *game) int64 { return field(t, g, named(g, "Counter"), "Births").Int }

// add puts an entity in the scene that is being edited.
func add(t *testing.T, g *game, data scene.EntityData) {
	t.Helper()
	require.NoError(t, g.Apply(atTheEnd(g.current.scene, []scene.EntityData{data})))
}

func namesOf(entities []*scene.Entity) (names []string) {
	for _, e := range entities {
		names = append(names, e.Name)
	}
	return names
}

func namesOfOthers(others []editorlink.Other) (names []string) {
	for _, o := range others {
		names = append(names, o.Entity.Name)
	}
	return names
}

func logged(t *testing.T) *bytes.Buffer {
	var logs bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	return &logs
}

func TestSpawn(t *testing.T) {
	g := newSmall(t, "spawn enemy")
	g.step(1)
	enemy := named(g, "Enemy")
	require.NotNil(t, enemy)
	assert.Equal(t, api.Vec2{X: 10, Y: 20}, enemy.Transform.Position, "it updates only from the next step")
	assert.Same(t, enemy, named(g, "Hat").Parent())
	assert.Equal(t, entityValue("first1"), field(t, g, enemy, "Heard"), "it starts, and then gets the message")
	assert.EqualValues(t, 4, births(t, g))
	_, others := g.Running()
	assert.Equal(t, []string{"Counter", "Enemy", "Hat"}, namesOfOthers(others))
	assert.Equal(t, editorlink.Other{Entity: named(g, "Counter"), Scene: "scenes/global.toml"}, others[0])
	assert.Equal(t, editorlink.Other{Entity: enemy, Scene: "scenes/main.toml", Made: true}, others[1])

	g.step(1)
	assert.Equal(t, 11.0, enemy.Transform.Position.X)
	assert.Len(t, g.entities(), 6, "it is made once")
}

func TestSpawnUnder(t *testing.T) {
	g := newSmall(t, "adopt enemy")
	g.step(1)
	enemy := named(g, "Enemy")
	require.NotNil(t, enemy)
	assert.Same(t, named(g, "Second"), enemy.Parent())
	assert.Equal(t, api.Vec2{X: 10, Y: 20}, enemy.Transform.Position)
	require.NoError(t, g.Apply(scene.RemoveEntity{Entity: "second"}))
	assert.Nil(t, named(g, "Enemy"), "it goes with its parent")
}

func TestSpawnUnderNobody(t *testing.T) {
	logs := logged(t)
	g := newSmall(t, "adopt enemy")
	setFirst(t, g, "Whom", entityValue("nobody"))
	g.step(1)
	assert.Nil(t, named(g, "Enemy"), "the parent does not exist")
	assert.Empty(t, logs.String())
}

func TestSpawnUnderInTheGlobalScene(t *testing.T) {
	g := newSmall(t, "")
	_, err := g.spawn("global", api.RefTo[api.TemplateRef]("enemy"), api.Vec2{})
	require.NoError(t, err)
	g.step(1)
	assert.Same(t, g.global, g.worldOf(named(g, "Enemy").ID()))
	require.NoError(t, g.switchScene(api.RefTo[api.SceneRef]("other")))
	assert.NotNil(t, named(g, "Enemy"), "it stays")
}

func TestScriptsChangeHowThingsLook(t *testing.T) {
	logs := logged(t)
	g := newSmall(t, "dress second")
	setFirst(t, g, "Label", entityValue("label1"))
	add(t, g, scene.EntityData{ID: "label1", Name: "Label", Parent: "child1", Transform: scene.NewTransform(),
		Components: []scene.ComponentData{{Type: "Text"}}})
	g.step(1)
	second := g.Entity("second")
	assert.Equal(t, 90.0, second.Transform.Rotation)
	assert.Equal(t, api.Vec2{X: 2, Y: 3}, second.Transform.Scale)
	assert.Equal(t, 4, second.Transform.Layer)
	assert.Equal(t, "Text!", scene.ComponentsOf[scene.Text](g.Entity("label1"))[0].Text)
	assert.Contains(t, logs.String(), "has no Text component")
}

func TestSpawnBySpawned(t *testing.T) {
	g := newSmall(t, "spawn nest")
	g.step(1)
	assert.Nil(t, named(g, "Enemy"))
	g.step(1)
	assert.NotNil(t, named(g, "Enemy"))
}

func TestSpawnThatFails(t *testing.T) {
	logs := logged(t)
	g := newSmall(t, "spawn missing")
	g.step(1)
	assert.Contains(t, logs.String(), "templates/missing.toml")
	assert.Len(t, g.entities(), 4)
	assert.Empty(t, g.ScriptProblem())
}

func TestDestroy(t *testing.T) {
	g := newSmall(t, "destroy second")
	second := named(g, "Second")
	g.step(1)
	assert.Nil(t, g.Entity("second"))
	assert.Nil(t, g.Entity("child1"), "what moves with it goes too")
	assert.Equal(t, 0.0, second.Transform.Position.X, "it still updates in the step that removes it")
	assert.Len(t, g.current.scripts, 1)
	g.step(1)
	assert.Equal(t, 0.0, second.Transform.Position.X)
}

func TestDestroySeveralAtOnce(t *testing.T) {
	logs := logged(t)
	g := newSmall(t, "")
	require.NotNil(t, g.Entity("child1"))
	g.wishes.destroy = []api.EntityID{"second", "child1", "second", "missing", "first1"}
	g.step(1)
	for _, id := range []api.EntityID{"second", "child1", "first1"} {
		assert.Nil(t, g.Entity(id), id)
	}
	assert.Empty(t, g.current.scripts, "their scripts are gone too")
	assert.Empty(t, logs.String(), "one that is gone already is no problem")
}

func oneOfMany(i int) api.EntityID { return api.EntityID(fmt.Sprintf("many%d", i)) }

// BenchmarkDestroy40 measures the end of an update in which 40 of 300 entities go.
func BenchmarkDestroy40(b *testing.B) {
	g := newSmall(b, "")
	grow := func(from, to int) {
		for i := from; i < to; i++ {
			require.NoError(b, g.add(g.current, []scene.EntityData{touchable(oneOfMany(i), "Feeler", 0, 0)}))
		}
	}
	grow(40, 300)
	for b.Loop() {
		b.StopTimer()
		grow(0, 40)
		for i := range 40 {
			g.wishes.destroy = append(g.wishes.destroy, oneOfMany(i))
		}
		b.StartTimer()
		g.carryOut()
	}
}

// BenchmarkScripts1000 measures an update of 1000 entities with a script and a picture each.
func BenchmarkScripts1000(b *testing.B) {
	g := newSmall(b, "")
	for i := range 1000 {
		square := part(b, oneOfMany(i), "", &scene.Panel{Size: api.Vec2{X: 8, Y: 8}, Color: "#ffffff"})
		require.NoError(b, g.add(g.current, []scene.EntityData{withScript(placed(square, float64(i%40)*5, float64(i/40)*4), "Feeler")}))
	}
	for b.Loop() {
		g.step(1. / 60)
	}
}

func TestSwitchScene(t *testing.T) {
	g := newSmall(t, "switch other")
	g.step(1)
	assert.NotNil(t, named(g, "Other"))
	assert.Nil(t, named(g, "First"))
	file, others := g.Running()
	assert.EqualValues(t, "scenes/other.toml", file)
	assert.Equal(t, []string{"Counter", "Other"}, namesOfOthers(others))
	assert.EqualValues(t, 4, births(t, g), "its scripts have started, and the global scene goes on")
	assert.Equal(t, api.Vec2{}, named(g, "Other").Transform.Position, "but no time has passed")
	g.step(1)
	assert.EqualValues(t, 4, births(t, g), "they start only once")

	// Edits to the scene in the editor do not touch this one.
	require.NoError(t, g.Apply(scene.RemoveEntity{Entity: "first1"}))
	assert.NotNil(t, named(g, "Other"))

	require.NoError(t, g.Load(fromFile(t, "scenes/main.toml")))
	file, others = g.Running()
	assert.Empty(t, file)
	assert.Equal(t, []string{"Counter"}, namesOfOthers(others))
	assert.Zero(t, births(t, g), "the global scene starts over too")
}

// A scene that starts over has entities with the same IDs, but they are others.
func TestMessagesGoWithTheirScene(t *testing.T) {
	for _, do := range []string{"send", "announce"} {
		t.Run(do, func(t *testing.T) {
			logs := logged(t)
			g := newSmall(t, do)
			setFirst(t, g, "Next", textValue("main"))
			setFirst(t, g, "Whom", entityValue("global"))
			g.step(1)
			for _, name := range []string{"First", "Second"} {
				assert.Equal(t, entityValue(""), field(t, g, named(g, name), "Heard"), "%s was not there when it was sent", name)
			}
			assert.EqualValues(t, 3+1+3, births(t, g), "the global scene goes on, so it hears what was sent")
			assert.Empty(t, logs.String())
		})
	}
}

// player is an editor that plays the game.
type player struct {
	editorlink.Link
	paused bool
}

func (p *player) Update() error                       { return nil }
func (p *player) Connected() bool                     { return true }
func (p *player) Playing() bool                       { return !p.paused }
func (p *player) WantsPreviews() []editorlink.Preview { return nil }
func (p *player) Pause() error {
	p.paused = true
	return nil
}

func TestQuit(t *testing.T) {
	g := newSmall(t, "quit")
	assert.Equal(t, window.ErrOver, g.Update())
}

func TestQuitWithAnEditorPauses(t *testing.T) {
	g, editor := newSmall(t, "quit"), &player{}
	g.editor = editor
	require.NoError(t, g.Update())
	assert.True(t, editor.paused, "the editor still needs it")
	editor.paused = false
	require.NoError(t, g.Update())
	assert.False(t, editor.paused, "it can go on")
}

func TestAPreviewCannotQuit(t *testing.T) {
	g := newSmall(t, "quit")
	g.alone = true
	g.step(1)
	assert.False(t, g.over)
}

// Two scenes that lead to each other at once take turns.
func TestBeginLeavesTheNextSceneForLater(t *testing.T) {
	g := newSmall(t, "")
	g.wishes.scene = api.RefTo[api.SceneRef]("other")
	g.wishes.destroy = []api.EntityID{"first1"}
	g.begin()
	assert.Nil(t, g.Entity("first1"))
	assert.Nil(t, named(g, "Other"))
	g.step(1)
	assert.NotNil(t, named(g, "Other"))
}

func TestScenesInFolders(t *testing.T) {
	t.Chdir("testdata/world")
	files := fstest.MapFS{}
	for _, name := range []string{"scenes/west/start.toml", "scenes/west/end.toml", "scenes/all/global.toml"} {
		files[name] = &fstest.MapFile{Data: []byte("format = 1\n")}
	}
	settings := api.GameSettings{Width: 200, Height: 100, Global: api.RefTo[api.SceneRef]("all/global")}
	g, err := newGame(settings, scripts.Host())
	require.NoError(t, err)
	t.Cleanup(g.scripts.Close)
	g.source, g.adjust = files, func(s *api.GameSettings) { *s = settings }
	require.NoError(t, g.open(api.RefTo[api.SceneRef]("west/start")))
	assert.Equal(t, []paths.InGame{"scenes/west/start.toml", "scenes/all/global.toml"}, []paths.InGame{g.current.file, g.global.file})
	require.NoError(t, g.switchScene(api.RefTo[api.SceneRef]("west/end")))
	assert.Equal(t, api.RefTo[api.SceneRef]("west/end"), (&Stage{g: g}).Scene())

	require.NoError(t, g.Load(scene.GameState{Current: scene.State{File: "scenes/all/global.toml", Document: scene.Document{Format: scene.Format}}}))
	assert.EqualValues(t, "scenes/all/global.toml", g.global.file, "it is edited, so it runs alone")
	assert.Empty(t, g.current.file)
}

func TestAGameWithoutAStartScene(t *testing.T) {
	g := newSmall(t, "")
	assert.Equal(t, errNoStart, g.open(api.SceneRef{}))
}

// The editor has the settings, and sends them again when they change.
func TestSettingsChange(t *testing.T) {
	g := newSmall(t, "")
	before := g.settings
	t.Cleanup(func() { g.settings = before })
	require.NoError(t, g.fonts.load(api.PixelFont))
	set := func(fields ...api.Field) {
		t.Helper()
		require.NoError(t, g.SetData([]api.DataTable{{Name: api.SettingsTable, Entries: []api.DataEntry{{Key: api.SettingsKey, Fields: fields}}}}))
	}
	set(api.Field{Name: "Width", Value: api.Value{Kind: api.KindInt, Int: 300}}, api.Field{Name: "PlayerFolder", Value: textValue("small-game")},
		api.Field{Name: "SmallScreen", Value: api.Value{Kind: api.KindBool, Bool: true}})
	assert.Equal(t, image.Pt(300, 360), g.screen())
	assert.EqualValues(t, "small-game", g.disk.dir.Base())
	assert.True(t, g.fonts.loaded[api.PixelFont].(pixelFont).whole)
	set()
	assert.Empty(t, g.disk.dir)
	require.NoError(t, g.SetData(nil))
	assert.Equal(t, 640, g.settings.Width, "they stay when the data does not have them")
}

func TestSwitchToAMissingScene(t *testing.T) {
	logs := logged(t)
	g := newSmall(t, "switch missing")
	g.step(1)
	assert.Contains(t, logs.String(), "scenes/missing.toml")
	assert.NotNil(t, named(g, "First"))
}

func TestStateContinues(t *testing.T) {
	g := newSmall(t, "spawn enemy")
	g.step(1)
	g.step(1)
	saved, err := g.Save()
	require.NoError(t, err)
	before := named(g, "Enemy")
	require.NoError(t, g.Load(saved))
	enemy := named(g, "Enemy")
	assert.NotSame(t, before, enemy)
	assert.Equal(t, 11.0, enemy.Transform.Position.X)
	assert.EqualValues(t, 4, births(t, g))
	_, others := g.Running()
	assert.Equal(t, []string{"Counter", "Enemy", "Hat"}, namesOfOthers(others))
	g.step(1)
	assert.Equal(t, 12.0, enemy.Transform.Position.X)
	assert.EqualValues(t, 4, births(t, g), "nothing starts again")
	assert.Len(t, g.entities(), 6)
}

func TestStateContinuesInAnotherScene(t *testing.T) {
	g := newSmall(t, "switch other")
	g.step(1)
	saved, err := g.Save()
	require.NoError(t, err)
	require.NoError(t, g.Load(saved))
	file, _ := g.Running()
	assert.EqualValues(t, "scenes/other.toml", file)
}

func TestEditsAfterScriptsChangedTheScene(t *testing.T) {
	g := newSmall(t, "destroy second")
	inEditor, _, err := scene.EngineTypes().Load(os.DirFS("."), "scenes/main.toml")
	require.NoError(t, err)
	g.step(1)
	edit := func(e scene.Edit) {
		t.Helper()
		_, err := inEditor.Apply(e)
		require.NoError(t, err)
		require.NoError(t, g.Apply(e))
	}
	add, id := inEditor.NewEntity("New", "")
	edit(add)
	assert.NotNil(t, g.Entity(id))
	under, lost := inEditor.NewEntity("Under Second", "second")
	edit(under)
	assert.Nil(t, g.Entity(lost))
	move, err := inEditor.Move(id, scene.Destination{Parent: "first1"})
	require.NoError(t, err)
	edit(move)
	assert.Same(t, g.Entity("first1"), g.Entity(id).Parent())
	edit(scene.Rename{Entity: "second", Name: "Gone"})
	edit(scene.RemoveEntity{Entity: "second"})
	edit(scene.RemoveEntity{Entity: "first1"})
	assert.Nil(t, g.Entity(id))
}

func TestEditingTheGlobalScene(t *testing.T) {
	g := newSmall(t, "")
	require.NoError(t, g.Load(fromFile(t, "scenes/global.toml")))
	assert.Equal(t, []string{"Counter"}, namesOf(g.entities()), "it runs once, and alone")
	file, others := g.Running()
	assert.Empty(t, file)
	assert.Empty(t, others)
	require.NoError(t, g.Apply(scene.Rename{Entity: "global", Name: "Renamed"}))
	assert.NotNil(t, named(g, "Renamed"))
}

func TestLoadReadsTemplatesAgain(t *testing.T) {
	g := newSmall(t, "spawn enemy")
	g.step(1)
	require.NotEmpty(t, g.templates)
	require.NoError(t, g.Load(fromFile(t, "scenes/main.toml")))
	assert.Empty(t, g.templates)
}

func TestTemplateHasOneRoot(t *testing.T) {
	const path = "two.toml"
	s := scene.New()
	s.Add("One")
	s.Add("Two")
	two, err := s.Encode()
	require.NoError(t, err)
	_, _, err = scene.EngineTypes().LoadTemplate(fstest.MapFS{path: {Data: two}}, path)
	assert.ErrorContains(t, err, `"One" and "Two" both have no parent`)
	_, _, err = scene.EngineTypes().LoadTemplate(fstest.MapFS{path: {Data: []byte("format = 1\n")}}, path)
	assert.ErrorContains(t, err, "no entities")
}

func TestEntitiesMadeTogetherHaveTheirOwnIDs(t *testing.T) {
	g := newSmall(t, "")
	seen := map[api.EntityID]bool{}
	for range 200_000 { // so many that about 20 would be the same by chance
		id := g.newID()
		require.False(t, seen[id], "two entities get the ID %s", id)
		seen[id] = true
	}
	g.spawnWished()
	assert.Empty(t, g.promised, "nothing waits any more")
}
