package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func (k *talk) timed(do string) (*entity, int) {
	k.t.Helper()
	e := &entity{id: "timed"}
	script, err := k.manager.Attach("Timed", []api.Field{{Name: "Do", Value: valueOf(k.t, do)}}, e)
	require.NoError(k.t, err)
	k.t.Cleanup(func() { k.manager.Remove(script) })
	return e, script
}

func (k *talk) passes(seconds ...float64) {
	for _, dt := range seconds {
		k.manager.Update(steady(dt), nobodyNew)
	}
}

func TestAfter(t *testing.T) {
	k := newTalk(t)
	e, _ := k.timed("wait")
	k.passes(0.25, 0.5, 0, 0)
	assert.Empty(t, e.logs, "no time passes in the last two")
	k.passes(0.25, 5)
	assert.Equal(t, []string{"2 [ding dong]"}, e.logs)
	assert.Empty(t, k.manager.Problem())
}

func TestAfterNeedsAHandler(t *testing.T) {
	k := newTalk(t)
	k.timed("wait for nobody")
	k.passes(1)
	assert.Contains(t, k.manager.Problem(), "this script has no handler for scripts.Unheard")
}

func TestCancel(t *testing.T) {
	k := newTalk(t)
	e, _ := k.timed("wait and cancel")
	k.passes(0.5, 1, 1)
	assert.Equal(t, []string{"hush", "3 []"}, e.logs)

	e, _ = k.timed("cancel too late")
	k.passes(0.5, 1, 1)
	assert.Equal(t, []string{"hush"}, e.logs, "both were due in the same update")

	assert.Empty(t, k.manager.Problem())
	k.timed("cancel for nobody")
	k.passes(1)
	assert.Contains(t, k.manager.Problem(), "Cancel: this script has no handler for scripts.Unheard")
}

func TestAnimate(t *testing.T) {
	for do, want := range map[string][]float64{
		"slide":     {80. / 64, 10, 80, 80},
		"own curve": {40, 80 * 0.7071067811865476, 80, 80},
		"replace":   {-20, -40, -80, -80},
		"chain":     {0, 0, 0, 40},
		"stop":      {20, 40, 40, 40},
	} {
		k := newTalk(t)
		e, _ := k.timed(do)
		var got []float64
		for _, dt := range []float64{0.25, 0.25, 0.5, 0.5} {
			k.passes(dt)
			got = append(got, e.pos.X)
		}
		assert.InDeltaSlice(t, want, got, 1e-9, do)
	}
}

func TestAPanicInAnAnimation(t *testing.T) {
	k := newTalk(t)
	k.timed("panic")
	k.passes(0.1)
	assert.Contains(t, k.manager.Problem(), "script panic: no")
}

func TestSettle(t *testing.T) {
	k := newTalk(t)
	slide, _ := k.timed("slide")
	chain, _ := k.timed("chain")
	forever, _ := k.timed("forever")
	k.passes(0.25)
	k.manager.Settle(nobodyNew)
	assert.Equal(t, 80.0, slide.pos.X)
	assert.Equal(t, 80.0, chain.pos.X, "also what it starts")
	assert.Equal(t, []string{"pulse"}, forever.logs, "but not over and over")
	k.passes(0.25)
	assert.Equal(t, 80.0, slide.pos.X)
}

func TestTimersMoveToANewHost(t *testing.T) {
	h := newHost(t)
	require.NoError(t, h.Create(1, "Timed", &entity{}))
	require.NoError(t, h.SetField(1, "Do", valueOf(t, "wait")))
	require.NoError(t, h.Update(1, 0.75))
	snap, err := h.Save(1)
	require.NoError(t, err)
	require.Len(t, snap.Timers, 1)
	assert.Equal(t, 0.25, snap.Timers[0].Left)

	reloaded, e := newReloadedHost(t), &entity{}
	warnings, err := reloaded.Restore(1, snap, e)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	require.NoError(t, reloaded.Update(1, 0.25))
	_, err = reloaded.Deliver()
	require.NoError(t, err)
	assert.Equal(t, []string{"2 [ding dong]"}, e.logs)

	snap.Timers[0].Type = "scripts.Gone"
	warnings, err = newReloadedHost(t).Restore(1, snap, &entity{})
	require.NoError(t, err)
	assert.Equal(t, []string{"Timed: the scripts.Gone it was waiting for no longer fits"}, warnings)
}
