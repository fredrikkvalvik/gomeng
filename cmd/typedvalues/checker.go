package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// textMark is the comment above a type for text that people read or write. Such a type takes
// any text.
const textMark = "//gomeng:text"

// isText is what the checker remembers about a type with a textMark, for the packages that use
// it: those do not see its comments.
type isText struct{}

func (*isText) AFact() {}

func (*isText) String() string { return "text" }

// checker returns what checks the files and folders in following.
func checker(following []string) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:      "typedvalues",
		Doc:       "finds text where a value should have a type of its own",
		FactTypes: []analysis.Fact{new(isText)},
		Run: func(pass *analysis.Pass) (any, error) {
			if pass.Module == nil {
				return nil, nil // the standard library
			}
			for _, file := range pass.Files {
				rememberTexts(pass, file)
			}
			for _, file := range pass.Files {
				if follows(pass, file, following) {
					check{pass: pass}.in(file)
				}
			}
			return nil, nil
		},
	}
}

// follows says if a file has to follow the rules.
func follows(pass *analysis.Pass, file *ast.File, following []string) bool {
	name := path.Base(pass.Fset.Position(file.FileStart).Filename)
	if strings.HasSuffix(name, "_test.go") || ast.IsGenerated(file) {
		return false
	}
	folder := strings.TrimPrefix(strings.TrimPrefix(pass.Pkg.Path(), pass.Module.Path), "/")
	return slices.Contains(following, folder) || slices.Contains(following, path.Join(folder, name))
}

// rememberTexts finds the types with a textMark.
func rememberTexts(pass *analysis.Pass, file *ast.File) {
	isMark := func(c *ast.Comment) bool { return c.Text == textMark }
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			spec := spec.(*ast.TypeSpec)
			doc := spec.Doc
			if !group.Lparen.IsValid() {
				doc = group.Doc
			}
			if doc != nil && slices.ContainsFunc(doc.List, isMark) {
				pass.ExportObjectFact(pass.TypesInfo.Defs[spec.Name], new(isText))
			}
		}
	}
}

// check looks at one part of a file.
type check struct {
	pass *analysis.Pass
	// inConst means that this part declares constants, and makes is the type that it is a
	// constructor of, or nil. There, text becomes a value of a type of the package.
	inConst bool
	makes   *types.TypeName
}

// in reports what is wrong in a part of a file.
func (c check) in(part ast.Node) {
	ast.Inspect(part, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.GenDecl:
			if n.Tok == token.CONST {
				c := c
				c.inConst = true
				for _, spec := range n.Specs {
					c.in(spec)
				}
				return false
			}
		case *ast.FuncDecl:
			c := c
			c.makes = c.madeBy(n)
			if c.makes == nil {
				c.plain(n.Type.Params)
			}
			if !returnsText(n) {
				c.plain(n.Type.Results)
			}
			if n.Body != nil {
				c.in(n.Body)
			}
			return false
		case *ast.FuncType:
			c.plain(n.Params)
			c.plain(n.Results)
		case *ast.StructType:
			c.plain(n.Fields)
		case *ast.CallExpr:
			return !c.conversion(n)
		case *ast.BasicLit:
			c.literal(n)
		case *ast.Ident:
			c.untyped(n, n)
		case *ast.SelectorExpr:
			c.untyped(n, n.Sel)
		}
		return true
	})
}

// madeBy returns the type that a function is a constructor of, or nil. That of a Color is
// called NewColor, MustColor or ParseColor.
func (c check) madeBy(f *ast.FuncDecl) *types.TypeName {
	results := c.pass.TypesInfo.Defs[f.Name].Type().(*types.Signature).Results()
	if f.Recv != nil || results.Len() == 0 {
		return nil
	}
	made := results.At(0).Type()
	if to, ok := made.(*types.Pointer); ok {
		made = to.Elem()
	}
	named, ok := types.Unalias(made).(*types.Named)
	if !ok {
		return nil
	}
	for _, start := range []string{"New", "Must", "Parse"} {
		if f.Name.Name == start+named.Obj().Name() {
			return named.Obj()
		}
	}
	return nil
}

// returnsText says if a function is a method that the standard library knows as one that
// returns text.
func returnsText(f *ast.FuncDecl) bool {
	return f.Recv != nil && f.Type.Params.NumFields() == 0 && slices.Contains([]string{"String", "Error"}, f.Name.Name)
}

// plain reports each string in the types of parameters, results or fields. Functions and
// structs among those types have their own turn.
func (c check) plain(fields *ast.FieldList) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		ast.Inspect(field.Type, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncType, *ast.StructType:
				return false
			case *ast.Ident:
				if t, ok := c.pass.TypesInfo.Uses[n].(*types.TypeName); ok && types.Unalias(t.Type()) == types.Typ[types.String] {
					c.pass.Reportf(n.Pos(), "plain string: give this kind of value a type of its own")
				}
			}
			return true
		})
	}
}

// literal reports text in quotes that is used as a value of a type.
func (c check) literal(text *ast.BasicLit) {
	t := c.typed(text)
	switch {
	case t == nil || c.mayMake(t):
	case text.Value == `""`:
		c.pass.Reportf(text.Pos(), "empty text used as %s: use its method IsSet, or a variable without a value", c.nameOf(t))
	default:
		c.pass.Reportf(text.Pos(), "text used as %s: use a constant or a constructor of that type", c.nameOf(t))
	}
}

// untyped reports a constant without a type, called name, that is used as a value of one.
func (c check) untyped(used ast.Expr, name *ast.Ident) {
	constant, ok := c.pass.TypesInfo.Uses[name].(*types.Const)
	if !ok || constant.Type() != types.Typ[types.UntypedString] {
		return
	}
	if t := c.typed(used); t != nil && !c.mayMake(t) {
		c.pass.Reportf(used.Pos(), "%s has no type, but is used as %s: give the constant that type", name.Name, c.nameOf(t))
	}
}

// conversion reports a call that turns text into a value of a type of another package. It
// returns if it did.
func (c check) conversion(call *ast.CallExpr) bool {
	if !c.pass.TypesInfo.Types[call.Fun].IsType() {
		return false
	}
	t := c.typed(call)
	if t == nil || t.Pkg() == c.pass.Pkg {
		return false
	}
	c.pass.Reportf(call.Pos(), "conversion to %s: use a constant or a constructor of that type", c.nameOf(t))
	return true
}

// typed returns the type of an expression if it is one of our own for text, but not for text
// that people read or write. Otherwise it returns nil.
func (c check) typed(e ast.Expr) *types.TypeName {
	named, ok := types.Unalias(c.pass.TypesInfo.TypeOf(e)).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil
	}
	basic, ok := named.Underlying().(*types.Basic)
	in, own := named.Obj().Pkg().Path(), c.pass.Module.Path
	if !ok || basic.Kind() != types.String || in != own && !strings.HasPrefix(in, own+"/") {
		return nil
	}
	if c.pass.ImportObjectFact(named.Obj(), new(isText)) {
		return nil
	}
	return named.Obj()
}

// mayMake says if text can become a value of a type here.
func (c check) mayMake(t *types.TypeName) bool {
	return t.Pkg() == c.pass.Pkg && (c.inConst || c.makes == t)
}

// nameOf returns the name of a type as the package that is checked writes it.
func (c check) nameOf(t *types.TypeName) string {
	return types.TypeString(t.Type(), func(p *types.Package) string {
		if p == c.pass.Pkg {
			return ""
		}
		return p.Name()
	})
}
