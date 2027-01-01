package filewatch

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	const a, b paths.InGame = "a.png", "b.png"
	write := func(path paths.InGame, text string) {
		require.NoError(t, os.WriteFile(string(path), []byte(text), 0o644))
	}
	write(a, "a")
	longAgo := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(string(a), longAgo, longAgo))
	f := NewFiles()
	assert.Nil(t, f.Changed(slices.Values([]paths.InGame{a})), "it is not time yet")
	// polls returns what each of some polls finds, without waiting for them.
	polls := func(times int) (found [][]paths.InGame) {
		for range times {
			f.polled = f.polled.Add(-pollInterval)
			found = append(found, f.Changed(slices.Values([]paths.InGame{a, b})))
		}
		return found
	}
	assert.Equal(t, [][]paths.InGame{nil, nil}, polls(2), "nothing has happened")

	write(a, "longer")
	assert.Equal(t, [][]paths.InGame{nil, {a}, nil}, polls(3), "once it is still")
	write(b, "new")
	assert.Equal(t, [][]paths.InGame{nil, {b}, nil}, polls(3))
	require.NoError(t, os.Remove(string(b)))
	assert.Equal(t, [][]paths.InGame{nil, {b}, nil}, polls(3))
}

// A file can change after a game has read it and before the first poll.
func TestFilesThatChangeEarly(t *testing.T) {
	t.Chdir(t.TempDir())
	const a paths.InGame = "a.png"
	f := NewFiles()
	f.polled = f.polled.Add(-time.Minute)
	require.NoError(t, os.WriteFile(string(a), []byte("a"), 0o644))
	assert.Equal(t, []paths.InGame{a}, f.Changed(slices.Values([]paths.InGame{a})))
}
