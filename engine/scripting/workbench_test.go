package scripting_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

func TestWorkbenchRunsAllItsPanels(t *testing.T) {
	h := newHost(t)
	types, err := h.Types()
	require.NoError(t, err)
	bench := dataType(t, types, "charts").Workbench
	require.NotNil(t, bench)
	assert.Equal(t, "Chart", bench.Name)
	assert.Equal(t, []string{"Size", "Broken", "Both"}, bench.Panels)

	broken := api.ToolControl{Kind: api.ToolProblem, Label: "oops", Panel: "Broken"}
	shown := func(size string) []api.ToolControl {
		return []api.ToolControl{
			{ID: "Size/Size", Kind: api.ToolField, Label: "Size", Path: api.PathTo("Size"), Panel: "Size"},
			{ID: "Size/Double", Kind: api.ToolButton, Label: "Double", Panel: "Size"},
			{ID: "Size/Break", Kind: api.ToolButton, Label: "Break", Panel: "Size"},
			{ID: "Broken/", Kind: api.ToolText, Label: "sales", Panel: "Broken"},
			broken,
			{ID: "Both/", Kind: api.ToolText, Label: size, Panel: "Both"},
			{ID: "Both/Double", Kind: api.ToolButton, Label: "Double", Panel: "Both"},
		}
	}
	call := api.ToolCall{Tool: bench.ID, Key: "sales"}
	look, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, shown("Size 2"), look.Controls)

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Size/Double"}
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Size", Value: valueOf(t, 4)}}, done.Changed, "another panel is broken, and one has a button with the same name")
	assert.Equal(t, shown("Size 4"), done.Controls, "all of them see it")

	call.Act = api.ToolAct{Kind: api.ToolDrag, ID: "Both/Seed", Places: []api.Vec3{{X: 7}}}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Seed", Value: valueOf(t, 7)}}, done.Changed)

	call.Selected = []api.MarkName{"Seed"}
	call.Act = api.ToolAct{Kind: api.ToolDrag, ID: "Both/Another", Places: []api.Vec3{{}}, By: api.Vec3{X: 10}}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Seed", Value: valueOf(t, 10)}}, done.Changed, "it begins with 4, and goes as far as its line goes with the other")
	call.Selected = nil

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Size/Break"}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Empty(t, done.Changed)
	assert.Equal(t, append(shown("Size 2"), api.ToolControl{Kind: api.ToolProblem, Label: "it broke", Panel: "Size"}), done.Controls)
}

// canvasOf returns the workbench with modes, and a call of it for an entry with two spots.
func canvasOf(t *testing.T, h scripting.Host) (*api.WorkbenchType, api.ToolCall) {
	t.Helper()
	types, err := h.Types()
	require.NoError(t, err)
	bench := dataType(t, types, "canvases").Workbench
	require.NotNil(t, bench)
	return bench, api.ToolCall{Tool: bench.ID, Key: "one", Fields: []api.Field{{Name: "Spots", Value: valueOf(t, []api.Vec2{{X: 1}, {X: 2}})}}}
}

func TestOnlyTheModeInUseRuns(t *testing.T) {
	h := newHost(t)
	bench, call := canvasOf(t, h)
	assert.Equal(t, []string{"Move", "Draw"}, bench.Modes)
	ids := func(a api.ToolAnswer) (all []string) {
		for _, m := range a.Marks {
			all = append(all, string(m.ID))
		}
		for _, c := range a.Controls {
			all = append(all, c.Panel+":"+string(c.ID))
		}
		return all
	}
	for _, mode := range []string{"", "Move", "Gone"} {
		call.Mode = mode
		look, err := h.RunTool(call)
		require.NoError(t, err)
		assert.Equal(t, []string{"mode:Move/0", "mode:Move/1", "Count:Count/", "Count:Count/Select the last", "Count:Count/Size"}, ids(look), mode)
	}
	call.Mode = "Draw"
	look, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []string{"mode:Draw/0", "mode:Draw/1", ":mode:Draw/Size", ":mode:Draw/Clear", ":mode:Draw/Break", "Count:Count/", "Count:Count/Select the last", "Count:Count/Size"}, ids(look))

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "mode:Draw/Break"}
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Empty(t, done.Changed)
	assert.Equal(t, api.ToolControl{Kind: api.ToolProblem, Label: "it broke"}, done.Controls[len(done.Controls)-1])

	call.Act.ID, call.Selected = "mode:Draw/Clear", []api.MarkName{"1"}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	require.Len(t, done.Changed, 1)
	assert.Equal(t, api.FieldName("Spots"), done.Changed[0].Name)
	assert.Equal(t, "0 spots, selected [1]", done.Controls[3].Label, "the panels run after the mode")
}

