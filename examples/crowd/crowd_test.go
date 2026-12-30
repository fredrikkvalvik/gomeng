package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/examples/crowd/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

func TestEverybodyComes(t *testing.T) {
	skipIfShort(t)
	g := gametest.Start(t, scripts.Host())
	g.Wait(0.05)
	assert.Len(t, g.Entities(), 1001)
	assert.Empty(t, g.Logs())
}
