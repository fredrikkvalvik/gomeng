package project

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/mod/module"
)

// scriptsDir is where a game has its scripts.
const scriptsDir = "scripts"

//go:embed newscript.go.tmpl
var newScript []byte

// Script is one that NewScript has made.
type Script struct {
	Name string // that it has in scenes
	Path string // of its file
	Note string // what is left to do before the game has it, or nothing
}

// NewScript makes a file with a new script in the game in dir. It takes the name as somebody
// types it: "big bird" gives the script BigBird. With "enemies/boss", the script Boss is in a
// package of its own below scripts, which the package scripts then imports. It never writes
// over a file. The game can have more scripts than its folder shows; known are those that the
// caller knows of.
func NewScript(ctx context.Context, dir, typed string, known ...string) (made Script, err error) {
	below, typedName := "", filepath.ToSlash(typed)
	at := strings.LastIndex(typedName, "/")
	if at >= 0 {
		below, typedName = typedName[:at], typedName[at+1:]
	}
	if made.Name, err = scriptName(typedName); err != nil {
		return Script{}, err
	}
	if slices.Contains(known, made.Name) {
		return Script{}, fmt.Errorf("there is a script %s already", made.Name)
	}
	in := mainScripts(dir)
	if at >= 0 {
		if in, err = packageBelow(ctx, dir, below); err != nil {
			return Script{}, fmt.Errorf("make a script: %w", err)
		}
	}
	file := scriptFile(made.Name)
	if err := isFree(dir, in, made.Name, file); err != nil {
		return Script{}, err
	}
	first, _ := utf8.DecodeRuneInString(made.Name)
	content, err := fill(newScript, struct {
		Package, Name, Receiver string
		Explained               bool // what the package is
	}{in.name, made.Name, string(unicode.ToLower(first)), in.isNew && at >= 0})
	if err != nil {
		return Script{}, fmt.Errorf("make a script: %w", err)
	}
	made.Path = filepath.Join(dir, in.folder, file)
	if at >= 0 {
		if err := os.MkdirAll(filepath.Dir(made.Path), 0o755); err != nil {
			return Script{}, fmt.Errorf("make a script: %w", err)
		}
	}
	if err := writeNew(made.Path, content); err != nil {
		return Script{}, fmt.Errorf("make a script: %w", err)
	}
	if in.lacks != "" {
		if err := importScripts(dir, in.lacks); err != nil {
			made.Note = fmt.Sprintf("The game does not have the script yet (%v). Add this to the imports of a file in %s:\n  _ %q", err, scriptsDir, in.lacks)
		}
	}
	return made, nil
}

// scriptName makes one name in Go of the words that somebody has typed.
func scriptName(typed string) (string, error) {
	var name strings.Builder
	for _, word := range strings.FieldsFunc(typed, func(r rune) bool { return unicode.IsSpace(r) || r == '_' || r == '-' }) {
		first, size := utf8.DecodeRuneInString(word)
		name.WriteRune(unicode.ToUpper(first))
		name.WriteString(word[size:])
	}
	if !token.IsIdentifier(name.String()) || !token.IsExported(name.String()) {
		return "", fmt.Errorf("%q cannot be the name of a script: a name begins with a letter that can be a capital, and has only letters and digits", typed)
	}
	return name.String(), nil
}

// scriptFile returns the name of the file for a script. It has no underscore, so it has no
// ending that means something to Go, such as _test or _windows.
func scriptFile(name string) string {
	file := strings.ToLower(name)
	if module.CheckFilePath(file+".go") != nil { // Windows keeps some names for itself, such as aux
		file += "script"
	}
	return file + ".go"
}

// isFree says what has the name of a new script or that of its file already, if something
// does. No two scripts of a game have the same name, also in different packages.
func isFree(dir string, in scriptPackage, name, file string) error {
	there, err := os.ReadDir(filepath.Join(dir, in.folder))
	if err != nil && !(in.isNew && in.folder != scriptsDir && errors.Is(err, fs.ErrNotExist)) {
		return fmt.Errorf("make a script: %w", err)
	}
	if other, _, err := FindScript(dir, name); err != nil {
		return err
	} else if other != "" {
		return fmt.Errorf("there is a script %s already, in %s", name, other)
	}
	for _, other := range there {
		path := filepath.Join(in.folder, other.Name())
		if strings.EqualFold(other.Name(), file) { // on some systems, that is the same file
			return fmt.Errorf("there is a file %s already", path)
		}
		if other.IsDir() || filepath.Ext(path) != ".go" {
			continue
		}
		code, _ := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, path), nil, parser.SkipObjectResolution) // it has what could be read
		if code != nil && code.Name.Name == in.name && declares(code, name) {
			return fmt.Errorf("there is something called %s already, in %s", name, path)
		}
	}
	return nil
}

// declares says if a file gives a name to something that nothing else in its package can have
// the name of.
func declares(file *ast.File, name string) bool {
	is := func(of *ast.Ident) bool { return of != nil && of.Name == name }
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && is(d.Name) {
				return true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					if is(spec.Name) {
						return true
					}
				case *ast.ImportSpec:
					if is(spec.Name) {
						return true
					}
				case *ast.ValueSpec:
					for _, of := range spec.Names {
						if is(of) {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

// writeNew writes a file that must not be there yet.
func writeNew(path string, content []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path)) // half a script would keep all others from loading
	}
	return nil
}

// FindScript returns where the type of a script is in the code of the game in dir: the path of
// the file, relative to dir, and the line. The path is empty if there is no such script. The
// code need not compile.
func FindScript(dir, name string) (path string, line int, err error) {
	err = WalkCode(dir, func(in string, code []byte) error {
		if strings.HasSuffix(in, "_test.go") || !bytes.Contains(code, []byte(strconv.Quote(name))) {
			return nil
		}
		files := token.NewFileSet()
		file, _ := parser.ParseFile(files, in, code, parser.SkipObjectResolution) // it has what could be read
		if file == nil {
			return nil
		}
		if pos := scriptIn(file, name); pos.IsValid() {
			path, line = in, files.Position(pos).Line
			return fs.SkipAll
		}
		return nil
	})
	return path, line, err
}

// scriptIn returns the place of the type whose method ScriptName returns a name, or that of
// the method if the type is in another file.
func scriptIn(file *ast.File, name string) token.Pos {
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Name.Name != "ScriptName" || f.Recv == nil || len(f.Recv.List) != 1 || f.Body == nil {
			continue
		}
		named := false
		ast.Inspect(f.Body, func(n ast.Node) bool {
			text, ok := n.(*ast.BasicLit)
			named = named || ok && text.Value == strconv.Quote(name)
			return true
		})
		if !named {
			continue
		}
		of := f.Recv.List[0].Type
		if star, ok := of.(*ast.StarExpr); ok {
			of = star.X
		}
		for _, d := range file.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range g.Specs {
				if t, ok := spec.(*ast.TypeSpec); ok {
					if receiver, ok := of.(*ast.Ident); ok && receiver.Name == t.Name.Name {
						return t.Pos()
					}
				}
			}
		}
		return f.Pos()
	}
	return token.NoPos
}

// WalkCode calls do with every file of Go code in a folder and those in it, with its path
// relative to that.
func WalkCode(dir string, do func(path string, code []byte) error) error {
	return filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		return do(name, code)
	})
}
