package particles_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// bench is the workbench of an effect, and what a user has done in it so far.
type bench struct {
	t        *testing.T
	effect   particles.Effect
	section  string // the one whose gizmos are used
	in3D     bool   // the preview
	selected []api.MarkName
	look     api.ToolAnswer
}

// idOf returns the ID of a handle or a line of the section.
func (b *bench) idOf(name string) api.ControlID {
	return api.NewControlID("Part/" + b.section + "/" + name)
}

func benchFor(t *testing.T, names ...string) *bench {
	b := &bench{t: t, section: "Start"}
	for _, name := range names {
		b.effect.Parts = append(b.effect.Parts, particles.Part{Name: name})
	}
	b.act(api.ToolAct{})
	return b
}

func (b *bench) act(act api.ToolAct) {
	b.t.Helper()
	fields, err := value.DataFields(&b.effect)
	require.NoError(b.t, err)
	typ := reflect.TypeFor[particles.Effect]()
	b.look, err = script.NewHost().RunTool(api.ToolCall{Tool: api.NewToolID(typ.PkgPath() + ".Effect/workbench/Effect"), Fields: fields, In3D: b.in3D, Selected: b.selected, Act: act})
	require.NoError(b.t, err)
	require.NoError(b.t, value.Fill(&b.effect, b.look.Changed))
	if b.look.Selects {
		b.selected = b.look.Selected
	}
	for _, c := range b.look.Controls {
		assert.NotEqual(b.t, api.ToolProblem, c.Kind, c.Label)
	}
}

func (b *bench) click(id api.ControlID) {
	b.t.Helper()
	b.act(api.ToolAct{Kind: api.ToolClick, ID: id})
}

func (b *bench) command(name string) {
	b.t.Helper()
	b.act(api.ToolAct{Kind: api.ToolCommand, ID: api.NewControlID(name)})
}

func (b *bench) pick(row api.MarkName) {
	b.t.Helper()
	b.selected = []api.MarkName{row}
	b.act(api.ToolAct{})
}

// shows checks the rows, with a star at the selected one, and that the fields are those of that.
func (b *bench) shows(want ...string) {
	b.t.Helper()
	var rows []string
	of, chosen := api.NoMark, api.NoMark
	for _, c := range b.look.Controls {
		switch {
		case c.Kind == api.ToolRow && c.Value.Bool:
			rows, chosen = append(rows, c.Label+"*"), c.Name
		case c.Kind == api.ToolRow:
			rows = append(rows, c.Label)
		case c.Kind == api.ToolField && c.Path.First() == "Parts":
			of = api.NewMarkName(strconv.Itoa(c.Path[1].Item - 1))
		}
	}
	assert.Equal(b.t, want, rows)
	assert.Equal(b.t, chosen, of)
}

// What the game leaves out, because it is outside of the limits, is still the user's.
func TestAddKeepsNumbersOutsideOfTheLimits(t *testing.T) {
	b := benchFor(t, "smoke")
	b.effect.Parts[0].Spread, b.effect.Parts[0].Slowdown = 270, 20
	b.click("Parts/Add")
	require.Len(t, b.look.Changed, 1)
	var parts []particles.Part
	require.NoError(t, value.Into(b.look.Changed[0].Value, &parts))
	require.Len(t, parts, 2)
	assert.Equal(t, 270.0, parts[0].Spread)
	assert.Equal(t, 20.0, parts[0].Slowdown)
}

func TestTheWorkbench(t *testing.T) {
	b := benchFor(t, "smoke", "", "fire")
	b.shows("smoke*", "Part 2", "fire")
	b.pick("1")
	b.shows("smoke", "Part 2*", "fire")
	b.command("Move Down")
	b.shows("smoke", "fire", "Part 3*")
	b.command("Move Down")
	b.shows("smoke", "fire", "Part 3*")
	b.command("Delete")
	b.shows("smoke", "fire*")
	b.command("Move Up")
	b.shows("fire*", "smoke")
	b.command("Duplicate")
	b.shows("fire", "fire*", "smoke")
	for range 4 {
		b.command("Delete")
	}
	b.shows()
	b.click("Parts/Add")
	b.shows("sparks*")
}

