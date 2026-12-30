package project

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/mod/module"
)

// scriptPackage is a package of scripts: the one in the folder scripts, or one below it.
type scriptPackage struct {
	folder string // relative to the game
	name   string
	isNew  bool   // it has no code yet
	lacks  string // the import that the package in the folder scripts needs for it, or nothing
}

var packageName = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// noPackages are names that Go does not take for a package that others import.
var noPackages = []string{"main", "vendor", "testdata", "documentation"}

// mainScripts returns the package that every game has.
func mainScripts(dir string) scriptPackage {
	p := scriptPackage{folder: scriptsDir, name: packageIn(filepath.Join(dir, scriptsDir)).Name}
	if p.name == "" {
		p.name, p.isNew = scriptsDir, true
	}
	return p
}

// packageBelow returns the package in a folder below scripts, such as enemies. It need not be
// there yet.
func packageBelow(ctx context.Context, dir, below string) (scriptPackage, error) {
	p := scriptPackage{folder: scriptsDir}
	parts := strings.Split(below, "/")
	for _, part := range parts {
		there, err := os.ReadDir(filepath.Join(dir, p.folder))
		if err != nil && !(errors.Is(err, fs.ErrNotExist) && p.folder != scriptsDir) {
			return p, err
		}
		at := slices.IndexFunc(there, func(e fs.DirEntry) bool { return strings.EqualFold(e.Name(), part) })
		if at >= 0 && there[at].Name() != part {
			return p, fmt.Errorf("there is a folder %s already", filepath.Join(p.folder, there[at].Name()))
		}
		if at < 0 && !isPackageName(part) {
			return p, badPackage(part)
		}
		p.folder = filepath.Join(p.folder, part)
	}
	p.name = packageIn(filepath.Join(dir, p.folder)).Name
	if p.name == "" {
		p.name, p.isNew = parts[len(parts)-1], true
	}
	if p.name == "main" || p.isNew && !isPackageName(p.name) {
		return p, badPackage(p.name)
	}

	// Only Go knows this, because not every game has a go.mod of its own.
	scripts, err := askGo(ctx, dir, "list", "-e", "-find", "-f", "{{.ImportPath}}", "./"+scriptsDir)
	if err != nil {
		return p, err
	}
	path := scripts + "/" + below
	there, err := os.ReadDir(filepath.Join(dir, scriptsDir))
	if err != nil {
		return p, err
	}
	for _, e := range there {
		if !isCode(e) {
			continue
		}
		file, _ := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, scriptsDir, e.Name()), nil, parser.ImportsOnly)
		if file != nil && imports(file, path) {
			return p, nil
		}
	}
	p.lacks = path
	if p.isNew {
		return p, nil
	}
	uses, err := askGo(ctx, dir, "list", "-e", "-f", `{{join .Deps "\n"}}`, "./"+filepath.ToSlash(p.folder))
	if err != nil {
		return p, err
	}
	if slices.Contains(strings.Fields(uses), scripts) {
		return p, fmt.Errorf("%s uses the package in %s, so that cannot import it, and the game would not have the script", p.folder, scriptsDir)
	}
	return p, nil
}

func isPackageName(name string) bool {
	return packageName.MatchString(name) && !slices.Contains(noPackages, name) && module.CheckFilePath(name) == nil
}

func badPackage(name string) error {
	return fmt.Errorf("%q cannot be the name of a package of scripts: use small letters from a to z, and digits after the first, and no word that Go needs, such as main", name)
}

// isCode says if a file in a folder is code of the game, and not of its tests.
func isCode(e fs.DirEntry) bool {
	return !e.IsDir() && filepath.Ext(e.Name()) == ".go" && !strings.HasSuffix(e.Name(), "_test.go")
}

func imports(file *ast.File, path string) bool {
	return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool { return spec.Path.Value == strconv.Quote(path) })
}

// importScripts makes the package in the folder scripts import another one, without which the
// game does not have the scripts in there. The import goes to the function Host, which is what
// the engine takes the scripts from. If that file is not safe to change, it returns why.
func importScripts(dir, path string) error {
	folder := filepath.Join(dir, scriptsDir)
	there, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	var hosts []string
	for _, e := range there {
		if !isCode(e) {
			continue
		}
		file, _ := parser.ParseFile(token.NewFileSet(), filepath.Join(folder, e.Name()), nil, parser.SkipObjectResolution)
		if file != nil && slices.ContainsFunc(file.Decls, func(d ast.Decl) bool {
			f, ok := d.(*ast.FuncDecl)
			return ok && f.Recv == nil && f.Name.Name == "Host"
		}) {
			hosts = append(hosts, filepath.Join(folder, e.Name()))
		}
	}
	if len(hosts) != 1 {
		return fmt.Errorf("%d files in %s have a function Host", len(hosts), scriptsDir)
	}
	code, err := os.ReadFile(hosts[0])
	if err != nil {
		return err
	}
	if code, err = withImport(code, path); err != nil {
		return err
	}
	return os.WriteFile(hosts[0], code, 0o644) // which leaves the rights that the file has
}

// withImport adds an import that is only there for what the package does by itself. Everything
// else in the file stays, comments too.
func withImport(code []byte, path string) ([]byte, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "", code, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	if ast.IsGenerated(file) {
		return nil, errors.New("a program writes the file with the function Host")
	}
	line := "_ " + strconv.Quote(path)
	at := func(pos token.Pos) int { return files.Position(pos).Offset }
	insert := func(offset int, text string) { code = slices.Concat(code[:offset], []byte(text), code[offset:]) }
	d := importsIn(file)
	switch {
	case d == nil:
		end := at(file.Name.End())
		for end < len(code) && code[end] != '\n' {
			end++ // a comment can follow
		}
		insert(end, "\n\nimport "+line+"\n")
	case d.Lparen.IsValid() && len(d.Specs) == 0:
		insert(at(d.Rparen), "\n"+line+"\n")
	default:
		first := d.Specs[0].(*ast.ImportSpec)
		between := "\n\n" // a group of its own
		scripts, _, _ := strings.Cut(path, "/"+scriptsDir+"/")
		if first.Name != nil && first.Name.Name == "_" && strings.HasPrefix(first.Path.Value, `"`+scripts+"/"+scriptsDir+"/") {
			between = "\n" // which is there
		}
		if d.Lparen.IsValid() {
			begin := first.Pos()
			if first.Doc != nil {
				begin = first.Doc.Pos()
			}
			insert(at(begin), line+between)
			break
		}
		end := first.End()
		if first.Comment != nil {
			end = first.Comment.End()
		}
		insert(at(end), "\n)")
		insert(at(first.Pos()), "(\n"+line+between)
	}
	return format.Source(code)
}

// importsIn returns the first imports of a file, or nil. Those for C stay alone, because the
// comment above them is code.
func importsIn(file *ast.File) *ast.GenDecl {
	for _, d := range file.Decls {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.IMPORT && !slices.ContainsFunc(d.Specs, func(s ast.Spec) bool {
			return s.(*ast.ImportSpec).Path.Value == `"C"`
		}) {
			return d
		}
	}
	return nil
}
