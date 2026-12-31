package project

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Comments has what the code says about the fields of structs.
type Comments map[commented]string

// commented is a field by its name and what FieldShape.In says.
type commented struct{ in, name string }

// Of returns the comment of a field, or nothing if it has none.
func (c Comments) Of(field api.FieldShape) string { return c[commented{field.In, field.Name}] }

// PackageOf returns the import path in a FieldShape.In.
func PackageOf(in string) string { return in[:max(strings.LastIndex(in, "."), 0)] }

// Folders returns where the code of packages is that a game uses, by their import paths. Those
// that Go cannot find are left out.
func Folders(ctx context.Context, dir string, packages []string) (map[string]string, error) {
	list := []string{"list", "-e", "-find", "-tags", devTag, "-f", "{{if .Dir}}{{.ImportPath}}\t{{.Dir}}{{end}}", "--"}
	out, err := askGo(ctx, dir, append(list, packages...)...)
	if err != nil {
		return nil, err
	}
	folders := map[string]string{}
	for line := range strings.Lines(out) {
		if path, folder, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			folders[path] = folder
		}
	}
	return folders, nil
}

// ReadComments reads the comments in packages, whose folders it gets by their import paths. The
// code need not compile.
func ReadComments(folders map[string]string) Comments {
	c := Comments{}
	for path, folder := range folders {
		types := map[string]ast.Expr{}
		entries, _ := os.ReadDir(folder) // without it, there is nothing to say about the fields
		for _, entry := range entries {
			if name := entry.Name(); filepath.Ext(name) == ".go" && !strings.HasSuffix(name, "_test.go") {
				typesIn(filepath.Join(folder, name), types)
			}
		}
		for name, is := range types {
			if other, ok := is.(*ast.Ident); ok {
				is = types[other.Name] // it has the fields of that one
			}
			c.add(path+"."+name, is)
		}
	}
	return c
}

// typesIn adds the types that a file declares, by their names.
func typesIn(file string, types map[string]ast.Expr) {
	code, _ := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments|parser.SkipObjectResolution) // it has what could be read
	if code == nil {
		return
	}
	for _, d := range code.Decls {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.TYPE {
			for _, spec := range d.Specs {
				if t, ok := spec.(*ast.TypeSpec); ok {
					types[t.Name.Name] = t.Type
				}
			}
		}
	}
}

// add takes the comments of the fields of a struct with a name, also if it is in a list.
func (c Comments) add(in string, of ast.Expr) {
	switch of := of.(type) {
	case *ast.ArrayType:
		c.add(in, of.Elt)
	case *ast.StructType:
		for _, f := range of.Fields.List {
			text := commentOf(f)
			for _, name := range f.Names {
				if text != "" {
					c[commented{in, name.Name}] = text
				}
				c.add(in+":"+name.Name, f.Type) // as value.Shapes calls a struct without a name
			}
		}
	}
}

// commentOf returns the comment above a field and the one after it, as one line.
func commentOf(f *ast.Field) string {
	above, after := plainText(f.Doc), plainText(f.Comment)
	if above != "" && after != "" {
		return strings.TrimSuffix(above, ".") + ". " + after
	}
	return above + after
}

// plainText returns a comment without what is meant for programs, such as nolint.
func plainText(comment *ast.CommentGroup) string {
	var words []string
	for line := range strings.Lines(comment.Text()) { // which leaves out the likes of go:generate
		line, _, _ = strings.Cut(line, "//nolint")
		if !strings.HasPrefix(line, "nolint") {
			words = append(words, strings.Fields(line)...)
		}
	}
	return strings.Join(words, " ")
}
