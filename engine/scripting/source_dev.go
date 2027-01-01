//go:build dev

package scripting

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filewatch"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// interpretedSource interprets the scripts of a game and the packages of the
// game that they import, and again each time one of their files changes. Loading happens in the background, so the
// game keeps running meanwhile.
type interpretedSource struct {
	dir     paths.OnDisk // the game's directory, with scripts/ in it
	pkg     string       // import path of the scripts package
	results chan loadResult
	data    chan struct{} // has something when data files have changed
}

type loadResult struct {
	host *Interpreted
	err  error
}

func newSource(dir paths.OnDisk, _ Host) source {
	return &interpretedSource{dir: dir, results: make(chan loadResult, 1), data: make(chan struct{}, 1)}
}

func (s *interpretedSource) load() (Host, error) {
	list := exec.Command("go", "list", "./scripts")
	list.Dir = string(s.dir)
	out, err := list.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("no scripts package in %q (run the game from its own directory): %s", s.dir, out)
	}
	s.pkg = strings.TrimSpace(string(out))

	files := s.files()
	host, err := s.interpret()
	if err != nil {
		return nil, err
	}
	go s.watch(files)
	go s.watchData(filewatch.New(data.Ext, data.Dir.OnDisk(s.dir)))
	return host, nil
}

func (s *interpretedSource) copy() (Host, error) {
	host, err := s.interpret()
	if err != nil {
		return nil, err // not host, which would be a Host that is not nil
	}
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

// files watches everything that is interpreted, from how it is now.
func (s *interpretedSource) files() *filewatch.Watcher {
	return filewatch.New(".go", filewatch.CodeOf(context.Background(), s.dir).Interpreted...)
}

// watch reloads after every change, for as long as the game runs.
func (s *interpretedSource) watch(files *filewatch.Watcher) {
	for files.Wait(context.Background()) {
		files = s.files() // the scripts may import something else now
		host, err := s.interpret()
		s.results <- loadResult{host, err}
	}
}

func (s *interpretedSource) dataChanged() bool {
	select {
	case <-s.data:
		return true
	default:
		return false
	}
}

func (s *interpretedSource) watchData(files *filewatch.Watcher) {
	for files.Wait(context.Background()) {
		select {
		case s.data <- struct{}{}:
		default: // the last change has not been picked up yet
		}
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
	build.Dir = string(s.dir)
	if out, buildErr := build.CombinedOutput(); buildErr != nil {
		return nil, fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil, err
}
