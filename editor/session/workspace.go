package session

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// recentLimit is how many projects a Workspace remembers.
const recentLimit = 10

// Games returns what builds and starts the game in a directory, or says why it is not a game.
// It is FromSource, except in tests.
type Games func(dir paths.OnDisk, log *Log) (Launcher, error)

// Workspace has the project that is open, and remembers the ones before.
type Workspace struct {
	settings.Folders
	games Games
	known settings.List
	out   Output

	mu      sync.Mutex     // held while opening and closing
	session *Session       // nil if no project is open
	replace func()         // stops the output of session
	recent  []paths.OnDisk // directories, the last one first
}

// NewGame makes a new game in a directory. It is project.New, except in tests.
type NewGame func(ctx context.Context, dir paths.OnDisk, title string) (note string, err error)

// NewWorkspace returns a workspace without an open project, for the user with these folders.
// known has all settings of the editor: what else is in a file is a mistake, which the log says.
// Every session it opens uses out.
func NewWorkspace(of settings.Folders, games Games, known settings.List, out Output) *Workspace {
	return &Workspace{Folders: of, games: games, known: known, out: out, recent: of.RecentGames()}
}

// LastGame returns the directory of the last project that is still there, or nothing.
func LastGame(of settings.Folders) paths.OnDisk {
	for _, dir := range of.RecentGames() {
		if project.Is(dir) == nil {
			return dir
		}
	}
	return paths.Nowhere
}

// NewGamesIn returns the directory that the last new game went in, or that of the user.
func (w *Workspace) NewGamesIn() paths.OnDisk {
	place := w.PlaceOfNewGames()
	if info, err := os.Stat(string(place)); err == nil && info.IsDir() {
		return place
	}
	home, _ := os.UserHomeDir() // without one, the user has to choose
	return paths.NewOnDisk(home)
}

// Create makes a new game in a directory of its own in parent, with newGame. It does not open
// it. The note is what newGame has to say about it.
func (w *Workspace) Create(newGame NewGame, parent paths.OnDisk, title string) (dir paths.OnDisk, note string, err error) {
	dir = parent.Join(paths.NewOnDisk(project.FolderName(title)))
	if note, err = newGame(context.Background(), dir, title); err != nil {
		return paths.Nowhere, "", err
	}
	w.rememberPlace(parent)
	return dir, note, nil
}

func (w *Workspace) rememberPlace(parent paths.OnDisk) {
	if err := w.KeepPlaceOfNewGames(parent); err != nil {
		slog.Warn("place of new games not saved", "error", err) // the game is there all the same
	}
}

// Open closes the open project and opens the game in dir. Unsaved edits are
// lost. If dir is not a game, everything stays as it was.
func (w *Workspace) Open(dir paths.OnDisk) (*Session, error) {
	whole, err := filepath.Abs(string(dir))
	if err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
	dir = paths.NewOnDisk(whole)
	game, err := w.games(dir, w.out.Log)
	if err != nil {
		return nil, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.close()
	var replaced atomic.Bool
	w.replace = func() { replaced.Store(true) }
	out := w.out
	out.Changed = func(v View) {
		if !replaced.Load() {
			w.out.Changed(v)
		}
	}
	out.Pictured = func(p protocol.Picture) {
		if !replaced.Load() {
			w.out.Pictured(p)
		}
	}
	w.out.Log.Clear()
	for _, problem := range w.SettingsOf(dir).Problems(w.known) {
		problem.File = problem.File.From(dir) // the log has little room
		w.out.Log.warn(problem.Error())
	}
	w.session = Start(game, dir, out)
	w.remember(dir)
	return w.session, nil
}

// Recent returns the directories of the last projects, the newest first.
func (w *Workspace) Recent() []paths.OnDisk {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.recent)
}

// Close closes the open project, if there is one.
func (w *Workspace) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.close()
}

func (w *Workspace) close() {
	if w.session != nil {
		w.replace()
		w.session.Close()
		w.session = nil
	}
}

func (w *Workspace) remember(dir paths.OnDisk) {
	w.recent = slices.DeleteFunc(w.recent, func(other paths.OnDisk) bool { return other == dir })
	w.recent = slices.Insert(w.recent, 0, dir)
	w.recent = w.recent[:min(len(w.recent), recentLimit)]
	if err := w.KeepRecentGames(w.recent); err != nil {
		slog.Warn("recent projects not saved", "error", err) // the project is open all the same
	}
}
