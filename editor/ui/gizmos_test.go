package ui

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestHoverShowsTheValue(t *testing.T) {
	sight := gizmo{id: "sight", field: "Sight", kind: api.GizmoRadius, value: valueOf(2.)}
	at := &protocol.Placement{Transform: scene.NewTransform(), Parent: scene.Matrix{A: 16, D: 16}}
	p := gripped{gizmos: func(*protocol.Placement) []gizmo { return []gizmo{sight} }, shown: placedPicture{scale: 2}}
	p.tool = func() (toolView, bool) { return toolView{}, false }
	p.newest = &protocol.Picture{Selected: at}
	p.hover(api.Vec2{X: 64})
	require.NotNil(t, p.hovered)
	assert.Equal(t, "Sight", p.hovered.field)
	p.hover(api.Vec2{X: 50})
	assert.Nil(t, p.hovered)
	p.hover(api.Vec2{Y: 64})
	p.leave()
	assert.Nil(t, p.hovered)
}

func TestLinesEndAtThePanel(t *testing.T) {
	panel := fluidui.Rect{X: 100, Y: 100, W: 200, H: 100} // and 20 around it
	type line = [][2]float64
	nan := math.NaN()
	for name, test := range map[string]struct {
		line line
		want []line
	}{
		"inside":          {line{{110, 110}, {200, 150}, {210, 160}}, []line{{{110, 110}, {200, 150}, {210, 160}}}},
		"far away":        {line{{200, 150}, {1e9, 150}}, []line{{{200, 150}, {320, 150}}}},
		"through":         {line{{-1e9, 150}, {1e9, 150}}, []line{{{80, 150}, {320, 150}}}},
		"outside":         {line{{0, 0}, {1000, 0}}, nil},
		"beside":          {line{{0, 150}, {0, 160}}, nil},
		"out and back in": {line{{200, 150}, {200, 1000}, {210, 1000}, {210, 150}}, []line{{{200, 150}, {200, 220}}, {{210, 220}, {210, 150}}}},
		"no number":       {line{{200, 150}, {nan, nan}}, nil},
	} {
		got := within(panel, test.line)
		require.Len(t, got, len(test.want), name)
		for i := range got {
			require.Len(t, got[i], len(test.want[i]), name)
			for j := range got[i] {
				assert.InDeltaSlice(t, test.want[i][j][:], got[i][j][:], 1e-6, name)
			}
		}
	}
}
