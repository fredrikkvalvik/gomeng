//go:build !dev

package engine

import (
	"log"
	"log/slog"
	"os"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestLogFile(t *testing.T) {
	dir := paths.OnDisk(t.TempDir()).Join("mygame")
	t.Cleanup(func() {
		log.SetOutput(os.Stderr)
		assert.NoError(t, debug.SetCrashOutput(nil, debug.CrashOptions{}))
	})
	read := func(name paths.OnDisk) string {
		file, err := os.ReadFile(string(dir.Join(name)))
		require.NoError(t, err)
		return string(file)
	}
	require.NoError(t, keepLog(dir, api.GameSettings{Title: "Mine", Version: 3}))
	slog.Warn("one")
	assert.Regexp(t, `(?s)^Mine, version 3, code .*WARN one`, read("log.txt"))
	require.NoError(t, keepLog(dir, api.GameSettings{Title: "Mine", Version: 4}))
	slog.Warn("two")
	assert.NotContains(t, read("log.txt"), "one")
	assert.Contains(t, read("log.txt"), "two")
	assert.Contains(t, read("log-before.txt"), "one")

	require.NoError(t, keepLog("", api.GameSettings{}), "a game without an ID has no place for it")
}
