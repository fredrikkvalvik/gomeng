package player

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The sounds themselves are for people to hear.
func TestWhatCannotBePlayed(t *testing.T) {
	var p Player
	assert.Empty(t, p.Stop())
	assert.NoError(t, p.Play(""), "that only stops")
	assert.ErrorContains(t, p.Play(filepath.Join(t.TempDir(), "gone.wav")), "play a sound")
	broken := filepath.Join(t.TempDir(), "broken.wav")
	require.NoError(t, os.WriteFile(broken, []byte("noise"), 0o644))
	assert.ErrorContains(t, p.Play(broken), "play a sound")
	assert.Nil(t, p.device, "nothing was to be heard")
}
