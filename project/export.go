package project

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Dir is where releases go, in the game's folder.
const Dir paths.InGame = "build"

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

// ProblemsError means that a game has problems, so there can be no release.
type ProblemsError []Problem

func (e ProblemsError) Error() string {
	lines := []string{"the game has problems:"}
	for _, p := range e {
		lines = append(lines, p.String())
	}
	return strings.Join(lines, "\n")
}

// Export checks the game in a folder and makes a release for each target, which is a
// single file. It returns their paths. The old ones stay until all new ones are made.
func Export(ctx context.Context, dir paths.OnDisk, targets ...Target) ([]paths.OnDisk, error) {
	dir, err := realDir(dir)
	if err != nil {
		return nil, err
	}
	// The code that gives the game its files is this program's, and calls the game's engine.
	if err := Fits(ctx, dir); err != nil {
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
	work := paths.NewOnDisk(temporary)
	overlay, err := pack(dir, work)
	if err != nil {
		return nil, err
	}
	type release struct{ made, path paths.OnDisk }
	var releases []release
	for _, t := range targets {
		name := dir.Base()
		if t.OS == "windows" {
			name += windowsEnding
		}
		// The folders tell two kinds of processors apart only if there are two.
		folder := paths.NewOnDisk(t.OS)
		if slices.ContainsFunc(targets, func(other Target) bool { return other.OS == t.OS && other != t }) {
			folder = paths.NewOnDisk(t.OS + "-" + t.Arch)
		}
		program := folder.Join(name)
		r := release{work.Join(program), Dir.OnDisk(dir).Join(program)}
		if err := buildRelease(ctx, dir, overlay, r.made, t); err != nil {
			return nil, fmt.Errorf("build the game for %s: %w", t, err)
		}
		releases = append(releases, r)
	}
	var made []paths.OnDisk
	for _, r := range releases {
		if err := move(r.made, r.path); err != nil {
			return nil, err
		}
		made = append(made, r.path)
	}
	return made, nil
}

// pack writes code that gives the game its files, and returns a file that tells Go to
// see it in the game's folder, where it is not.
func pack(dir, temporary paths.OnDisk) (overlay paths.OnDisk, err error) {
	files, _, err := filesOf(os.DirFS(string(dir)))
	if err != nil {
		return paths.Nowhere, err
	}
	var code bytes.Buffer
	code.WriteString("package main\n\nimport (\n\t\"embed\"\n\n\t\"github.com/fredrikkvalvik/gomeng/engine\"\n)\n\n")
	for _, file := range files {
		fmt.Fprintf(&code, "//go:embed %s\n", strconv.Quote(string(file)))
	}
	code.WriteString("var gomengFiles embed.FS\n\nfunc init() { engine.Pack(gomengFiles) }\n")
	generated := temporary.Join(packedCode)
	if err := os.WriteFile(string(generated), code.Bytes(), 0o600); err != nil {
		return paths.Nowhere, err
	}
	seen, err := json.Marshal(map[string]map[paths.OnDisk]paths.OnDisk{"Replace": {dir.Join(packedInGame): generated}})
	if err != nil {
		return paths.Nowhere, err
	}
	overlay = temporary.Join(overlayFile)
	return overlay, os.WriteFile(string(overlay), seen, 0o600)
}

// The files that pack writes, and where Go sees the first one.
const packedCode, overlayFile, packedInGame paths.OnDisk = "packed.go", "overlay.json", "gomeng_packed.go"

func buildRelease(ctx context.Context, dir, overlay, to paths.OnDisk, t Target) error {
	flags := "-s -w" // without what only a debugger needs
	if t.OS == "windows" {
		flags += " -H=windowsgui" // no terminal behind the game
	}
	cmd := goTool(ctx, dir, "build", "-overlay", string(overlay), "-trimpath", "-ldflags", flags, "-o", string(to), ".")
	cmd.Env = append(cmd.Env, "GOOS="+t.OS, "GOARCH="+t.Arch)
	_, err := cmd.Output()
	return explain(err)
}

// move puts a release in its place. The temporary folder can be on another disk, so it
// is copied next to that first.
func move(from, to paths.OnDisk) error {
	if err := os.MkdirAll(string(to.Folder()), 0o755); err != nil {
		return err
	}
	program, err := os.ReadFile(string(from))
	if err != nil {
		return err
	}
	fresh := string(to) + ".new"
	if err := os.WriteFile(fresh, program, 0o755); err != nil {
		return err
	}
	return os.Rename(fresh, string(to))
}
