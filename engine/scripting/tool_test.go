package scripting_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// toolOf returns the ID of a tool.
func toolOf(t *testing.T, all []api.ToolType, name string) api.ToolID {
	t.Helper()
	at := slices.IndexFunc(all, func(o api.ToolType) bool { return o.Name == name })
	require.GreaterOrEqual(t, at, 0, "there is no tool %s in %v", name, all)
	return all[at].ID
}

func chartTool(t *testing.T, h scripting.Host, name string) api.ToolID {
	t.Helper()
	types, err := h.Types()
	require.NoError(t, err)
	return toolOf(t, dataType(t, types, "charts").Tools, name)
}

func TestToolGeneratesAMap(t *testing.T) {
	h := newHost(t)
	call := api.ToolCall{Tool: chartTool(t, h, "Generate")}
	look, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Empty(t, look.Changed)
	assert.Equal(t, []api.ToolControl{
		{ID: "Seed", Kind: api.ToolField, Label: "Seed", Path: api.PathTo("Seed")},
		{ID: "Rough.Low", Kind: api.ToolField, Label: "Low", Path: api.PathTo("Rough").Into("Low")},
		{ID: "Kinds", Kind: api.ToolSlider, Label: "Kinds", Value: valueOf(t, 3.), Low: 1, High: 9},
		{ID: "From zero", Kind: api.ToolSwitch, Label: "From zero", Value: valueOf(t, true)},
		{ID: "Order", Kind: api.ToolChoice, Label: "Order", Value: valueOf(t, "rows"), Choices: []string{"rows", "columns"}},
		{ID: "Generate", Kind: api.ToolButton, Label: "Generate"},
		{Kind: api.ToolText, Label: "0 rows"},
	}, look.Controls)

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Generate"}
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Tiles", Value: valueOf(t, [][]int{{1, 2}, {0, 1}})}}, done.Changed)
	assert.Equal(t, "2 rows", done.Controls[6].Label, "it does not show what it did")

	call.Fields = []api.Field{{Name: "Seed", Value: valueOf(t, 0)}}
	call.Kept = []api.Field{{Name: "Kinds", Value: valueOf(t, 9.)}, {Name: "From zero", Value: valueOf(t, false)}, {Name: "Order", Value: valueOf(t, "columns")}}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Tiles", Value: valueOf(t, [][]int{{1, 3}, {2, 4}})}}, done.Changed)
	assert.Equal(t, valueOf(t, 9.), done.Controls[2].Value)
}

func TestToolShowsFieldsOfTypesOfTheEngine(t *testing.T) {
	h := newHost(t)
	types, err := h.Types()
	require.NoError(t, err)
	look, err := h.RunTool(api.ToolCall{Tool: toolOf(t, dataType(t, types, "posters").Tools, "Hang")})
	require.NoError(t, err)
	var paths []api.FieldPath
	for _, c := range look.Controls {
		paths = append(paths, c.Path)
	}
	assert.Equal(t, []api.FieldPath{api.PathTo("Art"), api.PathTo("Art").Into("Frame"), api.PathTo("At"), api.PathTo("Fade"), nil}, paths)
	assert.Equal(t, "Spare", look.Controls[4].Remembered)
}

func TestToolWithGroups(t *testing.T) {
	type wave struct {
		Enemy string
		Count int
	}
	h := newHost(t)
	call := api.ToolCall{
		Tool:   chartTool(t, h, "Waves"),
		Fields: []api.Field{{Name: "Waves", Value: valueOf(t, []wave{{"bat", 5}, {"rat", 6}})}},
		Act:    api.ToolAct{Kind: api.ToolClick, ID: "Wave 1/Remove"},
	}
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Waves", Value: valueOf(t, []wave{{"rat", 6}})}}, done.Changed)
	var ids []api.ControlID
	for _, c := range done.Controls {
		ids = append(ids, c.ID)
	}
	assert.Equal(t, []api.ControlID{"Wave 1", "Wave 1/Waves.item 1.Count", "Wave 1/Remove", "Add"}, ids)
	assert.Equal(t, api.PathTo("Waves").At(0).Into("Count"), done.Controls[1].Path)
}

