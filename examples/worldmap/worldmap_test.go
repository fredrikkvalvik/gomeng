package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/examples/worldmap/scripts"
)

func TestTheGameShowsTheMap(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	g.Step()
	places := g.All("Place")
	require.Len(t, places, 4)
	assert.Len(t, g.All("Path"), 4)
	assert.Equal(t, script.Vec2{X: 120, Y: 180}, places[0].Position())
	name, ok := places[0].Child("Name")
	require.True(t, ok)
	assert.Equal(t, "Gate", name.Text())
	assert.Empty(t, g.Problem())
	assert.Empty(t, g.Logs())
}

// drawer uses the workbench as the editor does.
type drawer struct {
	t        *testing.T
	m        scripts.WorldMap
	selected []string
}

func (d *drawer) do(mode string, act api.ToolAct) {
	d.t.Helper()
	fields, err := value.DataFields(&d.m)
	require.NoError(d.t, err)
	host := scripts.Host()
	types, err := host.Types()
	require.NoError(d.t, err)
	for _, data := range types.Data {
		if data.Name == "maps" {
			answer, err := host.RunTool(api.ToolCall{Tool: data.Workbench.ID, Fields: fields, Mode: mode, Selected: d.selected, Act: act})
			require.NoError(d.t, err)
			for _, c := range answer.Controls {
				assert.NotEqual(d.t, api.ToolProblem, c.Kind, c.Label)
			}
			require.NoError(d.t, value.Fill(&d.m, answer.Changed))
			if answer.Selects {
				d.selected = answer.Selected
			}
		}
	}
}

func TestDrawAMap(t *testing.T) {
	d := &drawer{t: t}
	for _, x := range []float64{100, 200, 300} {
		d.do("Add", api.ToolAct{Kind: api.ToolStroke, Places: []api.Vec3{{X: x, Y: 100}}})
	}
	require.Len(t, d.m.Places, 3)
	assert.Equal(t, scripts.Place{Key: "3", Name: "Place 3", Kind: "fight", At: script.Vec2{X: 300, Y: 100}}, d.m.Places[2])
	assert.Equal(t, []string{"3"}, d.selected)

	connect := func(from, to string) {
		d.do("Connect", api.ToolAct{Kind: api.ToolStroke, From: from, To: to, Places: []api.Vec3{{}, {X: 1}}})
	}
	connect("1", "2")
	connect("2", "3")
	connect("2", "1")
	connect("3", "3")
	connect("3", "")
	assert.Equal(t, []scripts.Path{{From: "1", To: "2"}, {From: "2", To: "3"}}, d.m.Paths, "each only once, and never to nowhere")

	d.selected = []string{"1", "2"}
	d.do("Select", api.ToolAct{Kind: api.ToolDrag, ID: "mode:Select/1", Places: []api.Vec3{{X: 100, Y: 150}}, By: api.Vec3{Y: 50}})
	assert.Equal(t, script.Vec2{X: 200, Y: 150}, d.m.Places[1].At, "it goes along")

	d.do("Select", api.ToolAct{Kind: api.ToolCommand, ID: "Duplicate"})
	assert.Equal(t, []string{"4", "5"}, d.selected)
	assert.Equal(t, scripts.Path{From: "4", To: "5"}, d.m.Paths[2])

	d.do("Add", api.ToolAct{Kind: api.ToolCommand, ID: "Delete"})
	assert.Len(t, d.m.Places, 3)
	d.selected = []string{"2"}
	d.do("Select", api.ToolAct{Kind: api.ToolCommand, ID: "Delete"})
	assert.Len(t, d.m.Places, 2)
	assert.Empty(t, d.m.Paths)
}
