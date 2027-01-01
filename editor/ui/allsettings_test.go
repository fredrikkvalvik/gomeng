package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
)

func TestTheSettingsAreDeclaredWell(t *testing.T) { assert.NoError(t, AllSettings.Check()) }

// Without its line in a list, a setting works, but gomeng config takes it for a typo.
func TestEverySettingIsInTheList(t *testing.T) {
	names := AllSettings.Names()
	found := 0
	require.NoError(t, filepath.WalkDir("..", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && declares(call) {
				found++
				name, ok := call.Args[0].(*ast.BasicLit)
				if assert.True(t, ok, "%s: a name that is not written out cannot be found", path) {
					text, err := strconv.Unquote(name.Value)
					assert.NoError(t, err)
					assert.Contains(t, names, settings.Name(text), path)
				}
			}
			return true
		})
		return nil
	}))
	assert.NotZero(t, found)
}

// declares says if a call is one of settings.New or settings.NewFamily.
func declares(call *ast.CallExpr) bool {
	called := call.Fun
	if generic, ok := called.(*ast.IndexExpr); ok {
		called = generic.X
	}
	name, ok := called.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	from, ok := name.X.(*ast.Ident)
	return ok && from.Name == "settings" && (name.Sel.Name == "New" || name.Sel.Name == "NewFamily")
}