// The IDs say which group a mark belongs to.
func TestToolWithSections(t *testing.T) {
	h := newHost(t)
	look, err := h.RunTool(api.ToolCall{Tool: chartTool(t, h, "Sections")})
	require.NoError(t, err)
	folded := map[api.ControlID]bool{}
	for _, c := range look.Controls {
		if c.Kind == api.ToolGroup {
			folded[c.ID] = c.Folded
		}
	}
	assert.Equal(t, map[api.ControlID]bool{"Seed": false, "More": true}, folded)
	var ids []api.ControlID
	for _, m := range look.Marks {
		ids = append(ids, m.ID)
	}
	assert.Equal(t, []api.ControlID{"Seed/Grain", "Seed/", "More/Edge", ""}, ids)
}

func TestToolWithRowsToSelect(t *testing.T) {
	type wave struct {
		Enemy string
		Count int
	}
	h := newHost(t)
	look, err := h.RunTool(api.ToolCall{
		Tool:     chartTool(t, h, "Pick"),
		Fields:   []api.Field{{Name: "Waves", Value: valueOf(t, []wave{{"bat", 5}, {"rat", 6}})}},
		Selected: []api.MarkName{"Waves/1"},
	})
	require.NoError(t, err)
	assert.Equal(t, []api.ToolControl{
		{ID: "Waves", Kind: api.ToolGroup, Label: "Waves"},
		{ID: "Waves/0", Kind: api.ToolRow, Label: "bat", Name: "Waves/0", Value: valueOf(t, false)},
		{ID: "Waves/1", Kind: api.ToolRow, Label: "rat", Name: "Waves/1", Value: valueOf(t, true)},
		{ID: "Waves/Waves.item 2.Count", Kind: api.ToolField, Label: "Count", Path: api.PathTo("Waves").At(1).Into("Count")},
	}, look.Controls)
}

func TestToolMakesAnEntry(t *testing.T) {
	h := newHost(t)
	load(t, h, nil)
	done, err := h.RunTool(api.ToolCall{Tool: chartTool(t, h, "Copy"), Fields: []api.Field{{Name: "Seed", Value: valueOf(t, 8)}}, Act: api.ToolAct{Kind: api.ToolClick, ID: "Copy"}})
	require.NoError(t, err)
	require.Len(t, done.Data, 1)
	assert.Equal(t, api.TableName("charts"), done.Data[0].Table)
	assert.Equal(t, api.EntryKey("copy"), done.Data[0].Key)
	assert.Equal(t, api.Field{Name: "Seed", Value: valueOf(t, 8)}, done.Data[0].Fields[0])
	assert.Empty(t, done.Changed)
}

func TestToolsOfScriptsAndFields(t *testing.T) {
	h := newHost(t)
	types, err := h.Types()
	require.NoError(t, err)
	at := slices.IndexFunc(types.Scripts, func(s api.ScriptType) bool { return s.Name == "Digger" })
	digger := types.Scripts[at]
	done, err := h.RunTool(api.ToolCall{Tool: toolOf(t, digger.Tools, "Deepen"), Act: api.ToolAct{Kind: api.ToolClick, ID: "Deeper"}})
	require.NoError(t, err)
	assert.Contains(t, done.Changed, api.Field{Name: "Depth", Value: valueOf(t, 4)}, "it does not begin with what the script has")

	swap := toolOf(t, digger.Fields[1].Shape.Tools, "Swap")
	done, err = h.RunTool(api.ToolCall{Tool: swap, Fields: []api.Field{{Name: "Low", Value: valueOf(t, 2.)}}, Act: api.ToolAct{Kind: api.ToolClick, ID: "Swap"}})
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Low", Value: valueOf(t, 0.)}, {Name: "High", Value: valueOf(t, 2.)}}, done.Changed)

	done, err = h.RunTool(api.ToolCall{Tool: toolOf(t, digger.Tools, "Deepen")})
	require.NoError(t, err)
	assert.Empty(t, done.Changed, "it changed something without a click")
}

func TestToolMistakes(t *testing.T) {
	h := newHost(t)
	for name, problem := range map[string]string{
		"Panics":    "oops",
		"Twice":     `two controls are named "Seed"`,
		"Elsewhere": "does not point to a field",
	} {
		_, err := h.RunTool(api.ToolCall{Tool: chartTool(t, h, name)})
		assert.ErrorContains(t, err, problem)
	}
	_, err := h.RunTool(api.ToolCall{Tool: "gone"})
	assert.ErrorContains(t, err, `there is no tool "gone"`)
}

