package session

import (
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

	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	// recentLimit is how many projects a Workspace remembers.
	recentLimit = 10
	// enginePath is what the main package of every game imports.
	enginePath = "github.com/fredrikkvalvik/gomeng/engine"
)

// Workspace has the project that is open, and remembers the ones before.
type Workspace struct {
	recentFile string
	out        Output

	mu      sync.Mutex // held while opening and closing
	session *Session   // nil if no project is open
	replace func()     // stops the output of session
	recent  []string   // directories, the last one first
}

// NewWorkspace returns a workspace without an open project. It stores the
// recent ones in recentFile. Every session it opens uses out.
func NewWorkspace(recentFile string, out Output) *Workspace {
	return &Workspace{recentFile: recentFile, out: out, recent: readRecent(recentFile)}
}

// Open closes the open project and opens the game in dir. Unsaved edits are
// lost. If dir is not a game, everything stays as it was.
func (w *Workspace) Open(dir string) (*Session, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
	if err := checkGame(dir); err != nil {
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
	w.session = Start(dir, out)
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
	if err := writeRecent(w.recentFile, w.recent); err != nil {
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

func readRecent(path string) (recent []string) {
	file, err := os.Open(path)
	if err == nil {
		defer file.Close()
		err = gob.NewDecoder(file).Decode(&recent)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("recent projects not read", "error", err)
	}
	return recent
}

func writeRecent(path string, recent []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(gob.NewEncoder(file).Encode(recent), file.Close())
}
