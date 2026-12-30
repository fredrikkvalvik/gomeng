package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestKeyboard(t *testing.T) {
	h := newHand(t, touchable("a", "Typist", 50, 50))
	types := func(held map[api.Key]bool, pressed ...api.Key) {
		h.g.typed(typing{pressed: pressed, held: held})
		h.g.step(1. / 60)
	}
	left := map[api.Key]bool{"ArrowLeft": true}
	types(left, "ArrowLeft")
	types(left)
	types(nil, "A", "Digit1")
	assert.Equal(t, []string{"ArrowLeft", "A", "Digit1"}, h.heard("a"))
	assert.EqualValues(t, 2, field(t, h.g, h.g.Entity("a"), "Held").Int)

	h.g.speed = 3
	types(nil, "B")
	assert.Equal(t, []string{"B"}, h.heard("a"), "once, although there are more updates")
	h.g.speed = 1
	types(nil, "Escape")
	assert.Zero(t, h.g.speed)
	types(nil, "Escape")
	assert.Equal(t, 1., h.g.speed, "keys work in a pause")
	assert.Equal(t, []string{"Escape", "Escape"}, h.heard("a"))

	logs := logged(t)
	h.sets("a", "Wrong", api.Value{Kind: api.KindBool, Bool: true})
	types(nil)
	types(nil)
	assert.Contains(t, logs.String(), `there is no key \"Left\"`)
}

func TestFindByType(t *testing.T) {
	logs := logged(t)
	h := newHand(t, touchable("a", "Typist", 50, 50), touchable("b", "Feeler", 60, 50), touchable("c", "Feeler", 70, 50))
	h.sets("a", "Look", api.Value{Kind: api.KindBool, Bool: true})
	found := func() []api.EntityRef {
		t.Helper()
		h.g.step(1. / 60)
		require.Empty(t, h.g.ScriptProblem())
		var refs []api.EntityRef
		h.seen("a", "Found", &refs)
		return refs
	}
	b, c, a := entityRef("b"), entityRef("c"), entityRef("a")
	assert.Equal(t, []api.EntityRef{b, c, b, a, entityRef("global")}, found(), "the one in the global scene is found too")
	found()
	assert.Equal(t, 1, strings.Count(logs.String(), "the one Feeler, but there are several"), logs.String())
	require.NoError(t, h.g.Apply(scene.RemoveEntity{Entity: "b"}))
	assert.Equal(t, []api.EntityRef{c, c, a, entityRef("global")}, found())
}
