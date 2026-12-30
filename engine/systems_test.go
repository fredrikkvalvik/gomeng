package engine

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
)

// kite is an entity that the wind carries by 20 in a second, as its strength is 2. If it
// pulls something, that is carried instead.
func kite(id, pulls string) scene.EntityData {
	return scene.EntityData{ID: id, Name: id, Transform: scene.NewTransform(), Components: []scene.ComponentData{{
		Type: "Script", Fields: []api.Field{
			{Name: "Name", Value: textValue("Kite")},
			{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{
				{Name: "Way", Value: api.Value{Kind: api.KindList, List: []api.Value{number(10), number(0)}}},
				{Name: "Pulls", Value: textValue(pulls)},
			}}},
		},
	}}}
}

func placeOf(g *game, id string) float64 { return g.Entity(id).Transform.Position.X }

func TestSystem(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, kite("kite1", ""))
	add(t, g, kite("kite2", "First"))
	g.step(0.5)
	assert.Equal(t, 10., placeOf(g, "kite1"))
	assert.Equal(t, 0., placeOf(g, "kite2"))
	assert.Equal(t, 11., placeOf(g, "first1"), "its script moves it by 1 as well")
	kite1 := g.Entity("kite1")
	assert.Zero(t, field(t, g, kite1, "Moves").Int)
	assert.Zero(t, field(t, g, kite1, "Blown").Float, "the scripts come first")

	g.step(0.5)
	assert.EqualValues(t, 1, field(t, g, kite1, "Moves").Int, "messages come with the next update")
	assert.Equal(t, 10., field(t, g, kite1, "Far").Float)
	assert.Equal(t, 0.5, field(t, g, kite1, "Blown").Float)

	g.speed = 0
	g.step(0.5)
	assert.Equal(t, 20., placeOf(g, "kite1"), "in a pause")
	g.speed = 3
	g.step(0.5)
	assert.Equal(t, 50., placeOf(g, "kite1"))
	assert.EqualValues(t, 4, field(t, g, kite1, "Moves").Int, "it updates as often as the scripts")
	assert.Empty(t, g.ScriptProblem())
}

func TestSystemInSavedGames(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, kite("kite1", ""))
	g.step(0.5)
	saved, err := g.Save()
	require.NoError(t, err)
	g.step(0.5)
	require.NoError(t, g.Load(saved))
	assert.Equal(t, 0.5, blownIn(g))
	g.step(0.5)
	assert.Equal(t, 20., placeOf(g, "kite1"), "it goes on without its Start")

	saved.Systems = nil // as if it was saved before the game had the system
	require.NoError(t, g.Load(saved))
	assert.Zero(t, blownIn(g))

	logs := logged(t)
	for name := range g.saveSystems() {
		saved.Systems = map[string][]byte{name: []byte("broken")}
	}
	require.NoError(t, g.Load(saved))
	assert.Contains(t, logs.String(), "state of a system not used")
	g.step(0.5)
	assert.Equal(t, 0.5, blownIn(g), "it begins again")
}

func blownIn(g *game) float64 { return breeze.Blown(scriptEntity{game: g}) }

// Two games in one program must not share anything.
func TestSystemsOfTwoGames(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, kite("kite1", ""))
	g.step(0.5)
	stage, err := NewStage(Config{Width: 200, Height: 100, Scripts: scripts.Host(), Scene: "main"})
	require.NoError(t, err)
	t.Cleanup(stage.scripts.Close)
	require.NoError(t, stage.Restart("", t.TempDir()))
	stage.Step(0.25, Input{})
	other := stage.g
	assert.Equal(t, 0.25, blownIn(other))
	assert.Equal(t, 0.5, blownIn(g))

	require.NoError(t, stage.Restart("", t.TempDir()))
	assert.Zero(t, blownIn(stage.g), "it starts from its beginning")

	copied, err := stage.scripts.Copy(nil)
	require.NoError(t, err)
	defer copied.Close()
	assert.Len(t, copied.Systems(), 1, "for previews")
}

// sailing is a kite with a sail.
func sailing(id string, load float64, sail ...api.Field) scene.EntityData {
	data := kite(id, "First")
	fields := data.Components[0].Fields[1].Value
	fields.Fields = append(fields.Fields, api.Field{Name: "Load", Value: number(load)})
	data.Components[0].Fields[1].Value = fields
	data.Components = append(data.Components, scene.ComponentData{Type: "breeze.Sail", Fields: sail})
	return data
}

func sailOf(g *game, id string) *breeze.Sail {
	return g.Entity(id).Components[1].Data.(*breeze.Sail)
}

