package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestTheNameOfAListHasRoom(t *testing.T) {
	const name = 44
	for _, width := range []float64{165, 200, 300} {
		ui := fluidui.NewUI()
		ui.MeasureWidget = func(*fluidui.Widget) (float64, float64) { return name, 18 }
		list := &entryGrid{m: &workbench{}, entry: fluidui.NewProperty(api.NoKey), about: func(api.EntryKey) thing { return thing{} }}
		require.NoError(t, ui.AddTree(fluidui.FlexColumn(listHead(
			fluidui.Text("Levels").ID("name").Truncate().Grow(1),
			gridButtons(list, "list", list.entry),
		)).Width(fluidui.Percent(100))))
		require.NoError(t, ui.Layout(fluidui.Rect{W: width, H: 400}))
		seen := 0
		for _, w := range ui.Inspect() {
			switch w.ID {
			case "name":
				assert.GreaterOrEqual(t, w.Bounds.W, float64(name), "in a panel of %v", width)
				seen++
			case "list-down":
				assert.LessOrEqual(t, w.Bounds.X+w.Bounds.W, width, "the last button in a panel of %v", width)
				seen++
			}
		}
		assert.Equal(t, 2, seen)
	}
}
