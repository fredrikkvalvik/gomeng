package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"

	"github.com/fredrikkvalvik/gomeng/project/newgame/scripts"
)

func TestThePlayerWalks(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	before := g.Find("Player").Position()
	g.Hold("right")
	g.Wait(0.5)
	assert.Greater(t, g.Find("Player").Position().X, before.X)
	assert.Empty(t, g.Problem())
}
