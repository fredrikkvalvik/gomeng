package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/filewatch"
	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// Launcher builds and starts a game. Tests have one without a process.
type Launcher interface {
	// Build compiles the code as it is now. Even if it fails, changed waits
	// until the code differs from what this build began with. It returns false
	// if its context ends first.
	Build(ctx context.Context) (changed func(context.Context) bool, err error)
	// Start runs the last build that worked until it ends or ctx is done. The game
	// connects at most once, and gives its result once when it ends.
	Start(ctx context.Context) (connected <-chan net.Conn, exited <-chan error, err error)
	// Export makes releases of the game from the files on disk, in the folder project.Dir.
	Export(ctx context.Context) error
	// Clean removes what Build made.
	Clean()
}

// FromSource returns what builds the game in a directory with the Go tools, or says why it is
// not a game.
func FromSource(dir string, log *Log) (Launcher, error) {
	if err := checkGame(dir); err != nil {
		return nil, err
	}
	return &sourceDir{dir: dir, log: log}, nil
}

// sourceDir is a game's source directory.
type sourceDir struct {
	dir    string
	log    *Log   // for what the game prints
	output string // a temporary directory for binaries
	builds int
	binary string   // the last build that worked
	code   []string // the directories with compiled code
}

func (p *sourceDir) Export(ctx context.Context) error {
	_, err := project.Export(ctx, p.dir, project.Targets()...)
	return err
}

func (p *sourceDir) Build(ctx context.Context) (changed func(context.Context) bool, err error) {
	changed = p.watch(ctx).Wait
	if p.output == "" {
		output, err := os.MkdirTemp("", "gomeng-editor-")
		if err != nil {
			return changed, fmt.Errorf("build the game: %w", err)
		}
		p.output = output
	}
	// The old binary may be running, so the new one gets a name of its own.
	p.builds++
	binary := filepath.Join(p.output, fmt.Sprintf("game-%d", p.builds))
	cmd := exec.CommandContext(ctx, "go", "build", "-tags", "dev", "-o", binary, ".")
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0") // a game needs no C compiler, but the editor may run with one
	if out, err := cmd.CombinedOutput(); err != nil {
		if out = bytes.TrimSpace(out); len(out) > 0 {
			err = errors.New(string(out)) // the compiler says more than the exit status
		}
		return changed, fmt.Errorf("the game does not build: %w", err)
	}
	if p.binary != "" {
		os.Remove(p.binary) // a running one keeps working; if not, Clean gets it
	}
	p.binary = binary
	return changed, nil
}

// watch starts from what the compiled code looks like now. That is the code of the
// game and of modules it replaces with a local copy, but not the scripts and what
// they import from the game: those the game reloads itself.
func (p *sourceDir) watch(ctx context.Context) *filewatch.Watcher {
	const local = `{{with .Module}}{{if or .Main .Replace}}{{$.Dir}}{{end}}{{end}}`
	list := exec.CommandContext(ctx, "go", "list", "-e", "-deps", "-tags", "dev", "-f", local, ".")
	list.Dir = p.dir
	out, err := list.Output()
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		if p.code == nil {
			p.code = []string{p.dir}
		}
		return filewatch.New(".go", p.code...) // the build says what is wrong
	}
	// Packages from elsewhere give empty lines.
	interpreted := filewatch.ScriptDirs(ctx, p.dir)
	dirs := strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' })
	p.code = nil
	for _, dir := range dirs {
		if !slices.Contains(interpreted, dir) {
			p.code = append(p.code, dir)
		}
	}
	return filewatch.New(".go", p.code...)
}

// listen waits for a game to connect, until ctx is done.
func listen(ctx context.Context) (address string, connected <-chan net.Conn, err error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, fmt.Errorf("listen for the game: %w", err)
	}
	context.AfterFunc(ctx, func() { listener.Close() })
	accepted := make(chan net.Conn, 1)
	go func() {
		defer listener.Close() // one game, one connection
		if conn, err := listener.Accept(); err == nil {
			accepted <- conn
		}
	}()
	return listener.Addr().String(), accepted, nil
}

func (p *sourceDir) Start(ctx context.Context) (<-chan net.Conn, <-chan error, error) {
	address, connected, err := listen(ctx)
	if err != nil {
		return nil, nil, err
	}
	cmd := exec.CommandContext(ctx, p.binary)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), protocol.AddressEnv+"="+address)
	printed, complained := p.log.output(slog.LevelInfo, os.Stdout), p.log.output(slog.LevelWarn, os.Stderr)
	cmd.Stdout, cmd.Stderr = printed, complained
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("start the game: %w", err)
	}
	exited := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		printed.flush()
		complained.flush()
		exited <- err
	}()
	return connected, exited, nil
}

func (p *sourceDir) Clean() {
	if p.output != "" {
		os.RemoveAll(p.output)
	}
}
