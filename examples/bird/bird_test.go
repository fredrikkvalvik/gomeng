package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/examples/bird/scripts"
)

// flies flaps whenever the bird is lower than the next gap.
func flies(t *testing.T, g *gametest.Game, done func() bool) {
	t.Helper()
	for range 60 * 20 {
		if done() {
			return
		}
		want := 140.
		for _, pipes := range g.All("Pipes") {
			if pipes.Position().X > 45 {
				want = pipes.Position().Y
				break
			}
		}
		if g.Find("Bird").Position().Y > want+15 {
			g.Press("flap")
		} else {
			g.Step()
		}
	}
	t.Fatalf("the score is %s\n%s", g.Find("Score").Text(), g.Logs())
}

func TestThroughTheGaps(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	g.Wait(1)
	assert.Equal(t, 140., g.Find("Bird").Position().Y, "it waits for the first flap")
	assert.Empty(t, g.All("Pipes"))
	g.Press("flap")
	flies(t, g, func() bool { return g.Find("Score").Text() == "3" })
	assert.LessOrEqual(t, len(g.All("Pipes")), 3, "those that are out of sight go")

	g.Reload()
	flies(t, g, func() bool { return g.Find("Score").Text() == "5" })

	pipes := func() float64 { return g.All("Pipes")[0].Position().X }
	g.WaitUntil("the crash", 5, func() bool {
		before := pipes()
		g.Step()
		return pipes() == before
	})
	assert.Equal(t, "5", g.Find("Score").Text())
	g.Press("flap")
	g.WaitUntil("the next game", 3, func() bool { return g.Find("Score").Text() == "0" })
	assert.Empty(t, g.All("Pipes"))
	assert.Empty(t, g.Problem())
	assert.Empty(t, g.Logs())
}

func TestTheGroundEndsTheGame(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	g.Press("flap")
	g.Wait(1.5)
	assert.InDelta(t, 280, g.Find("Bird").Position().Y, 3)
	g.WaitUntil("the next game", 3, func() bool { return g.Find("Bird").Position().Y == 140 })
}
