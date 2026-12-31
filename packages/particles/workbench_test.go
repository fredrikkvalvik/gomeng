package particles_test

import (
	"reflect"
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
	selected []string
	look     api.ToolAnswer
}

func benchFor(t *testing.T, names ...string) *bench {
	b := &bench{t: t}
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
	b.look, err = script.NewHost().RunTool(api.ToolCall{Tool: typ.PkgPath() + ".Effect/workbench/Effect", Fields: fields, Selected: b.selected, Act: act})
	require.NoError(b.t, err)
	require.NoError(b.t, value.Fill(&b.effect, b.look.Changed))
	if b.look.Selects {
		b.selected = b.look.Selected
	}
	for _, c := range b.look.Controls {
		assert.NotEqual(b.t, api.ToolProblem, c.Kind, c.Label)
	}
}

func (b *bench) click(id string) { b.t.Helper(); b.act(api.ToolAct{Kind: api.ToolClick, ID: id}) }
func (b *bench) command(name string) {
	b.t.Helper()
	b.act(api.ToolAct{Kind: api.ToolCommand, ID: name})
}

func (b *bench) pick(row string) {
	b.t.Helper()
	b.selected = []string{row}
	b.act(api.ToolAct{})
}

// shows checks the rows, with a star at the selected one, and that the fields are those of that.
func (b *bench) shows(want ...string) {
	b.t.Helper()
	var rows []string
	of, chosen := "", ""
	for _, c := range b.look.Controls {
		switch {
		case c.Kind == api.ToolRow && c.Value.Bool:
			rows, chosen = append(rows, c.Label+"*"), c.Name
		case c.Kind == api.ToolRow:
			rows = append(rows, c.Label)
		case c.Kind == api.ToolField && c.Path[0] == "Parts":
			of = c.Path[1]
		}
	}
	assert.Equal(b.t, want, rows)
	assert.Equal(b.t, chosen, of)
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
		assert.NotZero(t, p.Burst)
		assert.NotZero(t, p.Life)
		assert.Equal(t, reach, p.Speed)
		assert.NotZero(t, p.Size.X)
	}
}

// Every field of a Part can be changed in the workbench.
func TestTheWorkbenchHasAllFields(t *testing.T) {
	var shown []string
	for _, c := range benchFor(t, "smoke").look.Controls {
		if c.Kind == api.ToolField && len(c.Path) == 3 {
			shown = append(shown, c.Path[2])
		}
	}
	var all []string
	for _, f := range reflect.VisibleFields(reflect.TypeFor[particles.Part]()) {
		all = append(all, f.Name)
	}
	assert.ElementsMatch(t, all, shown)
}
