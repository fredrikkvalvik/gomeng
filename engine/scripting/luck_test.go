package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestMathsInScripts(t *testing.T) {
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Gambler", e))
	require.NoError(t, h.Start(1))
	assert.Equal(t, []string{
		"vec2 {5 6} {3 4} {3 3} 9 5 {2.5 3} {0 0} {0 0}",
		"toward {2.5 3} true",
		"angle 90 30 135",
		"front -1",
		"color {0.5 0.5 0.5 0.5}",
		"clamp 3 0.5 2",
		"wrap 2 10",
		"turn 20 362 3",
		"part 0.75 0",
	}, e.logs)
}

func TestLuckGoesOnAfterItWasSaved(t *testing.T) {
	weapons := []api.DataTable{{Name: "weapons", Entries: []api.DataEntry{{Key: "axe"}, {Key: "bow"}, {Key: "club"}}}}
	h, e := newHost(t), &entity{}
	require.NoError(t, h.LoadData(weapons))
	require.NoError(t, h.Create(1, "Gambler", e))
	require.NoError(t, h.Start(1))
	require.NoError(t, h.Update(1, 0))
	snap, err := h.Save(1)
	require.NoError(t, err)

	again, loaded := newReloadedHost(t), &entity{}
	require.NoError(t, again.LoadData(weapons))
	warnings, err := again.Restore(1, snap, loaded)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	e.logs = nil
	for range 5 {
		require.NoError(t, h.Update(1, 0))
		require.NoError(t, again.Update(1, 0))
	}
	assert.Equal(t, e.logs, loaded.logs)
	assert.NotEqual(t, loaded.logs[0], loaded.logs[1])
}

func TestLuckWithNothingToPick(t *testing.T) {
	h := newHost(t)
	require.NoError(t, h.Create(1, "Gambler", &entity{}))
	require.NoError(t, h.Start(1))
	for wrong, message := range map[string]string{
		"pick": "nothing to pick from", "weights": "that has a weight", "int": "from 0 up to 0",
	} {
		require.NoError(t, h.SetField(1, "Break", valueOf(t, wrong)))
		assert.ErrorContains(t, h.Update(1, 0), message)
	}
}
