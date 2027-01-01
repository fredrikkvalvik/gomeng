package session

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/filewatch"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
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
	// Folders returns where the code of packages is, by their import paths.
	Folders(ctx context.Context, packages []string) (map[string]paths.OnDisk, error)
	// Clean removes what Build made.
	Clean()
}

// FromSource returns what builds the game in a directory with the Go tools, or says why it is
// not a game.
func FromSource(dir paths.OnDisk, log *Log) (Launcher, error) {
	if err := project.Is(dir); err != nil {
		return nil, fmt.Errorf("open project: %w", err)
	}
	return &sourceDir{dir: dir, log: log}, nil
}

// sourceDir is a game's source directory.
type sourceDir struct {
	dir    paths.OnDisk
	log    *Log         // for what the game prints
	output paths.OnDisk // the directory for binaries, from newBuildDir
	builds int
	binary paths.OnDisk   // the last build that worked
	code   []paths.OnDisk // the directories with compiled code
}

func (p *sourceDir) Export(ctx context.Context) error {
	_, err := project.Export(ctx, p.dir, project.Targets()...)
	return err
}

func (p *sourceDir) Folders(ctx context.Context, packages []string) (map[string]paths.OnDisk, error) {
	return project.Folders(ctx, p.dir, packages)
}

func (p *sourceDir) Build(ctx context.Context) (changed func(context.Context) bool, err error) {
	changed = p.watch(ctx).Wait
	if !p.output.IsSet() {
		if p.output, err = newBuildDir(); err != nil {
			return changed, fmt.Errorf("build the game: %w", err)
		}
	}
	// The old binary may be running, so the new one gets a name of its own.
	p.builds++
	if err := project.Fits(ctx, p.dir); err != nil {
		return changed, err
	}
	binary, err := project.Build(ctx, p.dir, p.output.Join(paths.NewOnDisk(fmt.Sprintf("game-%d", p.builds))))
	if err != nil {
		return changed, fmt.Errorf("the game does not build: %w", err)
	}
	if p.binary.IsSet() {
		os.Remove(string(p.binary)) // a running one keeps working; if not, Clean gets it
	}
	p.binary = binary
	return changed, nil
}

// watch starts from what the compiled code looks like now. That is the code of the
// game and of modules it replaces with a local copy, but not the scripts and what
// they import from the game: those the game reloads itself, unless compiled packages need
// them too.
func (p *sourceDir) watch(ctx context.Context) *codeWatcher {
	const local = `{{with .Module}}{{if or .Main .Replace}}{{$.Dir}}{{end}}{{end}}`
	list := exec.CommandContext(ctx, "go", "list", "-e", "-deps", "-tags", "dev", "-f", local, ".")
	list.Dir = string(p.dir)
	out, err := list.Output()
	scripts := filewatch.CodeOf(ctx, p.dir)
	slices.Sort(scripts.Compiled)
	w := &codeWatcher{dir: p.dir, built: scripts.Compiled, scripts: watchCode(scripts.Interpreted)}
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		if p.code == nil {
			p.code = []paths.OnDisk{p.dir}
		}
		w.code = watchCode(p.code) // the build says what is wrong
		return w
	}
	// Packages from elsewhere give empty lines.
	dirs := strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' })
	p.code = nil
	for _, line := range dirs {
		dir := paths.NewOnDisk(line)
		if !slices.Contains(scripts.Interpreted, dir) || slices.Contains(scripts.CompiledDirs, dir) {
			p.code = append(p.code, dir)
		}
	}
	w.code = watchCode(p.code)
	return w
}

// watchCode watches code that needs a build when it changes. That takes seconds, so the watcher
// can be slow, and a game can have hundreds of such files.
func watchCode(dirs []paths.OnDisk) *filewatch.Watcher {
	return filewatch.New(".go", dirs...).Every(500 * time.Millisecond)
}

// codeWatcher notices when a game has to be built again.
type codeWatcher struct {
	dir     paths.OnDisk       // of the game
	code    *filewatch.Watcher // what is compiled
	scripts *filewatch.Watcher
	built   []string // the compiled packages that are in the build, sorted
}

// Wait blocks until compiled code changes, or the scripts use other compiled packages. It
// returns false if ctx ends first.
func (w *codeWatcher) Wait(ctx context.Context) bool {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	changed := make(chan bool, 2)
	go func() { changed <- w.code.Wait(ctx) }()
	go func() { changed <- w.needsOthers(ctx) }()
	first := <-changed
	cancel()
	<-changed // so that Wait can be called again
	return first
}

// needsOthers waits until the scripts use other compiled packages than those in the build. What
// a package brings is there as long as it is in the build, also if nobody uses it any more.
func (w *codeWatcher) needsOthers(ctx context.Context) bool {
	for w.scripts.Wait(ctx) {
		now := filewatch.CodeOf(ctx, w.dir)
		if ctx.Err() != nil {
			return false
		}
		w.scripts = watchCode(now.Interpreted)
		slices.Sort(now.Compiled)
		if !slices.Equal(now.Compiled, w.built) {
			return true
		}
	}
	return false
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
	cmd := exec.CommandContext(ctx, string(p.binary))
	cmd.Dir = string(p.dir)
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
	if p.output.IsSet() {
		os.RemoveAll(string(p.output))
	}
}
