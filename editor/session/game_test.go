package session

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// This builds the real example and opens its window for a moment.
func TestTheRealGame(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	v := &viewer{}
	session := Start("../../examples/mover", v.show)
	defer session.Close()
	view := v.waitAtMost(t, time.Minute, "running", func(v View) bool { return v.Phase == Running || v.Phase == Stopped })
	require.Empty(t, view.Problem)
	require.Equal(t, Running, view.Phase)
	session.Select(view.Entities[0].ID)

	speed := func(v View) (component int, speed api.Value) {
		for i, c := range v.Selected.Components {
			for _, f := range c.Fields {
				if f.Name == "Speed" {
					return i, f.Value
				}
			}
		}
		return -1, api.Value{}
	}
	component, _ := speed(v.view())
	require.GreaterOrEqual(t, component, 0)

	start := v.view().Selected.Transform.Position
	require.NoError(t, session.Edit(scene.Edit{Entity: view.Entities[0].ID, Component: component, Field: "Speed", Value: float(3)}))
	session.SetPlaying(true)
	moved := v.waitAtMost(t, time.Minute, "moved", func(v View) bool { return v.Selected.Transform.Position != start })
	_, got := speed(moved)
	assert.Equal(t, float(3), got)
}
