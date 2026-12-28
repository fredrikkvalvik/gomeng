package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// Dir is where releases go, in the game's folder.
const Dir = "build"

// Target is a kind of computer to make a release for.
type Target struct{ OS, Arch string }

func (t Target) String() string {
	name := map[string]string{"linux": "Linux", "windows": "Windows", "darwin": "macOS"}[t.OS]
	if t.Arch != "amd64" {
		name += " (" + t.Arch + ")"
	}
	return name
}

// Targets are the ones that releases are made for: those of players, and the computer
// this runs on, to try the game there.
func Targets() []Target {
	all := []Target{{"linux", "amd64"}, {"windows", "amd64"}}
	if here := (Target{runtime.GOOS, runtime.GOARCH}); !slices.Contains(all, here) {
		all = append(all, here)
	}
	return all
}

// ProblemsError means that a game has problems, so there is no release.
type ProblemsError []Problem

func (e ProblemsError) Error() string {
	lines := []string{"the game is not exported:"}
	for _, p := range e {
		lines = append(lines, p.String())
	}
	return strings.Join(lines, "\n")
}

// Export checks the game in a folder and makes a release for each target, which is a
// single file. It returns their paths. The old ones stay until all new ones are made.
func Export(ctx context.Context, dir string, targets ...Target) ([]string, error) {
	dir, err := realDir(dir)
	if err != nil {
		return nil, err
	}
	problems, err := Check(ctx, dir)
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		return nil, ProblemsError(problems)
	}
	temporary, err := os.MkdirTemp("", "gomeng-export-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temporary)
	overlay, err := pack(dir, temporary)
	if err != nil {
		return nil, err
	}
	type release struct{ made, path string }
	var releases []release
	for _, t := range targets {
		name := filepath.Base(dir)
		if t.OS == "windows" {
			name += ".exe"
		}
		// The folders tell two kinds of processors apart only if there are two.
		folder := t.OS
		if slices.ContainsFunc(targets, func(other Target) bool { return other.OS == t.OS && other != t }) {
			folder += "-" + t.Arch
		}
		r := release{filepath.Join(temporary, folder, name), filepath.Join(dir, Dir, folder, name)}
		if err := build(ctx, dir, overlay, r.made, t); err != nil {
			return nil, fmt.Errorf("build the game for %s: %w", t, err)
		}
		releases = append(releases, r)
	}
	var paths []string
	for _, r := range releases {
		if err := move(r.made, r.path); err != nil {
			return nil, err
		}
		paths = append(paths, r.path)
	}
	return paths, nil
}

// pack writes code that gives the game its files, and returns a file that tells Go to
// see it in the game's folder, where it is not.
func pack(dir, temporary string) (overlay string, err error) {
	files, _, err := filesOf(os.DirFS(dir))
	if err != nil {
		return "", err
	}
	var code bytes.Buffer
	code.WriteString("package main\n\nimport (\n\t\"embed\"\n\n\t\"github.com/fredrikkvalvik/gomeng/engine\"\n)\n\n")
	for _, file := range files {
		fmt.Fprintf(&code, "//go:embed %s\n", strconv.Quote(file))
	}
	code.WriteString("var gomengFiles embed.FS\n\nfunc init() { engine.Pack(gomengFiles) }\n")
	generated := filepath.Join(temporary, "packed.go")
	if err := os.WriteFile(generated, code.Bytes(), 0o600); err != nil {
		return "", err
	}
	seen, err := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(dir, "gomeng_packed.go"): generated}})
	if err != nil {
		return "", err
	}
	overlay = filepath.Join(temporary, "overlay.json")
	return overlay, os.WriteFile(overlay, seen, 0o600)
}

func build(ctx context.Context, dir, overlay, to string, t Target) error {
	flags := "-s -w" // without what only a debugger needs
	if t.OS == "windows" {
		flags += " -H=windowsgui" // no terminal behind the game
	}
	cmd := exec.CommandContext(ctx, "go", "build", "-overlay", overlay, "-trimpath", "-ldflags", flags, "-o", to, ".")
	cmd.Dir = dir
	// Nothing in the engine needs a C compiler, and there is seldom one for another system.
	cmd.Env = append(os.Environ(), "GOOS="+t.OS, "GOARCH="+t.Arch, "CGO_ENABLED=0")
	_, err := cmd.Output()
	return explain(err)
}

// explain returns what a program has written about its error, which says more than the
// exit status.
func explain(err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if said := bytes.TrimSpace(exit.Stderr); len(said) > 0 {
			return errors.New(string(said))
		}
	}
	return err
}

// move puts a release in its place. The temporary folder can be on another disk, so it
// is copied next to that first.
func move(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	program, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	fresh := to + ".new"
	if err := os.WriteFile(fresh, program, 0o755); err != nil {
		return err
	}
	return os.Rename(fresh, to)
}