// What is new can be seen at once, also in 3D, where a unit is a metre.
func TestAddAPart(t *testing.T) {
	b := benchFor(t)
	b.click("Parts/Add")
	b.effect.In3D = true
	b.click("Parts/Add")
	require.Len(t, b.effect.Parts, 2)
	for i, reach := range []float64{100, 8} {
		p := b.effect.Parts[i]
		assert.NotZero(t, p.AtOnce)
		assert.NotZero(t, p.Lifetime)
		assert.Equal(t, reach, p.Speed)
		assert.NotZero(t, p.Size.X)
	}
}

// drag moves a handle of the section, which the editor selects first.
func (b *bench) drag(handle string, x, y float64) {
	b.t.Helper()
	b.selected = []api.MarkName{b.selected[0], api.NewMarkName(b.section + "/" + handle)}
	b.pull(handle, script.Vec3{X: x, Y: y})
}

// at returns where a handle is in 2D.
func (b *bench) at(handle string) script.Vec2 {
	b.t.Helper()
	at := b.place(handle)
	return script.Vec2{X: at.X, Y: at.Y}
}

// A cone and a box show where the particles begin and fly to, and shape that.
func TestShapeTheStart(t *testing.T) {
	b := benchFor(t, "smoke", "fire")
	b.pick("1")
	b.effect.Parts[1].Lifetime = 2
	b.drag("Tip", 0, -100)
	fire := func() particles.Part { return b.effect.Parts[1] }
	assert.Equal(t, 50., fire().Speed, "it is there after 2 seconds")
	assert.Equal(t, script.Vec3{Y: -1}, fire().Direction)
	b.shows("smoke", "fire*")
	b.drag("Tip", 0, -300)
	assert.Equal(t, 150., fire().Speed)
	assert.Equal(t, script.Vec3{Y: -1}, fire().Direction)

	b.drag("Side 2", 100, -100)
	assert.Equal(t, 45., fire().Spread)
	near(t, script.Vec2{X: 240}.Rotated(-45), b.at("Side 2"))
	near(t, script.Vec2{X: 240}.Rotated(-135), b.at("Side 1"))
	b.drag("Side 1", 0, 10)
	assert.Equal(t, 180., fire().Spread, "all around")
	for name, c := range map[string]struct{ angle, away, spread float64 }{
		"near the middle":    {140, 0.3, 180},
		"inside the circle":  {174, 0.6, 180},
		"on the circle":      {178, 1, 180},
		"on it, not closed":  {172, 1, 170},
		"outside, any angle": {172, 1.5, 172},
	} {
		to := script.Vec2{Y: -240 * c.away}.Rotated(c.angle)
		b.drag("Side 2", to.X, to.Y)
		assert.Equal(t, c.spread, fire().Spread, name)
	}

	b.drag("Corner 3", 30, 12.3456)
	assert.Equal(t, script.Vec3{X: 60, Y: 24.7}, fire().Area)
	near(t, script.Vec2{X: -30, Y: 12.35}, b.at("Corner 4"))

	b.drag("Tip", 0, 0)
	assert.Zero(t, fire().Speed)
	assert.Equal(t, script.Vec3{Y: -1}, fire().Direction, "it stays, for later")
	assert.Zero(t, b.effect.Parts[0].Speed, "the other part is as before")

	b.effect.In3D = true
	b.act(api.ToolAct{})
	assert.Empty(t, b.look.Marks)
}

// Every field of a Part can be changed in the workbench.
func TestTheWorkbenchHasAllFields(t *testing.T) {
	var shown []string
	for _, c := range benchFor(t, "smoke").look.Controls {
		if c.Kind == api.ToolField && len(c.Path) == 3 {
			shown = append(shown, c.Path[2].String())
		}
	}
	var all []string
	for _, f := range reflect.VisibleFields(reflect.TypeFor[particles.Part]()) {
		all = append(all, f.Name)
	}
	assert.ElementsMatch(t, all, shown)
}