func TestComponentOfAPackage(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, sailing("light", 0))
	add(t, g, sailing("heavy", 1, api.Field{Name: "Weight", Value: number(3)}))
	g.step(0.5)
	assert.Equal(t, 10., placeOf(g, "light"), "with what a new one has")
	assert.Equal(t, 2.5, placeOf(g, "heavy"), "its script has made it 4")
	g.step(0.5)
	assert.Equal(t, 10., field(t, g, g.Entity("light"), "Far").Float, "the script sees what the system has changed")

	require.NoError(t, g.Apply(scene.SetField{Entity: "light", Component: 1, Field: "Weight", Value: number(2)}))
	assert.ErrorContains(t, g.Apply(scene.SetField{Entity: "light", Component: 1, Field: "Weight", Value: number(0)}), "the Weight of a breeze.Sail must be a number more than 0, and 100 at most, not 0")
	assert.ErrorContains(t, g.Apply(scene.SetField{Entity: "light", Component: 1, Field: "Sound", Value: textValue("none.wav")}), "load sound")
	assert.Equal(t, breeze.Sail{Way: script.Vec2{X: 10}, Weight: 2, Far: 20}, *sailOf(g, "light"))

	logs := logged(t)
	sailOf(g, "heavy").Weight = 99.5
	g.step(0.5)
	assert.Equal(t, 99.5, sailOf(g, "heavy").Weight)
	assert.Contains(t, logs.String(), "breeze.sail not changed: the Weight of a breeze.Sail must be")

	saved, err := g.Save()
	require.NoError(t, err)
	far := sailOf(g, "light").Far
	g.step(0.5)
	require.NoError(t, g.Load(saved))
	assert.Equal(t, far, sailOf(g, "light").Far)
}

// A system goes through the scene and the global scene, and only changes components of the
// engine with Set.
func TestEach(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, sailing("one", 0))
	add(t, g, sailing("two", 0))
	add(t, g, part(t, "camera", "", &scene.Camera{Zoom: 2}))
	all := systemGame{g}
	var ids []string
	for e := range script.Each[breeze.Sail](all) {
		ids = append(ids, e.ID())
	}
	assert.Equal(t, []string{"one", "two"}, ids)
	for range script.Each[breeze.Sail](all) {
		ids = ids[:1]
		break
	}
	assert.Len(t, ids, 1)

	for e, camera := range script.Each[script.Camera](all) {
		if e.ID() == "camera" {
			camera.Zoom = 5
		}
	}
	camera := scene.ComponentsOf[scene.Camera](g.Entity("camera"))[0]
	assert.Equal(t, 2., camera.Zoom)
	for e := range script.Each[script.Camera](all) {
		script.Set(e, script.Camera{Zoom: 3})
	}
	assert.Equal(t, 3., camera.Zoom)
}

func TestRegisterComponent(t *testing.T) {
	assert.PanicsWithValue(t, "script: two components are named breeze.Sail: in github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze and in github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze", func() {
		script.RegisterComponent(func() breeze.Sail { return breeze.Sail{} })
	})
	assert.PanicsWithValue(t, "script: component engine.broken: updates: all fields of a component are in files, so it needs a capital", func() {
		script.RegisterComponent(func() broken { return broken{} })
	})
}

func TestSystemThatIsNotLoaded(t *testing.T) {
	g := newSmall(t, "")
	logs := logged(t)
	g.systems = nil
	add(t, g, kite("kite1", ""))
	g.step(0.5)
	assert.Contains(t, g.ScriptProblem(), "the game does not load the system breeze.Weather: give it to script.NewHost in Host")
	assert.Contains(t, logs.String(), "script failed during start")
	g.step(0.5)
	assert.Equal(t, 2., placeOf(g, "first1"), "the other scripts go on")
}

// broken is a system that always fails.
type broken struct{ updates *int }

func (b broken) AfterScripts(script.Game, float64) {
	*b.updates++
	panic("too much wind")
}

func TestSystemThatFails(t *testing.T) {
	g := newSmall(t, "")
	logs := logged(t)
	updates := 0
	all, err := newSystems(append([]api.Loader{script.NewLoader(func() broken { return broken{&updates} })}, g.scripts.Systems()...))
	require.NoError(t, err)
	g.systems = all
	add(t, g, kite("kite1", ""))
	g.step(0.5)
	g.step(0.5)
	assert.Equal(t, 1, updates, "it stands still")
	assert.Equal(t, 20., placeOf(g, "kite1"), "the others go on")
	assert.Contains(t, g.ScriptProblem(), "engine.broken: panic: too much wind")
	assert.Contains(t, logs.String(), "system stopped")

	wind := breeze.New(breeze.Settings{})
	_, err = newSystems([]api.Loader{wind, wind})
	assert.ErrorContains(t, err, "the game loads the system github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze.Weather twice")
	_, err = newSystems([]api.Loader{{}})
	assert.ErrorContains(t, err, "script.NewLoader")
	_, err = newSystems([]api.Loader{api.NewLoader(reflect.TypeFor[broken](), func() api.System { panic("no wind") })})
	assert.ErrorContains(t, err, "engine.broken: panic: no wind")
}
