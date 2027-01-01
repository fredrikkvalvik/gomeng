package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func TestATooltipDoesNotTakeAClick(t *testing.T) {
	clicked := false
	covering := iconButton("below", lucide.Plus, "Add", func() {})
	covering.Widget.TooltipBounds = fluidui.Rect{W: 100, H: rowHeight} // it has no size before it is drawn
	ui := fluidui.NewUI()
	require.NoError(t, ui.AddTree(fluidui.FlexColumn(iconButton("above", lucide.ArrowLeft, "Back", func() { clicked = true }), covering)))
	require.NoError(t, ui.Layout(fluidui.Rect{W: 200, H: 200}))
	middle := func(id string) (x, y float64) {
		at, ok := ui.Bounds(id)
		require.True(t, ok)
		return at.X + at.W/2, at.Y + at.H/2
	}

	ui.PointerMove(middle("below"))
	assert.False(t, ui.StepTooltips())
	ui.AnimationTime = 0.4
	assert.False(t, ui.StepTooltips(), "it waits")
	ui.AnimationTime = 1
	require.True(t, ui.StepTooltips(), "it is there now")
	x, y := middle("above")
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	assert.True(t, clicked)
}
