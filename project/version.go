package project

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"golang.org/x/mod/module"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// installCommand gets the newest program.
const installCommand = "go install " + engineModule + "/cmd/gomeng@main"

// Folders in that of the engine.
const protocolDir, exampleDir paths.OnDisk = "protocol", "examples"

// Engine is the one that a game uses.
type Engine struct {
	Version string       // as Go writes it; empty if the game does not get it by a version
	From    string       // where it is instead, usually a folder on this computer
	folder  paths.OnDisk // with its code; empty if that is not on this computer yet
	own     bool         // the game is in the same module, as the examples are
}

func (e Engine) String() string { return cmp.Or(e.Version, "from "+e.From) }

// EngineOf returns the engine of the game in a folder.
func EngineOf(ctx context.Context, dir paths.OnDisk) (Engine, error) {
	out, err := askGo(ctx, dir, "list", "-m", "-json", engineModule)
	var found struct {
		Version string
		Dir     paths.OnDisk
		Main    bool
		Replace *struct{ Path, Version string }
	}
	if err == nil {
		err = json.Unmarshal([]byte(out), &found)
	}
	if err != nil {
		return Engine{}, fmt.Errorf("find the engine of the game: %w", err)
	}
	e := Engine{Version: found.Version, folder: found.Dir, own: found.Main}
	if e.own {
		e.Version, e.From = "", string(e.folder)
	}
	if other := found.Replace; other != nil {
		e.Version, e.From = "", cmp.Or(string(found.Dir), other.Path)
		if other.Version != "" {
			e.From = other.Path + " " + other.Version
		}
	}
	return e, nil
}

// protocolOf returns the version of the messages that an engine speaks. It reads the code,
// so the game need not be built. The answer is 0 for an engine that does not say it.
func protocolOf(ctx context.Context, dir paths.OnDisk, e Engine) (int, error) {
	folder := e.folder.Join(protocolDir)
	if !e.folder.IsSet() {
		said, err := askGo(ctx, dir, "list", "-f", "{{.Dir}}", engineModule+"/protocol") // which gets it
		if err != nil {
			return 0, fmt.Errorf("get the engine of the game: %w", err)
		}
		folder = paths.NewOnDisk(said)
	}
	files, err := filepath.Glob(filepath.Join(string(folder), "*.go"))
	if err != nil {
		return 0, err
	}
	for _, file := range files {
		code, _ := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if code == nil {
			continue
		}
		for _, d := range code.Decls {
			if version := versionIn(d); version != 0 {
				return version, nil
			}
		}
	}
	return 0, nil
}

// versionIn returns the value of the constant Version, if this declares it.
func versionIn(d ast.Decl) int {
	constants, ok := d.(*ast.GenDecl)
	if !ok || constants.Tok != token.CONST {
		return 0
	}
	for _, s := range constants.Specs {
		c := s.(*ast.ValueSpec)
		if len(c.Values) != 1 || c.Names[0].Name != "Version" {
			continue
		}
		if number, ok := c.Values[0].(*ast.BasicLit); ok {
			version, _ := strconv.Atoi(number.Value)
			return version
		}
	}
	return 0
}

// Fits says what to do if the engine of the game in a folder and this program do not
// understand each other, or if the game is still made for an older engine.
func Fits(ctx context.Context, dir paths.OnDisk) error {
	e, err := EngineOf(ctx, dir)
	if err != nil {
		return err
	}
	has, err := protocolOf(ctx, dir, e)
	switch {
	case err != nil || has == 0: // one that does not say it does so when it runs
		return err
	case has != protocol.Version:
		return misfit(dir.Base(), e, has)
	}
	return HasSettings(dir)
}

func misfit(game paths.OnDisk, e Engine, has int) error {
	var todo string
	switch {
	case e.Version == "":
		todo = "mise run install in " + e.From
	case has < protocol.Version:
		todo = "gomeng update"
	default:
		todo = installCommand
	}
	age := "older"
	if has > protocol.Version {
		age = "newer"
	}
	return fmt.Errorf("%s has an engine that is %s than this gomeng. Run: %s", game, age, todo)
}

// changed is what Go adds to the version of a program made from code with changes that are
// in no commit.
const changed = "+dirty"

// Program returns the version of the program that runs, which has the engine of the same
// one. Go knows none for what go run starts.
func Program() string {
	if info, ok := debug.ReadBuildInfo(); ok && strings.HasPrefix(info.Main.Version, "v") {
		return info.Main.Version
	}
	return ""
}

// Short returns a version as people write it: that of a commit is the beginning of its hash.
func Short(version string) string {
	version = strings.TrimSuffix(version, changed)
	if hash, err := module.PseudoVersionRev(version); err == nil {
		return hash[:min(len(hash), 7)]
	}
	return version
}

// fitting returns the version of the engine for games of a program with a version. That is
// the same one, or if GitHub does not have it, the newest, with a note about that. A program
// without a version gets the newest too.
func fitting(ctx context.Context, dir paths.OnDisk, program string) (version, note string, err error) {
	if program != "" {
		version = strings.TrimSuffix(program, changed)
		// Asking go list is not enough: on the computer where the program was built, it knows
		// a commit that was never pushed.
		err = runGo(ctx, dir, "mod", "download", engineModule+"@"+version)
		if err == nil && version != program {
			note = "gomeng has uncommitted changes: using " + Short(version)
		}
		if err == nil || !strings.Contains(err.Error(), "unknown revision") {
			return version, note, err
		}
	}
	version, err = askGo(ctx, dir, "list", "-m", "-f", "{{.Version}}", engineModule+"@main")
	if program != "" {
		note = Short(program) + " is not on GitHub: using " + Short(version)
	}
	return version, note, err
}
