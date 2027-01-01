package engine

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
)

// kite is an entity that the wind carries by 20 in a second, as its strength is 2. If it
// pulls something, that is carried instead.
func kite(id, pulls api.EntityID) scene.EntityData {
	return scene.EntityData{ID: id, Name: string(id), Transform: scene.NewTransform(), Components: []scene.ComponentData{{
		Type: "Script", Fields: []api.Field{
			{Name: "Name", Value: textValue("Kite")},
			{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{
				{Name: "Way", Value: api.Value{Kind: api.KindList, List: []api.Value{number(10), number(0)}}},
				{Name: "Pulls", Value: entityValue(pulls)},
			}}},
		},
	}}}
}

func placeOf(g *game, id api.EntityID) float64 { return g.Entity(id).Transform.Position.X }

func TestSystem(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, kite("kite1", ""))
	add(t, g, kite("kite2", "first1"))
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

// What a system sends waits for the next update, and the scene can change before that.
func TestMessagesOfASystemGoWithTheScene(t *testing.T) {
	newGale := func(t *testing.T) *game {
		g := newSmall(t, "")
		require.NoError(t, g.Load(fromFile(t, "scenes/gale.toml")))
		require.NoError(t, g.add(g.global, []scene.EntityData{kite("stays", "")}))
		return g
	}
	moves := func(t *testing.T, g *game, id api.EntityID) int64 { return field(t, g, g.Entity(id), "Moves").Int }

	t.Run("it starts over", func(t *testing.T) {
		g := newGale(t)
		g.wishes.scene = api.RefTo[api.SceneRef]("gale")
		g.step(0.5)
		assert.Zero(t, moves(t, g, "kite1"), "the wind has moved the one before")
		assert.EqualValues(t, 1, moves(t, g, "stays"))
		g.step(0.5)
		g.step(0.5)
		assert.EqualValues(t, 1, moves(t, g, "kite1"))
	})
	t.Run("the editor stops it", func(t *testing.T) {
		g := newGale(t)
		g.step(0.5)
		require.NoError(t, g.Load(fromFile(t, "scenes/gale.toml")))
		g.begin()
		assert.Zero(t, moves(t, g, "kite1"))
	})
	t.Run("the other scene is not there", func(t *testing.T) {
		logs := logged(t)
		g := newGale(t)
		g.wishes.scene = api.RefTo[api.SceneRef]("missing")
		g.step(0.5)
		g.step(0.5)
		assert.Contains(t, logs.String(), "scene not switched")
		assert.EqualValues(t, 1, moves(t, g, "kite1"), "so this one goes on")
	})
	t.Run("a reload", func(t *testing.T) {
		g := newGale(t)
		g.step(0.5)
		saved, err := g.Save()
		require.NoError(t, err)
		require.NoError(t, g.Load(saved))
		g.begin()
		assert.EqualValues(t, 1, moves(t, g, "kite1"), "the scene goes on")
	})
}

func TestStateOfASystem(t *testing.T) {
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

func blownIn(g *game) float64 { return breeze.Blown(systemGame{g}) }

// Two games in one program must not share anything.
func TestSystemsOfTwoGames(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, kite("kite1", ""))
	g.step(0.5)
	stage, err := NewStage(scripts.Host())
	require.NoError(t, err)
	t.Cleanup(stage.scripts.Close)
	require.NoError(t, stage.Restart(api.SceneRef{}, paths.OnDisk(t.TempDir())))
	stage.Step(0.25, Input{})
	other := stage.g
	assert.Equal(t, 0.25, blownIn(other))
	assert.Equal(t, 0.5, blownIn(g))

	require.NoError(t, stage.Restart(api.SceneRef{}, paths.OnDisk(t.TempDir())))
	assert.Zero(t, blownIn(stage.g), "it starts from its beginning")

	copied, err := stage.scripts.Copy(nil)
	require.NoError(t, err)
	defer copied.Close()
	assert.Len(t, copied.Systems(), 1, "for previews")
}

// sailing is a kite with a sail.
func sailing(id api.EntityID, load float64, sail ...api.Field) scene.EntityData {
	data := kite(id, "first1")
	fields := data.Components[0].Fields[1].Value
	fields.Fields = append(fields.Fields, api.Field{Name: "Load", Value: number(load)})
	data.Components[0].Fields[1].Value = fields
	data.Components = append(data.Components, scene.ComponentData{Type: "breeze.Sail", Fields: sail})
	return data
}

func sailOf(g *game, id api.EntityID) *breeze.Sail {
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
func TestAllForSystems(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, sailing("one", 0))
	add(t, g, sailing("two", 0))
	add(t, g, part(t, "camera", "", &scene.Camera{Zoom: 2}))
	all := systemGame{g}
	var ids []api.EntityID
	for e := range script.All[breeze.Sail](all) {
		ids = append(ids, e.Ref().ID())
	}
	assert.Equal(t, []api.EntityID{"one", "two"}, ids)
	for range script.All[breeze.Sail](all) {
		ids = ids[:1]
		break
	}
	assert.Len(t, ids, 1)

	for e, camera := range script.All[script.Camera](all) {
		if e.Ref().ID() == "camera" {
			camera.Zoom = 5
		}
	}
	camera := scene.ComponentsOf[scene.Camera](g.Entity("camera"))[0]
	assert.Equal(t, 2., camera.Zoom)
	for e := range script.All[script.Camera](all) {
		script.Set(e, script.Camera{Zoom: 3})
	}
	assert.Equal(t, 3., camera.Zoom)
}

