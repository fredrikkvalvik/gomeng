package main

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/examples/family/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

func TestTheYoungestOnlyFollows(t *testing.T) {
	skipIfShort(t)
	g := gametest.Start(t, scripts.Host())
	parent, child, grandchild := g.Find("Parent").Position(), g.Find("Child").Position(), g.Find("Grandchild").Position()
	g.Wait(1)
	assert.NotEqual(t, parent, g.Find("Parent").Position())
	assert.NotEqual(t, child, g.Find("Child").Position())
	assert.Equal(t, grandchild, g.Find("Grandchild").Position())
	assert.Empty(t, g.Logs())
}
