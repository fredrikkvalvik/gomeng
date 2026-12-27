package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// These tests run against compiled scripts by default and against interpreted
// ones with -tags dev. Both must pass: a difference is a bug.

func startCounter(t *testing.T) (scripting.Host, *entity) {
	t.Helper()
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Counter"))
	require.NoError(t, h.Start(1, e))
	return h, e
}

func TestNames(t *testing.T) {
	names, err := newHost(t).Names()
	require.NoError(t, err)
	assert.Equal(t, []string{"Counter", "Faulty", "Plain"}, names)
}

func TestStartAndUpdate(t *testing.T) {
	h, e := startCounter(t)
	require.NoError(t, h.Update(1, e, 0.5))
	require.NoError(t, h.Update(1, e, 0.5))
	assert.Equal(t, api.Vec2{X: 1.5, Y: 202}, e.pos)
	assert.Equal(t, []string{"started"}, e.logs)
}

func TestOptionalInterfacesAreOptional(t *testing.T) {
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Plain"))
	require.NoError(t, h.Start(1, e))
	snap, err := h.Save(1)
	require.NoError(t, err)
	assert.Nil(t, snap.State)
}

func TestFields(t *testing.T) {
	h, e := startCounter(t)
	require.NoError(t, h.SetField(1, "Step", "10"))
	require.NoError(t, h.SetField(1, "Offset", `{"X":3,"Y":4}`))
	require.NoError(t, h.SetField(1, "Tags", `["x","y"]`))
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{
		{Name: "Step", Type: "int", JSON: "10"},
		{Name: "Offset", Type: "api.Vec2", JSON: `{"X":3,"Y":4}`},
		{Name: "Tags", Type: "[]string", JSON: `["x","y"]`},
	}, fields)
	require.NoError(t, h.Update(1, e, 1))
	assert.Equal(t, 13.0, e.pos.X, "the script does not see the new values")
}

func TestSetFieldRejectsBadInput(t *testing.T) {
	h, _ := startCounter(t)
	assert.Error(t, h.SetField(1, "Step", `"text"`), "wrong type")
	assert.Error(t, h.SetField(1, "Missing", "1"), "no such field")
	assert.Error(t, h.SetField(1, "state", "{}"), "unexported field")
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, "1", fields[0].JSON, "Step changed")
}

func TestSaveAndRestore(t *testing.T) {
	h, e := startCounter(t)
	require.NoError(t, h.SetField(1, "Step", "5"))
	require.NoError(t, h.Update(1, e, 0))
	require.NoError(t, h.Update(1, e, 0))
	snap, err := h.Save(1)
	require.NoError(t, err)

	reloaded, e := newReloadedHost(t), &entity{}
	warnings, err := reloaded.Restore(1, snap)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	require.NoError(t, reloaded.Update(1, e, 1))
	assert.Equal(t, api.Vec2{X: 15, Y: 303}, e.pos)
}

func TestRestoreAfterFieldsChanged(t *testing.T) {
	h := newHost(t)
	warnings, err := h.Restore(1, api.Snapshot{Script: "Counter", State: []byte("junk"), Fields: []api.Field{
		{Name: "Step", Type: "int", JSON: "7"},
		{Name: "Tags", Type: "int", JSON: "1"},
		{Name: "Gone", Type: "string", JSON: `"x"`},
	}})
	require.NoError(t, err)
	assert.Len(t, warnings, 3)
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, "7", fields[0].JSON, "Step was not restored")
	assert.Equal(t, `["a"]`, fields[2].JSON, "Tags lost its default")
}

func TestPanicsBecomeErrors(t *testing.T) {
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Faulty"))
	for mode, message := range map[string]string{
		"panic": "boom", "error": "bad thing", "nil": "nil pointer", "index": "out of range",
	} {
		require.NoError(t, h.SetField(1, "Mode", `"`+mode+`"`))
		assert.ErrorContains(t, h.Update(1, e, 0), message, mode)
	}
	require.NoError(t, h.SetField(1, "Mode", `""`))
	assert.NoError(t, h.Update(1, e, 0), "the script is not usable after a panic")
}

func BenchmarkUpdate(b *testing.B) {
	h, e := newHost(b), &entity{}
	require.NoError(b, h.Create(1, "Plain"))
	for b.Loop() {
		e.logs = e.logs[:0]
		if err := h.Update(1, e, 0.016); err != nil {
			b.Fatal(err)
		}
	}
}
