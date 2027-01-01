package filewatch

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Code says how a dev build runs the packages that the scripts of a game use.
type Code struct {
	// Interpreted has the directories of the scripts and of the game's other packages that
	// they import. They reload.
	Interpreted []paths.OnDisk
	// Compiled has the import paths of packages that call script.Compile.
	Compiled []string
	// CompiledDirs has the directories in the game that those packages are made of. A
	// directory can be in Interpreted as well, if the scripts import it too.
	CompiledDirs []paths.OnDisk
	// Beneath has the import paths of what only those packages use, such as a library.
	Beneath []string
}

const scriptPath = "github.com/fredrikkvalvik/gomeng/engine/script"

// goPackage is what go list says of a package.
type goPackage struct {
	Dir        paths.OnDisk
	ImportPath string
	Standard   bool
	GoFiles    []paths.OnDisk // in Dir
	Imports    []string
}

// CodeOf looks at the code of the game in dir. While that cannot be read, there are only the
// scripts.
func CodeOf(ctx context.Context, dir paths.OnDisk) Code {
	list := exec.CommandContext(ctx, "go", "list", "-e", "-deps", "-tags", "dev", "-json=Dir,ImportPath,Standard,GoFiles,Imports", "./scripts")
	list.Dir = string(dir)
	out, err := list.Output()
	all := map[string]goPackage{}
	var last goPackage
	for in := json.NewDecoder(strings.NewReader(string(out))); err == nil && in.More(); {
		var p goPackage
		if err = in.Decode(&p); err == nil && !p.Standard {
			all[p.ImportPath], last = p, p
		}
	}
	if err != nil || !last.Dir.IsSet() {
		return Code{Interpreted: []paths.OnDisk{filekind.ScriptDir.OnDisk(dir)}}
	}
	// The scripts come last. Go writes the directory in its own way, so compare
	// with that.
	game := string(last.Dir.Folder()) + string(filepath.Separator)
	var code Code
	type visited struct {
		path     string
		compiled bool
	}
	seen := map[visited]bool{}
	var visit func(path string, compiled bool)
	visit = func(path string, compiled bool) {
		p, ok := all[path]
		if !compiled && ok && p.isCompiled() {
			if !slices.Contains(code.Compiled, path) {
				code.Compiled = append(code.Compiled, path)
			}
			compiled = true
		}
		if !ok || seen[visited{path, compiled}] {
			return
		}
		seen[visited{path, compiled}] = true
		if strings.HasPrefix(string(p.Dir), game) {
			if compiled {
				code.CompiledDirs = append(code.CompiledDirs, p.Dir)
			} else {
				code.Interpreted = append(code.Interpreted, p.Dir)
			}
		}
		for _, other := range p.Imports {
			visit(other, compiled)
		}
	}
	visit(last.ImportPath, false)
	for path := range all {
		if seen[visited{path, true}] && !seen[visited{path, false}] && !slices.Contains(code.Compiled, path) {
			code.Beneath = append(code.Beneath, path)
		}
	}
	return code
}

// isCompiled says if a package calls script.Compile. Only the running game knows for sure,
// but a package has to be recognized before there is one.
func (p goPackage) isCompiled() bool {
	if !slices.Contains(p.Imports, scriptPath) {
		return false
	}
	for _, file := range p.GoFiles {
		if callsCompile(p.Dir.Join(file)) {
			return true
		}
	}
	return false
}

func callsCompile(path paths.OnDisk) (calls bool) {
	file, _ := parser.ParseFile(token.NewFileSet(), string(path), nil, parser.SkipObjectResolution)
	if file == nil {
		return false
	}
	name := ""
	for _, i := range file.Imports {
		if i.Path.Value == strconv.Quote(scriptPath) {
			if name = "script"; i.Name != nil {
				name = i.Name.Name
			}
		}
	}
	if name == "" {
		return false
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if f, ok := call.Fun.(*ast.SelectorExpr); ok && f.Sel.Name == "Compile" {
				if in, ok := f.X.(*ast.Ident); ok && in.Name == name {
					calls = true
				}
			}
		}
		return !calls
	})
	return calls
}
