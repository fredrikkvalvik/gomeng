package filewatch

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFiles(t *testing.T) {
	t.Parallel()
	a, b := filepath.Join(t.TempDir(), "a.png"), filepath.Join(t.TempDir(), "b.png")
	write := func(path, text string) {
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	write(a, "a")
	longAgo := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(a, longAgo, longAgo))
	f := NewFiles()
	assert.Nil(t, f.Changed(slices.Values([]string{a})), "it is not time yet")
	// polls returns what each of some polls finds, without waiting for them.
	polls := func(times int) (found [][]string) {
		for range times {
			f.polled = f.polled.Add(-pollInterval)
			found = append(found, f.Changed(slices.Values([]string{a, b})))
		}
		return found
	}
	assert.Equal(t, [][]string{nil, nil}, polls(2), "nothing has happened")

	write(a, "longer")
	assert.Equal(t, [][]string{nil, {a}, nil}, polls(3), "once it is still")
	write(b, "new")
	assert.Equal(t, [][]string{nil, {b}, nil}, polls(3))
	require.NoError(t, os.Remove(b))
	assert.Equal(t, [][]string{nil, {b}, nil}, polls(3))
}

// A file can change after a game has read it and before the first poll.
func TestFilesThatChangeEarly(t *testing.T) {
	t.Parallel()
	a := filepath.Join(t.TempDir(), "a.png")
	f := NewFiles()
	f.polled = f.polled.Add(-time.Minute)
	require.NoError(t, os.WriteFile(a, []byte("a"), 0o644))
	assert.Equal(t, []string{a}, f.Changed(slices.Values([]string{a})))
}
