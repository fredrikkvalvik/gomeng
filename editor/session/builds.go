package session

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// newBuildDir makes a directory for the binaries of a game, in the user's cache directory.
func newBuildDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	builds := filepath.Join(cache, "gomeng", "builds")
	if err := os.MkdirAll(builds, 0o755); err != nil {
		return "", err
	}
	if err := removeOldBuilds(builds); err != nil {
		slog.Warn("old builds of games stay in the cache", "error", err)
	}
	return os.MkdirTemp(builds, fmt.Sprintf("%d-", os.Getpid()))
}

// removeOldBuilds removes what editors have left behind that no longer run: one that
// crashes cannot do it itself. The name of each directory begins with the ID of its process.
func removeOldBuilds(builds string) error {
	entries, err := os.ReadDir(builds)
	if err != nil {
		return err
	}
	for _, e := range entries {
		id, _, _ := strings.Cut(e.Name(), "-")
		if pid, err := strconv.Atoi(id); err != nil || pid <= 0 || isRunning(pid) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(builds, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func isRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	defer process.Release()
	// Only Windows has looked for the process by now. Elsewhere, the signal 0 does.
	return runtime.GOOS == "windows" || process.Signal(syscall.Signal(0)) == nil
}
