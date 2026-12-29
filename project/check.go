// Package project does things with the folder of a whole game: it checks it, and makes
// releases of it. The command gomeng and the editor use it.
package project

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Problem is something that would not work in a release.
type Problem struct {
	File string // relative to the game's folder
	Line int    // 0 if there is no line to name
	In   string // which part of the file, or empty
	Text string
}

func (p Problem) String() string {
	where := p.File
	if p.Line > 0 {
		where += ":" + strconv.Itoa(p.Line)
	}
	if p.In != "" {
		where += ": " + p.In
	}
	return where + ": " + p.Text
}

// Check looks for files that a game names but does not have. It goes by texts that end
// like a file, so it also finds those in the game's own scripts and data. It cannot see
// names that code puts together.
func Check(ctx context.Context, dir string) ([]Problem, error) {
	dir, err := realDir(dir)
	if err != nil {
		return nil, err
	}
	game := os.DirFS(dir)
	files, problems, err := filesOf(game)
	if err != nil {
		return nil, err
	}
	c := &checker{game: game, files: files, problems: problems}
	for _, file := range files {
		c.checkFile(file)
	}
	if err := c.checkCode(ctx, dir); err != nil {
		return nil, err
	}
	return c.problems, nil
}

// realDir returns the whole path of a folder, without links, as Go writes it.
func realDir(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(dir)
}

type checker struct {
	game     fs.FS
	files    []string
	problems []Problem
}

// checkFile looks through a scene, a template, a file with data or a model.
func (c *checker) checkFile(file string) {
	if modelfile.IsModel(file) {
		c.checkModel(file)
		return
	}
	if path.Ext(file) != data.Ext {
		return
	}
	var err error
	switch folder, _, _ := strings.Cut(file, "/"); folder {
	case data.Dir:
		var text []byte
		var entries []api.DataEntry
		if text, err = fs.ReadFile(c.game, file); err == nil {
			entries, err = data.Decode(text)
		}
		for _, e := range entries {
			c.checkFields(Problem{File: file, In: e.Key}, e.Fields)
		}
	case scene.TemplateDir:
		if _, _, err = scene.LoadTemplate(c.game, file); err == nil {
			err = c.checkScene(file)
		}
	default:
		err = c.checkScene(file)
	}
	if err != nil {
		c.problems = append(c.problems, Problem{File: file, Text: err.Error()})
	}
}

// checkModel looks for the files beside a model.
func (c *checker) checkModel(file string) {
	text, err := fs.ReadFile(c.game, file)
	var names []string
	if err == nil {
		names, err = modelfile.Named(text)
	}
	if err != nil {
		c.problems = append(c.problems, Problem{File: file, Text: err.Error()})
	}
	for _, name := range names {
		c.need(Problem{File: file}, path.Join(path.Dir(file), name))
	}
}

func (c *checker) checkScene(file string) error {
	s, _, err := scene.Load(c.game, file)
	if err != nil {
		return err
	}
	for _, problem := range s.LinkProblems() {
		c.problems = append(c.problems, Problem{File: file, Text: problem})
	}
	// What comes from a template is looked at there.
	for _, e := range s.Entities() {
		for i, component := range e.Components {
			fields, err := component.Fields()
			if err != nil {
				return err
			}
			if script, ok := component.Data.(*scene.Script); ok && e.Placed() != nil {
				fields = script.Fields.Fields
			}
			c.checkFields(Problem{File: file, In: e.Name + ", " + component.Type}, e.OwnFields(i, fields))
		}
	}
	return nil
}

func (c *checker) checkFields(at Problem, fields []api.Field) {
	for _, f := range fields {
		c.checkValue(at, f.Value)
	}
}

func (c *checker) checkValue(at Problem, v api.Value) {
	if v.Kind == api.KindString && isFile(v.String) {
		c.need(at, v.String)
	}
	c.checkFields(at, v.Fields)
	for _, item := range v.List {
		c.checkValue(at, item)
	}
}

