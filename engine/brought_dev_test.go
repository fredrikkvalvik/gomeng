//go:build dev

package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// The game of these scripts has data with the name of one that the scripts of this program
// have, which do not count.
const teller = `package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
)

func Host() *script.Host { return script.NewHost(breeze.New(breeze.Settings{})) }

func init() {
	script.Register(func() script.Script { return &Teller{} })
	script.RegisterData("days", func() Day { return Day{Name: "a day"} })
}

type Day struct {
	Name string
	Gust breeze.GustRef
}

type Teller struct {
	Day  script.Ref[Day]
	Says string
	Way  script.Vec2
}

func (t *Teller) ScriptName() string { return "Teller" }

func (t *Teller) Update(ctx script.Context, dt float64) {
	day, _ := t.Day.Get()
	t.Says, t.Way = day.Name, breeze.WayOf(day.Gust)
}
`

const tellerScene = `format = 1

[[entity]]
id = "teller"
name = "Teller"

[[entity.component]]
type = "Script"
name = "Teller"
fields = { Day = "monday" }

[[entity.component]]
type = "breeze.Fan"
gust = "puff"
`

// The preview of a compiled package works with the scripts of the game, and with data of its
// own.
func TestPreviewOfAPackage(t *testing.T) {
	skipIfShort(t)
	g, v := previewed(t, "testdata/world")
	entries, err := data.Decode("gusts", []byte(gusts+"on = \"vane\"\n"))
	require.NoError(t, err)
	require.NoError(t, g.SetData([]api.DataTable{{Name: "gusts", Entries: entries}}))
	require.NoError(t, g.Load(fromFile(t, "scenes/main.toml")))
	add(t, g, kite("kite1", ""))
	v.ask("gusts", "puff")
	v.wants.Surface = true
	waitForPreview(t, g)
	p := g.previews.of(0)
	vane := func() *scene.Entity {
		t.Helper()
		for _, e := range p.game.current.scene.Entities() {
			if e.Name == "Vane" {
				return e
			}
		}
		require.Fail(t, "it shows no vane", "%v", v.problems)
		return nil
	}
	change := func(how func(*editorlink.Preview)) {
		next := *v.wants
		how(&next)
		v.wants = &next
		for range 10 {
			g.previews.update(g)
		}
	}
	change(func(*editorlink.Preview) {})
	require.Empty(t, v.problems)
	shown := vane()
	assert.Equal(t, api.Vec2{X: 3}, shown.Transform.Position)
	assert.EqualValues(t, 1, field(t, p.game, shown, "Blows").Int, "a script of the game has heard it")
	assert.Greater(t, p.entity().Transform.Position.X, 0., "its animation has run, and the system of the preview")
	assert.Zero(t, blownIn(g), "nothing of it is in the game")

	// It follows what the user does without starting over.
	change(func(w *editorlink.Preview) { w.Handles = []api.PreviewHandle{{Name: "Start", Place: api.Vec3{X: 8}}} })
	assert.Same(t, shown, vane())
	assert.Equal(t, api.Vec2{X: 8}, shown.Transform.Position)
	stronger := api.Value{Kind: api.KindList, List: []api.Value{{Kind: api.KindStruct, Fields: []api.Field{{Name: "Kind", Value: textValue("stronger")}}}}}
	change(func(w *editorlink.Preview) {
		w.Try = data.SetField{Table: "gusts", Key: "puff", Field: "Changes", Value: stronger}
	})
	require.NoError(t, p.scripts.SetField(p.game.current.scripts[shown.Components[0]], "Gust", textValue("puff")))
	change(func(*editorlink.Preview) {})
	assert.Equal(t, way(2, 0), field(t, p.game, shown, "Way"), "it has what the user tries")
	add(t, g, scene.EntityData{ID: "caster", Name: "Caster", Transform: scene.NewTransform(), Components: []scene.ComponentData{{Type: "Script", Fields: []api.Field{
		{Name: "Name", Value: textValue("Forecaster")},
		{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Gust", Value: textValue("puff")}}}},
	}}}})
	g.step(0.5)
	assert.Equal(t, way(1, 0), field(t, g, g.Entity("caster"), "Way"), "and the game does not")
	assert.Empty(t, v.problems)

	change(func(w *editorlink.Preview) {
		w.Try = data.SetField{Table: "gusts", Key: "puff", Field: "Wrong", Value: api.Value{Kind: api.KindBool, Bool: true}}
	})
	require.NotEmpty(t, v.problems)
	assert.Contains(t, v.problems[0], "the preview of a package that calls script.Compile cannot use Announce")
}

func TestDataOfAPackageOverAReload(t *testing.T) {
	skipIfShort(t)
	w := newWindy(t)
	w.write("scenes/main.toml", tellerScene)
	w.write("scripts/scripts.go", teller)
	w.write("data/gusts.toml", gusts)
	w.write("data/days.toml", days)
	require.NoError(t, w.start(), w.logs.String())
	is := func(name api.FieldName) api.Value { return field(t, w.game, w.Entity("teller"), name) }
	until := func(done func() bool) {
		t.Helper()
		require.Eventually(t, func() bool { w.scripts.Reload(w.spawnWished); w.step(1. / 60); return done() }, 20*time.Second, 5*time.Millisecond, w.logs.String())
	}
	w.step(1)
	assert.Equal(t, textValue("a day"), is("Says"))
	assert.Equal(t, way(1, 0), is("Way"))
	assert.Equal(t, 1., placeOf(w.game, "teller"))

	w.write("scripts/scripts.go", strings.Replace(teller, `"a day"`, `"another day"`, 1))
	until(func() bool { return is("Says").String == "another day" })
	assert.Equal(t, way(1, 0), is("Way"))

	w.write("data/gusts.toml", strings.Replace(gusts, "way = [1.0, 0.0]", "way = [0.0, 7.0]", 1))
	until(func() bool { return is("Way").List[1].Float == 7 })
	before := w.Entity("teller").Transform.Position
	w.step(1)
	assert.Equal(t, before.Add(api.Vec2{Y: 7}), w.Entity("teller").Transform.Position, "the system has the new data too")
	assert.Empty(t, w.ScriptProblem())

	// A script cannot make a reference to it.
	w.write("scripts/scripts.go", strings.Replace(teller, "t.Says, t.Way", "all := script.AllData[breeze.Gust]()\n\tday.Gust = breeze.GustRef{Ref: all[0]}\n\tt.Says, t.Way", 1))
	until(func() bool { return w.ScriptProblem() != "" })
	assert.Contains(t, w.ScriptProblem(), "script.Ref[breeze.Gust] is only for the package of Gust: use the reference that it has")
	assert.NotContains(t, w.logs.String(), "level=WARN")
}