// digging returns the tool that works in the scene, with a way of two points.
func digging(t *testing.T, act api.ToolAct) (scripting.Host, api.ToolCall) {
	t.Helper()
	h := newHost(t)
	types, err := h.Types()
	require.NoError(t, err)
	at := slices.IndexFunc(types.Scripts, func(s api.ScriptType) bool { return s.Name == "Digger" })
	fields := []api.Field{{Name: "Way", Value: valueOf(t, []api.Vec2{{X: 1}, {X: 2, Y: 3}})}, {Name: "Hole", Value: valueOf(t, "hole")}}
	return h, api.ToolCall{Tool: toolOf(t, types.Scripts[at].Tools, "Dig"), Fields: fields, Act: act}
}

func TestToolShowsMarks(t *testing.T) {
	h, call := digging(t, api.ToolAct{})
	call.Selected = []api.MarkName{"Point 1"}
	look, err := h.RunTool(call)
	require.NoError(t, err)
	plane := &api.Plane{X: api.Vec3{X: 10}, Y: api.Vec3{Y: -1}}
	way := []api.Vec3{{X: 1}, {X: 2, Y: 3}}
	assert.Equal(t, []api.ToolMark{
		{ID: "Point 0", Name: "Point 0", Kind: api.ToolHandle, Label: "Point 0", Points: way[:1], Plane: plane, Square: true},
		{ID: "Point 1", Name: "Point 1", Kind: api.ToolHandle, Label: "Point 1", Points: way[1:], Plane: plane},
		{ID: "Way", Kind: api.ToolLine, Label: "Way", Points: way},
		{Kind: api.ToolDots, Points: way},
	}, look.Marks)
	assert.Equal(t, 3.0, look.Brush)
	assert.Equal(t, "selected 1", look.Controls[0].Label)
	assert.Empty(t, look.Changed)
}

func TestToolActsOnMarks(t *testing.T) {
	place := []api.Vec3{{X: 5, Y: 6}}
	for name, test := range map[string]struct {
		act  api.ToolAct
		way  []api.Vec2
		says []api.MarkName // what is selected then
	}{
		"drag":   {api.ToolAct{Kind: api.ToolDrag, ID: "Point 1", Places: place}, []api.Vec2{{X: 1}, {X: 5, Y: 6}}, nil},
		"delete": {api.ToolAct{Kind: api.ToolDelete}, []api.Vec2{{X: 2, Y: 3}}, nil},
		"add":    {api.ToolAct{Kind: api.ToolClick, ID: "Way", Places: place}, []api.Vec2{{X: 1}, {X: 2, Y: 3}, {X: 5, Y: 6}}, []api.MarkName{"Point 2"}},
	} {
		t.Run(name, func(t *testing.T) {
			h, call := digging(t, test.act)
			call.Selected = []api.MarkName{"Point 0"}
			done, err := h.RunTool(call)
			require.NoError(t, err)
			assert.Equal(t, []api.Field{{Name: "Way", Value: valueOf(t, test.way)}}, done.Changed)
			assert.Equal(t, test.says, done.Selected)
			assert.Equal(t, test.says != nil, done.Selects)
			assert.Len(t, done.Marks, len(test.way)+2, "it shows what it did")
			if test.says != nil {
				assert.Equal(t, "selected 2", done.Controls[0].Label)
			}
		})
	}
}

func TestToolChangesWhatIsUnderIt(t *testing.T) {
	h, call := digging(t, api.ToolAct{Kind: api.ToolStroke, Places: []api.Vec3{{X: 1}, {X: 2}, {X: 3}}})
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.ToolChild{{Template: api.RefTo[api.TemplateRef]("hole"), Place: api.Vec3{X: 1}}, {Template: api.RefTo[api.TemplateRef]("hole"), Place: api.Vec3{X: 3}}}, done.Spawn, "they are half a brush apart")
	assert.Empty(t, done.Changed)

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Tidy"}
	call.Children = []api.ToolChild{{ID: "a"}, {ID: "b"}}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.ToolChild{{ID: "a", Place: api.Vec3{X: 1}}}, done.Move)
	assert.Equal(t, []api.EntityID{"b"}, done.Remove)
}
