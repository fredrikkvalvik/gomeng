package scripting_test

import (
	"math"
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
	require.NoError(t, h.Create(1, "Counter", e))
	require.NoError(t, h.Start(1))
	return h, e
}

func TestNames(t *testing.T) {
	names, err := newHost(t).Names()
	require.NoError(t, err)
	assert.Equal(t, []api.ScriptName{"Caster", "Conductor", "Counter", "Digger", "Faulty", "Filer", "Gambler", "Generic", "Kinds", "Painter", "Plain", "Reader", "Ringer", "Swinger", "Tagged", "Talker", "Timed"}, names)
}

func TestStartAndUpdate(t *testing.T) {
	h, e := startCounter(t)
	require.NoError(t, h.Update(1, 0.5))
	require.NoError(t, h.Update(1, 0.5))
	assert.Equal(t, api.Vec2{X: 1.5, Y: 202}, e.pos)
	assert.Equal(t, []string{"started"}, e.logs)
}

func TestOptionalInterfacesAreOptional(t *testing.T) {
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Plain", e))
	require.NoError(t, h.Start(1))
	snap, err := h.Save(1)
	require.NoError(t, err)
	assert.Nil(t, snap.State)

	require.NoError(t, h.Create(2, "Kinds", e))
	require.NoError(t, h.Update(2, 1), "it has no Update")
}

func TestFields(t *testing.T) {
	h, e := startCounter(t)
	require.NoError(t, h.SetField(1, "Step", valueOf(t, 10)))
	require.NoError(t, h.SetField(1, "Offset", valueOf(t, api.Vec2{X: 3, Y: 4})))
	require.NoError(t, h.SetField(1, "Tags", valueOf(t, []string{"x", "y"})))
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{
		{Name: "Step", Value: valueOf(t, 10)},
		{Name: "Offset", Value: valueOf(t, api.Vec2{X: 3, Y: 4})},
		{Name: "Tags", Value: valueOf(t, []string{"x", "y"})},
	}, fields)
	require.NoError(t, h.Update(1, 1))
	assert.Equal(t, 13.0, e.pos.X, "the script does not see the new values")
}

// Every kind of field must convert the same way in both modes.
func TestFieldKinds(t *testing.T) {
	type item struct {
		Name string
		Cost int
	}
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Kinds", e))
	want := []api.Field{
		{Name: "Bool", Value: valueOf(t, true)},
		{Name: "Small", Value: valueOf(t, 200)},
		{Name: "Big", Value: valueOf(t, int64(math.MaxInt64))},
		{Name: "Float", Value: valueOf(t, 0.1)},
		{Name: "Named", Value: valueOf(t, "fire")},
		{Name: "Items", Value: valueOf(t, []item{{"sword", 3}, {"bow", 5}})},
		{Name: "Counts", Value: valueOf(t, map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5, "f": 6})}, // enough to not come out sorted by luck
		{Name: "Pair", Value: valueOf(t, [2]bool{true, false})},
	}
	for _, f := range want {
		require.NoError(t, h.SetField(1, f.Name, f.Value), f.Name)
	}
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, want, fields)
}

func TestSetFieldRejectsBadInput(t *testing.T) {
	h, _ := startCounter(t)
	assert.Error(t, h.SetField(1, "Step", valueOf(t, "text")), "wrong type")
	assert.Error(t, h.SetField(1, "Missing", valueOf(t, 1)), "no such field")
	assert.Error(t, h.SetField(1, "state", api.Value{Kind: api.KindStruct}), "unexported field")
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, valueOf(t, 1), fields[0].Value, "Step changed")
}

func TestSaveAndRestore(t *testing.T) {
	h, _ := startCounter(t)
	require.NoError(t, h.SetField(1, "Step", valueOf(t, 5)))
	require.NoError(t, h.Update(1, 0))
	require.NoError(t, h.Update(1, 0))
	snap, err := h.Save(1)
	require.NoError(t, err)

	reloaded, e := newReloadedHost(t), &entity{}
	warnings, err := reloaded.Restore(1, snap, e)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	require.NoError(t, reloaded.Update(1, 1))
	assert.Equal(t, api.Vec2{X: 15, Y: 303}, e.pos)
}

func TestRestoreAfterFieldsChanged(t *testing.T) {
	h := newHost(t)
	warnings, err := h.Restore(1, api.Snapshot{Script: "Counter", State: []byte("junk"), Fields: []api.Field{
		{Name: "Step", Value: valueOf(t, 7)},
		{Name: "Tags", Value: valueOf(t, 1)},
		{Name: "Gone", Value: valueOf(t, "x")},
	}}, &entity{})
	require.NoError(t, err)
	assert.Len(t, warnings, 3)
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, valueOf(t, 7), fields[0].Value, "Step was not restored")
	assert.Equal(t, valueOf(t, []string{"a"}), fields[2].Value, "Tags lost its default")
}

func TestGenerics(t *testing.T) {
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Generic", e))
	require.NoError(t, h.Update(1, 0))
	assert.Equal(t, []string{
		"popped rock", "sum 6 5.5", "names fire,ice", "cheapest ice", "tree a m z", "state gold 7", "types true false",
	}, e.logs)
	fields, err := h.Fields(1)
	require.NoError(t, err)
	assert.Equal(t, []api.Field{{Name: "Deck", Value: valueOf(t, struct {
		Items []struct {
			Name string
			Cost int
		}
	}{[]struct {
		Name string
		Cost int
	}{{"fire", 3}, {"ice", 1}}})}}, fields)
}

func TestPanicsBecomeErrors(t *testing.T) {
	h, e := newHost(t), &entity{}
	require.NoError(t, h.Create(1, "Faulty", e))
	for mode, message := range map[string]string{
		"panic": "boom", "error": "bad thing", "nil": "nil pointer", "index": "out of range",
	} {
		require.NoError(t, h.SetField(1, "Mode", valueOf(t, mode)))
		assert.ErrorContains(t, h.Update(1, 0), message, mode)
	}
	require.NoError(t, h.SetField(1, "Mode", valueOf(t, "")))
	assert.NoError(t, h.Update(1, 0), "the script is not usable after a panic")
}

func BenchmarkUpdate(b *testing.B) {
	h, e := newHost(b), &entity{}
	require.NoError(b, h.Create(1, "Plain", e))
	for b.Loop() {
		e.logs = e.logs[:0]
		if err := h.Update(1, 0.016); err != nil {
			b.Fatal(err)
		}
	}
}
