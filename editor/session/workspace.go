package session

import (
	"context"
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	// recentLimit is how many projects a Workspace remembers.
	recentLimit = 10
	// enginePath is what the main package of every game imports.
	enginePath = "github.com/fredrikkvalvik/gomeng/engine"
)

// Games returns what builds and starts the game in a directory, or says why it is not a game.
// It is FromSource, except in tests.
type Games func(dir string, log *Log) (Launcher, error)

// Workspace has the project that is open, and remembers the ones before.
type Workspace struct {
	recentFile string // has the recent directories
	placeFile  string // has the directory that the last new game went in
	games      Games
	out        Output

	settings sync.Mutex // held while using codeFile
	codeFile string     // has the command that opens code

	mu      sync.Mutex // held while opening and closing
	session *Session   // nil if no project is open
	replace func()     // stops the output of session
	recent  []string   // directories, the last one first
}

// NewGame makes a new game in a directory. It is project.New, except in tests.
type NewGame func(ctx context.Context, dir, title string) error

// NewWorkspace returns a workspace without an open project. It stores
// what it remembers in dir. Every session it opens uses out.
func NewWorkspace(dir string, games Games, out Output) *Workspace {
	recent := filepath.Join(dir, "recent")
	return &Workspace{recentFile: recent, placeFile: filepath.Join(dir, "new-games"), codeFile: filepath.Join(dir, "code-command"), games: games, out: out, recent: readAs[[]string](recent)}
}

// NewGamesIn returns the directory that the last new game went in, or that of the user.
func (w *Workspace) NewGamesIn() string {
	if place, err := os.ReadFile(w.placeFile); err == nil {
		if info, err := os.Stat(string(place)); err == nil && info.IsDir() {
			return string(place)
		}
	}
	home, _ := os.UserHomeDir() // without one, the user has to choose
	return home
}

// Create makes a new game in a directory of its own in parent, with newGame. It does not open it.
func (w *Workspace) Create(newGame NewGame, parent, title string) (dir string, err error) {
	dir = filepath.Join(parent, project.FolderName(title))
	if err := newGame(context.Background(), dir, title); err != nil {
		return "", err
	}
	w.rememberPlace(parent)
	return dir, nil
}

func (w *Workspace) rememberPlace(parent string) {
	err := os.MkdirAll(filepath.Dir(w.placeFile), 0o755)
	if err == nil {
		err = os.WriteFile(w.placeFile, []byte(parent), 0o644)
	}
	if err != nil {
		slog.Warn("place of new games not saved", "error", err) // the game is there all the same
	}
}

// Open closes the open project and opens the game in dir. Unsaved edits are
// lost. If dir is not a game, everything stays as it was.
func (w *Workspace) Open(dir string) (*Session, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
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
	w.session = Start(game, dir, out)
	w.remember(dir)
	return w.session, nil
}

// Recent returns the directories of the last projects, the newest first.
func (w *Workspace) Recent() []string {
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

func (w *Workspace) remember(dir string) {
	w.recent = slices.DeleteFunc(w.recent, func(other string) bool { return other == dir })
	w.recent = slices.Insert(w.recent, 0, dir)
	w.recent = w.recent[:min(len(w.recent), recentLimit)]
	if err := writeAs(w.recentFile, w.recent); err != nil {
		slog.Warn("recent projects not saved", "error", err) // the project is open all the same
	}
}

// checkGame says why dir is not a game, if it is not. Code that does not
// compile is fine: the session shows what is wrong with it.
func checkGame(dir string) error {
	if info, err := os.Stat(dir); err != nil {
		return fmt.Errorf("open project: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("open project: %s is not a folder", dir)
	}
	list := exec.Command("go", "list", "-e", "-tags", "dev", "-f", `{{.Name}}{{range .Imports}} {{.}}{{end}}`, ".")
	list.Dir = dir
	out, err := list.Output()
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("open project: %w", err)
	}
	words := strings.Fields(string(out))
	if len(words) == 0 || words[0] != "main" || !slices.Contains(words, enginePath) {
		return fmt.Errorf("%s is not a Gomeng game: it needs a main.go that imports %s", dir, enginePath)
	}
	return nil
}

// readAs reads something that writeAs has written. What cannot be read is as if it had never
// been there.
func readAs[T any](path string) (what T) {
	file, err := os.Open(path)
	if err == nil {
		defer file.Close()
		err = gob.NewDecoder(file).Decode(&what)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("what the editor remembers not read", "file", path, "error", err)
	}
	return what
}

func writeAs[T any](path string, what T) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(gob.NewEncoder(file).Encode(what), file.Close())
}
