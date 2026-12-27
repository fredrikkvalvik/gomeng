package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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

func TestFindAll(t *testing.T) {
	h := newHand(t, touchable("a", "Typist", 50, 50), touchable("b", "Feeler", 60, 50), touchable("c", "Feeler", 70, 50))
	name := h.g.Entity("a").Name
	h.g.Entity("b").Name, h.g.Entity("c").Name = name, "Other"
	h.g.step(1. / 60)
	assert.EqualValues(t, 1, field(t, h.g, h.g.Entity("a"), "Others").Int)
}

func TestGroups(t *testing.T) {
	logs := logged(t)
	h := newHand(t, touchable("a", "Typist", 50, 50), touchable("b", "Feeler", 60, 50), touchable("c", "Feeler", 70, 50))
	h.g.Entity("b").Transform.Groups = []string{"flying", "enemy"}
	h.sets("a", "Group", textValue("enemy"))
	h.sets("a", "Join", api.Value{Kind: api.KindBool, Bool: true})
	found := func() int64 {
		h.g.step(1. / 60)
		return field(t, h.g, h.g.Entity("a"), "Found").Int
	}
	assert.EqualValues(t, 2, found())
	assert.EqualValues(t, 2, found(), "it joins only once")
	h.sets("a", "Join", api.Value{Kind: api.KindBool})
	assert.EqualValues(t, 1, found())
	assert.Empty(t, h.g.Entity("a").Transform.Groups)

	h.g.Entity("b").Name = "Twin"
	found()
	assert.Empty(t, logs.String())
	h.g.Entity("c").Name = "Twin"
	found()
	found()
	assert.Equal(t, 1, strings.Count(logs.String(), "there are several"), logs.String())
}

func TestKeyNames(t *testing.T) {
	for _, name := range []api.Key{
		"ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Space", "Enter", "Escape", "Tab", "Backspace", "Shift", "Control", "Alt",
		"A", "Z", "Digit0", "Digit9", "F1", "F12",
	} {
		assert.True(t, isKey(name), name)
	}
	assert.False(t, isKey("Left"))
}