func TestRegisterComponent(t *testing.T) {
	icons := map[api.ComponentName]string{}
	for _, c := range api.ComponentTypes() {
		icons[c.Name] = c.Icon
	}
	assert.Equal(t, "wind", icons["breeze.Sail"])
	assert.Empty(t, icons["breeze.Fan"], "an icon is optional")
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

// witness is a system that only writes down what the engine tells it.
type witness struct {
	passed float64 // of the player's time
	heard  []string
}

func (w *witness) AfterUpdate(game script.Game, dt float64) { w.passed += dt }

func (w *witness) Hear(game script.Game, on script.EntityRef, message any) {
	w.heard = append(w.heard, strings.TrimSpace(fmt.Sprintf("%T %s", message, on)))
}

func (w *witness) hears() []string {
	heard := w.heard
	w.heard = nil
	return heard
}

func newWitness(t *testing.T, g *game) *witness {
	t.Helper()
	w := &witness{}
	all, err := newSystems([]api.Loader{script.NewLoader(func() *witness { return w })})
	require.NoError(t, err)
	g.systems = all
	return w
}

func TestSystemHasThePlayersTime(t *testing.T) {
	g := newSmall(t, "")
	w := newWitness(t, g)
	g.speed = 0
	g.step(0.5)
	assert.Equal(t, 0.5, w.passed, "also in a pause")
	g.speed = 3
	g.step(0.5)
	assert.Equal(t, 1., w.passed, "once for each update")
}

func TestSystemHears(t *testing.T) {
	h := newHand(t, part(t, "alone", "", button(20, 10)), withScript(part(t, "window", "", &scene.Window{}), "Typist"))
	h.g.Entity("window").Transform.Hidden = true
	w := newWitness(t, h.g)
	h.presses(0, 0)
	h.releases(0, 0)
	assert.Equal(t, []string{"api.PointerEntered alone", "api.Clicked alone", "api.Pressed alone"}, w.hears(), "also if no script handles it")

	press := typing{pressed: []api.Key{"A"}, held: map[api.Key]bool{}}
	h.g.typed(press)
	assert.Equal(t, []string{"api.KeyPressed"}, w.hears())
	h.g.Entity("window").Transform.Hidden = false
	h.g.refocus()
	h.g.typed(press)
	assert.Equal(t, []string{"api.KeyPressed window"}, w.hears())

	systemGame{h.g}.Send(entityRef("alone"), breeze.Moved{})
	h.g.step(0.1)
	assert.Empty(t, w.hears(), "what is between scripts stays there")
}

func TestRunning(t *testing.T) {
	g := newSmall(t, "")
	add(t, g, part(t, "clock", "", &scene.Realtime{}))
	add(t, g, part(t, "hand", "clock"))
	running := script.Loaded[script.Running](systemGame{g})
	first, counter := entityRef("first1"), entityRef(named(g, "Counter").ID())
	g.speed = 0
	assert.Zero(t, running.Speed(first))
	assert.Zero(t, running.Speed(script.EntityRef{}))
	assert.Equal(t, 1., running.Speed(entityRef("hand")))
	assert.True(t, running.IsGlobal(counter))
	assert.False(t, running.IsGlobal(first))

	run, global := running.Run(first), running.Run(counter)
	assert.NotEmpty(t, run)
	assert.NotEqual(t, run, global)
	assert.Empty(t, running.Run(entityRef("nobody")))
	saved, err := g.Save()
	require.NoError(t, err)
	require.NoError(t, g.Load(saved))
	assert.Equal(t, run, running.Run(first), "it goes on")
	require.NoError(t, g.switchScene(api.RefTo[api.SceneRef]("main")))
	assert.NotEmpty(t, running.Run(first))
	assert.NotEqual(t, run, running.Run(first), "it has started over")
	assert.Equal(t, running.Run(first), running.Run(api.EntityRef{}), "empty is the current scene")
	assert.Equal(t, global, running.Run(counter))
}

// These have a method that the engine would never call.
type (
	hasty struct{}
	lost  struct{}
)

func (hasty) AfterScripts(dt float64) {}

func (*lost) Hear(script.Game, script.EntityRef, any) {}

func TestSystemWithAWrongMethod(t *testing.T) {
	_, err := newSystems([]api.Loader{script.NewLoader(func() hasty { return hasty{} })})
	assert.EqualError(t, err, "system github.com/fredrikkvalvik/gomeng/engine.hasty: the method AfterScripts must be AfterScripts(script.Game, float64), of the type engine.hasty that is given to script.NewLoader")
	_, err = newSystems([]api.Loader{script.NewLoader(func() lost { return lost{} })})
	assert.ErrorContains(t, err, "the method Hear must be Hear(script.Game, script.EntityRef, interface {}), of the type engine.lost")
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
