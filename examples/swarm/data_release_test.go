//go:build !dev

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/examples/swarm/scripts"
)

// Someone who edits the data can delete what a run needs while it goes on. Only
// compiled scripts can be reached from here to try that.
func TestGoesOnWithoutData(t *testing.T) {
	skipIfShort(t)
	s := newRun(t)
	s.takesAll()
	s.set("Rules", "Time", 300.)
	s.waits(300)
	require.NotEmpty(t, s.enemies())
	require.NoError(t, scripts.Host().LoadData(nil))
	s.waits(120)
	assert.Empty(t, s.enemies(), "their kinds are gone")
	s.isFine()
}
