package filewatch

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestWait(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, text string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
	}
	changed := func(w *Watcher, limit time.Duration) bool {
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		return w.Wait(ctx)
	}
	write("a.go", "a")
	w := New(".go", paths.OnDisk(dir))
	write("a.go", "longer")
	assert.True(t, changed(w, 5*time.Second), "a change right after New")

	write("a_test.go", "test")
	write("notes.txt", "text")
	assert.False(t, changed(w, 5*pollInterval/2), "only code counts")

	w.Every(3 * pollInterval)
	write("a.go", "longer still")
	assert.False(t, changed(w, 2*pollInterval), "it has not looked yet")
	assert.True(t, changed(w, 5*time.Second))
}
