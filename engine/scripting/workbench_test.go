package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestWorkbenchRunsAllItsPanels(t *testing.T) {
	h := newHost(t)
	types, err := h.Types()
	require.NoError(t, err)
	bench := dataType(t, types, "charts").Workbench
	require.NotNil(t, bench)
	assert.Equal(t, "Chart", bench.Name)
	assert.Equal(t, []string{"Size", "Broken", "Both"}, bench.Panels)
	assert.False(t, bench.Surface)

	broken := api.ToolControl{Kind: api.ToolProblem, Label: "oops", Panel: "Broken"}
	shown := func(size string) []api.ToolControl {
		return []api.ToolControl{
			{ID: "Size/Size", Kind: api.ToolField, Label: "Size", Path: []string{"Size"}, Panel: "Size"},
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

	call.Act = api.ToolAct{Kind: api.ToolClick, ID: "Size/Break"}
	done, err = h.RunTool(call)
	require.NoError(t, err)
	assert.Empty(t, done.Changed)
	assert.Equal(t, append(shown("Size 2"), api.ToolControl{Kind: api.ToolProblem, Label: "it broke", Panel: "Size"}), done.Controls)
}
