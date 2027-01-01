package session

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Cache is the directory with what Gomeng can make again. All editors of the user share it.
type Cache struct{ Dir paths.OnDisk }

// UserCache returns the cache in the user's cache directory.
func UserCache() (Cache, error) {
	dir, err := os.UserCacheDir()
	return Cache{paths.NewOnDisk(dir).Join(settings.UserFolder)}, err
}

const buildsFolder paths.OnDisk = "builds"

func (c Cache) builds() paths.OnDisk { return c.Dir.Join(buildsFolder) }

// Size returns how many bytes Clear would free.
func (c Cache) Size() (bytes int64, err error) {
	unused, err := c.unused()
	for _, path := range unused {
		size, problem := sizeOf(path)
		bytes, err = bytes+size, errors.Join(err, problem)
	}
	return bytes, err
}

// Clear removes everything but the builds of editors that run, and returns how many bytes that
// has freed. It goes on after a problem.
func (c Cache) Clear() (freed int64, err error) {
	unused, err := c.unused()
	for _, path := range unused {
		size, problem := sizeOf(path)
		if problem == nil {
			problem = os.RemoveAll(string(path))
		}
		if problem == nil {
			freed += size
		}
		err = errors.Join(err, problem)
	}
	return freed, err
}

// unused returns the paths of what no running editor needs.
func (c Cache) unused() (all []paths.OnDisk, err error) {
	// On Windows, what the editor remembers is in the same folder.
	needed := append(settings.Folders{State: c.Dir}.Remembered(), c.builds())
	for _, dir := range []paths.OnDisk{c.Dir, c.builds()} {
		entries, err := os.ReadDir(string(dir))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		for _, e := range entries {
			path := dir.Join(paths.NewOnDisk(e.Name()))
			if pid, ok := editorOf(e.Name()); slices.Contains(needed, path) || dir == c.builds() && ok && isRunning(pid) {
				continue
			}
			all = append(all, path)
		}
	}
	return all, nil
}

func sizeOf(path paths.OnDisk) (bytes int64, err error) {
	err = filepath.WalkDir(string(path), func(_ string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		info, err := e.Info()
		if err == nil {
			bytes += info.Size()
		}
		return err
	})
	return bytes, err
}

// newBuildDir makes a directory for the binaries of a game, in the user's cache directory.
func newBuildDir() (paths.OnDisk, error) {
	cache, err := UserCache()
	if err != nil {
		return paths.Nowhere, err
	}
	builds := cache.builds()
	if err := os.MkdirAll(string(builds), 0o755); err != nil {
		return paths.Nowhere, err
	}
	if err := removeOldBuilds(builds); err != nil {
		slog.Warn("old builds of games stay in the cache", "error", err)
	}
	dir, err := os.MkdirTemp(string(builds), fmt.Sprintf("%d-", os.Getpid()))
	return paths.NewOnDisk(dir), err
}

// removeOldBuilds removes what editors have left behind that no longer run: one that
// crashes cannot do it itself. The name of each directory begins with the ID of its process.
func removeOldBuilds(builds paths.OnDisk) error {
	entries, err := os.ReadDir(string(builds))
	if err != nil {
		return err
	}
	for _, e := range entries {
		if pid, ok := editorOf(e.Name()); !ok || isRunning(pid) {
			continue
		}
		if err := os.RemoveAll(filepath.Join(string(builds), e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// editorOf returns the process that has made a directory with builds.
func editorOf(name string) (pid int, ok bool) {
	id, _, _ := strings.Cut(name, "-")
	pid, err := strconv.Atoi(id)
	return pid, err == nil && pid > 0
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
