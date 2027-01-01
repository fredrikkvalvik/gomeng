package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestToolsRemember(t *testing.T) {
	h := newHost(t)
	load(t, h, []api.DataTable{{Name: "charts", Entries: []api.DataEntry{{Key: "sales"}, {Key: "copy"}}}})
	types, err := h.Types()
	require.NoError(t, err)
	call := api.ToolCall{}
	for _, tool := range dataType(t, types, "charts").Tools {
		switch tool.Name {
		case "Remembers":
			call.Tool = tool.ID
		case "Confuses":
			_, err := h.RunTool(api.ToolCall{Tool: tool.ID})
			assert.ErrorContains(t, err, `"Of" is remembered as something else than a float64`)
		}
	}
	rough := func(low, high float64) api.Value {
		return api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: "Low", Value: valueOf(t, low)}, {Name: "High", Value: valueOf(t, high)}}}
	}
	shown := func(of string, rough api.Value) []api.ToolControl {
		return []api.ToolControl{
			{ID: "Of", Kind: api.ToolField, Label: "Of", Remembered: "Of", Value: valueOf(t, of), Shape: api.Shape{Kind: api.KindString, Refers: api.RefKind{What: api.RefData, Table: "charts"}}},
			{ID: "Rough.High", Kind: api.ToolField, Label: "High", Path: api.PathTo("High"), Remembered: "Rough", Value: rough, Shape: api.Shape{Kind: api.KindFloat}, In: scriptsPath + ".limits"},
			{ID: "Higher", Kind: api.ToolButton, Label: "Higher"},
		}
	}
	look, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, shown("sales", rough(1, 2)), look.Controls)
	assert.Empty(t, look.Remembered)

	call.Remembered = []api.Field{{Name: "Rough", Value: rough(5, 6)}, {Name: "Other", Value: valueOf(t, 1)}}
	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Higher"}
	done, err := h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Of", Value: valueOf(t, "copy")}, {Name: "Rough", Value: rough(5, 7)}}, done.Remembered)
	assert.Equal(t, shown("copy", rough(5, 7)), done.Controls)
	assert.Empty(t, done.Changed)

	call.Act = api.ToolAct{}
	call.Remembered = []api.Field{{Name: "Of", Value: valueOf(t, 3)}}
	look, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Equal(t, shown("sales", rough(1, 2)), look.Controls, "it was something else in earlier code")
}
