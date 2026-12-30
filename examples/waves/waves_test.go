package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/examples/waves/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// Plays through both scenes twice. Scripts do everything here that they can do
// together.
func TestTwoWaves(t *testing.T) {
	skipIfShort(t)
	g := gametest.Start(t, scripts.Host())
	playUntil := func(what string, done func() bool) {
		t.Helper()
		g.WaitUntil(what, 60, done)
	}
	in := func(scene string) func() bool { return func() bool { return g.Scene() == scene } }
	bank := func() (gold int) {
		g.Field(g.Find("Bank"), "Gold", &gold)
		return gold
	}
	playUntil("a shot", func() bool { return len(g.All("Shot")) > 0 })
	playUntil("gold", func() bool { return g.Find("Purse").Text() == "Gold: 1" })
	playUntil("the star", in("won"))
	assert.Equal(t, 5, bank())
	g.Step()
	assert.Equal(t, "Gold: 5", g.Find("Purse").Text(), "it is still there")
	playUntil("the next wave", in("main"))
	g.Click("Speed")
	require.Equal(t, 2., g.Speed())
	assert.Equal(t, "Speed: 2", g.Find("Speed").Text())
	playUntil("the star again", in("won"))
	assert.Equal(t, 10, bank())
	assert.Empty(t, g.Problem())
	assert.Empty(t, g.Logs())
}
