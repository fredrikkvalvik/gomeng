package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheSettingsAreDeclaredWell(t *testing.T) { assert.NoError(t, AllSettings.Check()) }

// Without its place in a list, a setting works, but gomeng config takes it for a typo. So AllSettings
// must lead to every declaration: by the name of its variable, or by a function that declares some.
func TestEverySettingIsInTheList(t *testing.T) {
	names := map[string][]string{} // in each variable or function of a package, such as ui.AllSettings
	var declaring []string
	require.NoError(t, filepath.WalkDir("..", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for name, in := range topLevel(file) {
			name = file.Name.Name + "." + name
			uses, declares := namesIn(in, file.Name.Name)
			names[name] = append(names[name], uses...)
			if declares {
				declaring = append(declaring, name)
			}
		}
		return nil
	}))

	listed := map[string]bool{}
	var follow func(name string)
	follow = func(name string) {
		if !listed[name] {
			listed[name] = true
			for _, next := range names[name] {
				follow(next)
			}
		}
	}
	follow("ui.AllSettings")
	assert.NotEmpty(t, declaring)
	for _, name := range declaring {
		assert.True(t, listed[name], "%s declares a setting that AllSettings does not have", name)
	}
}

// topLevel returns the variables and functions of a file, by their names.
func topLevel(file *ast.File) map[string]ast.Node {
	all := map[string]ast.Node{}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil {
				name += " of a type" // which no list leads to
			}
			all[name] = d
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				if v, ok := spec.(*ast.ValueSpec); ok {
					for i, name := range v.Names {
						if i < len(v.Values) {
							all[name.Name] = v.Values[i]
						}
					}
				}
			}
		}
	}
	return all
}

// namesIn returns what some code uses, with the package, and if it declares a setting.
func namesIn(code ast.Node, pkg string) (uses []string, declares bool) {
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			uses = append(uses, pkg+"."+n.Name)
		case *ast.SelectorExpr:
			if from, ok := n.X.(*ast.Ident); ok {
				name := from.Name + "." + n.Sel.Name
				uses = append(uses, name)
				declares = declares || name == "settings.New" || name == "settings.NewFamily"
				return false
			}
		}
		return true
	})
	return uses, declares
}