func TestAStroke(t *testing.T) {
	h := newHost(t)
	_, call := canvasOf(t, h)
	look, err := h.RunTool(call)
	require.NoError(t, err)
	assert.False(t, look.Stroke, "this mode has no use for one")
	call.Mode = "Draw"
	call.Act = api.ToolAct{Kind: api.ToolStroke, Places: []api.Vec3{{X: 1}, {X: 5}}, From: "0", GoesOn: true}
	going, err := h.RunTool(call)
	require.NoError(t, err)
	assert.True(t, going.Stroke)
	labels := func(marks []api.ToolMark) (all []string) {
		for _, m := range marks {
			all = append(all, m.Label)
		}
		return all
	}
	three := []api.Field{{Name: "Spots", Value: valueOf(t, []api.Vec2{{X: 1}, {X: 2}, {X: 5}})}}
	assert.Equal(t, three, going.Changed)
	assert.Equal(t, []string{"0", "1", "Way"}, labels(going.Marks), "that is what the tool shows meanwhile")

	call.Act.GoesOn = false
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, three, done.Changed)
	assert.Equal(t, []string{"0", "1", "2"}, labels(done.Marks))
}

func TestAllThatIsSelectedMoves(t *testing.T) {
	h := newHost(t)
	_, call := canvasOf(t, h)
	spots := func(at ...api.Vec2) []api.Field { return []api.Field{{Name: "Spots", Value: valueOf(t, at)}} }
	call.Fields = spots(api.Vec2{X: 1}, api.Vec2{X: 2}, api.Vec2{X: 3})
	call.Selected = []api.MarkName{"1", "gone", "0"}
	call.Act = api.ToolAct{Kind: api.ToolDrag, ID: "mode:Move/0", Places: []api.Vec3{{X: 1.1, Y: 5}}, By: api.Vec3{X: 0.1, Y: 5}}
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, spots(api.Vec2{X: 1.1, Y: 5}, api.Vec2{X: 2.1, Y: 5}, api.Vec2{X: 3}), done.Changed)
	assert.False(t, done.Selects)

	call.Act = api.ToolAct{Kind: api.ToolDelete}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, spots(api.Vec2{X: 3}), done.Changed)

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Count/Select the last"}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.MarkName{"2"}, done.Selected)
	assert.True(t, done.Selects)
}

func TestACommand(t *testing.T) {
	h := newHost(t)
	bench, call := canvasOf(t, h)
	assert.Equal(t, []api.CommandType{{Name: "Double", Shortcut: api.Shortcut{Key: "D", Shift: true}}}, bench.Commands)
	spots := func(at ...api.Vec2) []api.Field { return []api.Field{{Name: "Spots", Value: valueOf(t, at)}} }
	call.Act = api.ToolAct{Kind: api.ToolCommand, ID: "Double"}
	call.Fields = spots(api.Vec2{X: 1}, api.Vec2{X: 2})
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, spots(api.Vec2{X: 1}, api.Vec2{X: 2}, api.Vec2{X: 1}, api.Vec2{X: 2}), done.Changed)
	assert.Equal(t, []api.MarkName{"3"}, done.Selected)
	assert.Len(t, done.Marks, 4, "and the mode shows it")

	call.Fields = spots()
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Empty(t, done.Changed)
	assert.True(t, slices.ContainsFunc(done.Controls, func(c api.ToolControl) bool {
		return c.Kind == api.ToolProblem && c.Label == "nothing to double"
	}), "it says why")
}
