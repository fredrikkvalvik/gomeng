package player

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// The sounds themselves are for people to hear.
func TestWhatCannotBePlayed(t *testing.T) {
	var p Player
	assert.Empty(t, p.Stop())
	assert.NoError(t, p.Play(""), "that only stops")
	dir := paths.OnDisk(t.TempDir())
	assert.ErrorContains(t, p.Play(dir.Join("gone.wav")), "play a sound")
	broken := dir.Join("broken.wav")
	require.NoError(t, os.WriteFile(string(broken), []byte("noise"), 0o644))
	assert.ErrorContains(t, p.Play(broken), "play a sound")
	assert.Nil(t, p.device, "nothing was to be heard")
}
