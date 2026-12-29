package ui

import (
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// shared is what there is one of, however many windows the editor has: the open project, and
// what the editor needs from the rest of the program.
type shared struct {
	current atomic.Pointer[controls] // see session

	open           func(dir string) (controls, error)
	recentProjects func() []string
	pickFolder     func() (string, error) // empty if the user has cancelled
	pickPlace      func() (string, error) // the same for where a new game goes
	newGamesIn     func() string          // where the last one went
	makeGame       func(parent, name string) (dir string, err error)
	showFolder     func(dir string) error // outside the editor
	emptyLog       func()
	note           func(text string) // puts a line in the log
	cache          session.Cache
	playSound      func(file string) error // or stop it, if it plays

	switching sync.Mutex // held while a project is opened
	quit      func()
	left      atomic.Bool // the user has decided to close the editor

	noProject  *fluidui.Property[bool]
	hasProject fluidui.Ref[bool]
	recent     *fluidui.Property[[]string] // directories
}

func newShared() *shared {
	s := &shared{noProject: fluidui.NewProperty(true), recent: fluidui.NewProperty([]string(nil))}
	s.hasProject = fluidui.Computed(s.noProject, func(none bool) bool { return !none })
	var none controls = noProject{}
	s.current.Store(&none)
	return s
}

// session is where the window's actions go.
func (s *shared) session() controls { return *s.current.Load() }

// connect makes a project the one that the editor works on.
func (s *shared) connect(c controls) {
	s.current.Store(&c)
	s.noProject.Set(false)
}
