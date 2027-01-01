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
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Comments has what the code says about types and the fields of structs.
type Comments map[commented]string

// commented is a field by its name and what FieldShape.In says, or a type if there is no name.
type commented struct {
	in   string
	name api.FieldName
}

// Of returns the comment of a field, or nothing if it has none.
func (c Comments) Of(field api.FieldShape) string { return c[commented{field.In, field.Name}] }

// OfType returns the comment of a type, which is named as in a FieldShape.In.
func (c Comments) OfType(in string) string { return c[commented{in: in}] }

// PackageOf returns the import path in a FieldShape.In.
func PackageOf(in string) string { return in[:max(strings.LastIndex(in, "."), 0)] }

// Folders returns where the code of packages is that a game uses, by their import paths. Those
// that Go cannot find are left out.
func Folders(ctx context.Context, dir paths.OnDisk, packages []string) (map[string]paths.OnDisk, error) {
	list := []string{"list", "-e", "-find", "-tags", devTag, "-f", "{{if .Dir}}{{.ImportPath}}\t{{.Dir}}{{end}}", "--"}
	out, err := askGo(ctx, dir, append(list, packages...)...)
	if err != nil {
		return nil, err
	}
	folders := map[string]paths.OnDisk{}
	for line := range strings.Lines(out) {
		if path, folder, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok {
			folders[path] = paths.NewOnDisk(folder)
		}
	}
	return folders, nil
}

// ReadComments reads the comments in packages, whose folders it gets by their import paths. The
// code need not compile.
func ReadComments(folders map[string]paths.OnDisk) Comments {
	c := Comments{}
	for path, folder := range folders {
		types := map[string]declared{}
		entries, _ := os.ReadDir(string(folder)) // without it, there is nothing to say
		for _, entry := range entries {
			if name := entry.Name(); filepath.Ext(name) == ".go" && !strings.HasSuffix(name, "_test.go") {
				typesIn(folder.Join(paths.NewOnDisk(name)), types)
			}
		}
		for name, t := range types {
			in, is := path+"."+name, t.is
			if t.comment != "" {
				c[commented{in: in}] = t.comment
			}
			if other, ok := is.(*ast.Ident); ok {
				is = types[other.Name].is // it has the fields of that one
			}
			c.add(in, is)
		}
	}
	return c
}

// declared is a type in the code.
type declared struct {
	is      ast.Expr
	comment string
}

// typesIn adds the types that a file declares, by their names.
func typesIn(file paths.OnDisk, types map[string]declared) {
	code, _ := parser.ParseFile(token.NewFileSet(), string(file), nil, parser.ParseComments|parser.SkipObjectResolution) // it has what could be read
	if code == nil {
		return
	}
	for _, d := range code.Decls {
		if d, ok := d.(*ast.GenDecl); ok && d.Tok == token.TYPE {
			for _, spec := range d.Specs {
				if t, ok := spec.(*ast.TypeSpec); ok {
					above := t.Doc
					if !d.Lparen.IsValid() {
						above = d.Doc // in a block, that is about all of them
					}
					types[t.Name.Name] = declared{t.Type, commentOf(above, t.Comment)}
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
			text := commentOf(f.Doc, f.Comment)
			for _, name := range f.Names {
				if text != "" {
					c[commented{in, api.NewFieldName(name.Name)}] = text
				}
				c.add(in+":"+name.Name, f.Type) // as value.Shapes calls a struct without a name
			}
		}
	}
}

// commentOf returns the comment above something and the one after it, as one line.
func commentOf(above, after *ast.CommentGroup) string {
	first, last := plainText(above), plainText(after)
	if first != "" && last != "" {
		return strings.TrimSuffix(first, ".") + ". " + last
	}
	return first + last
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
