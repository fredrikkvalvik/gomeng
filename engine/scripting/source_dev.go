//go:build dev

package scripting

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const pollInterval = 100 * time.Millisecond

// interpretedSource interprets the scripts directory of a game, and again
// each time a file in it changes. Loading happens in the background, so the
// game keeps running meanwhile.
type interpretedSource struct {
	dir     string // the game's directory, with scripts/ in it
	pkg     string // import path of the scripts package
	results chan loadResult
}

type loadResult struct {
	host *Interpreted
	err  error
}

func newSource(dir string, _ Host) source {
	return &interpretedSource{dir: dir, results: make(chan loadResult, 1)}
}

func (s *interpretedSource) load() (Host, error) {
	list := exec.Command("go", "list", "./scripts")
	list.Dir = s.dir
	out, err := list.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("no scripts package in %q (run the game from its own directory): %s", s.dir, out)
	}
	s.pkg = strings.TrimSpace(string(out))

	seen := s.stamp()
	host, err := s.interpret()
	if err != nil {
		return nil, err
	}
	go s.watch(seen)
	return host, nil
}

func (s *interpretedSource) poll() (Host, error) {
	select {
	case r := <-s.results:
		if r.err != nil {
			return nil, r.err
		}
		return r.host, nil
	default:
		return nil, nil
	}
}

// watch reloads after a change, once the files have been still for one
// interval: editors often write a file several times per save.
func (s *interpretedSource) watch(loaded string) {
	previous := loaded
	for {
		time.Sleep(pollInterval)
		now := s.stamp()
		if now != loaded && now == previous {
			host, err := s.interpret()
			s.results <- loadResult{host, err}
			loaded = now
		}
		previous = now
	}
}

// interpret loads the scripts as they are now. If they do not compile, the
// error holds the compiler's messages, which are better than the interpreter's.
func (s *interpretedSource) interpret() (*Interpreted, error) {
	host, err := Load(s.dir, s.pkg)
	if err == nil {
		return host, nil
	}
	build := exec.Command("go", "build", s.pkg)
	build.Dir = s.dir
	if out, buildErr := build.CombinedOutput(); buildErr != nil {
		return nil, fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil, err
}

// stamp changes whenever a script file is added, removed or written.
func (s *interpretedSource) stamp() string {
	files, _ := filepath.Glob(filepath.Join(s.dir, "scripts", "*.go"))
	var b strings.Builder
	for _, f := range files {
		if info, err := os.Stat(f); err == nil {
			fmt.Fprintln(&b, f, info.Size(), info.ModTime().UnixNano())
		}
	}
	return b.String()
}