// isFile says if a text looks like the name of a file, and not only like how one ends.
func isFile(text string) bool { return hasFormat(text) && path.Base(text) != path.Ext(text) }

// need notes a problem if a release would not have a file.
func (c *checker) need(at Problem, file string) {
	if slices.Contains(c.files, file) {
		return
	}
	at.Text = file + " is not there"
	if i := slices.IndexFunc(c.files, func(other string) bool { return strings.EqualFold(other, file) }); i >= 0 {
		at.Text = fmt.Sprintf("%s is called %s: capital letters count", file, c.files[i])
	} else if _, err := fs.Stat(c.game, file); err == nil {
		at.Text = file + " is not in a release, which only has the folders " + strings.Join(folders, ", ")
	}
	c.problems = append(c.problems, at)
}

// checkCode looks through the Go code in the game's folder that is in a release. The
// folder must be a realDir.
func (c *checker) checkCode(ctx context.Context, dir string) error {
	list := exec.CommandContext(ctx, "go", "list", "-e", "-deps", "-f", `{{if not .Standard}}{{$dir := .Dir}}{{range .GoFiles}}{{$dir}}/{{.}}{{"\n"}}{{end}}{{end}}`, ".")
	list.Dir = dir
	out, err := list.Output()
	if err != nil {
		return fmt.Errorf("find the code of the game: %w", explain(err))
	}
	for _, file := range strings.Split(string(out), "\n") {
		name, err := filepath.Rel(dir, file)
		if file == "" || err != nil || !filepath.IsLocal(name) {
			continue // it is not the game's own
		}
		if err := c.checkGo(filepath.ToSlash(name)); err != nil {
			return err
		}
	}
	return nil
}

// called are the methods of a script.Context that take the name of a file without its
// folder and ending: which argument it is, and in which folder.
var called = map[string]struct {
	argument int
	folder   string
}{
	"SwitchScene":  {0, "scenes"},
	"Spawn":        {0, scene.TemplateDir},
	"SpawnUnder":   {1, scene.TemplateDir},
	"Spawn3D":      {0, scene.TemplateDir},
	"SpawnUnder3D": {1, scene.TemplateDir},
}

func (c *checker) checkGo(name string) error {
	code, err := fs.ReadFile(c.game, name)
	if err != nil {
		return err
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, name, code, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	at := func(n ast.Node) Problem { return Problem{File: name, Line: positions.Position(n.Pos()).Line} }
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.BinaryExpr:
			return n.Op != token.ADD // a name that is put together
		case *ast.CallExpr:
			method, ok := n.Fun.(*ast.SelectorExpr)
			if !ok {
				break
			}
			if what, ok := called[method.Sel.Name]; ok && len(n.Args) > what.argument {
				if name, ok := textOf(n.Args[what.argument]); ok && name != "" {
					c.need(at(n), what.folder+"/"+name+".toml")
				}
			}
		case *ast.CompositeLit:
			c.checkConfig(at, n)
		case *ast.BasicLit:
			if text, ok := textOf(n); ok && strings.Contains(text, "/") && isFile(text) {
				c.need(at(n), text)
			}
		}
		return true
	})
	return nil
}

// checkConfig looks for the scenes that an engine.Config names.
func (c *checker) checkConfig(at func(ast.Node) Problem, config *ast.CompositeLit) {
	if typ, ok := config.Type.(*ast.SelectorExpr); !ok || typ.Sel.Name != "Config" {
		return
	}
	for _, e := range config.Elts {
		field, ok := e.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := field.Key.(*ast.Ident); !ok || key.Name != "Scene" && key.Name != "Global" {
			continue
		}
		if name, ok := textOf(field.Value); ok && name != "" {
			c.need(at(field), filekind.Path(api.FileScene, name))
		}
	}
}

// textOf returns the text of an expression, if it is a plain one.
func textOf(e ast.Expr) (string, bool) {
	literal, ok := e.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	text, err := strconv.Unquote(literal.Value)
	return text, err == nil
}
