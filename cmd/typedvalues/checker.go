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

// partsMark is the comment above a type whose values are put together: text in quotes can be
// added to one of them, as in id+"/menu". Alone, such text is still no value of the type.
const partsMark = "//gomeng:parts"

// isText and hasParts are what the checker remembers about a type with a textMark or a
// partsMark, for the packages that use it: those do not see its comments.
type (
	isText   struct{}
	hasParts struct{}
)

func (*isText) AFact() {}

func (*isText) String() string { return "text" }

func (*hasParts) AFact() {}

func (*hasParts) String() string { return "parts" }

// examples is the folder with games. They are not checked: a game gives names to the engine as
// text, as the guide shows.
const examples = "examples/"

// checker returns what checks all files. Those in plainStrings may have a plain string, and it says
// when one of them has none.
func checker(plainStrings []string) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:      "typedvalues",
		Doc:       "finds text where a value should have a type of its own",
		FactTypes: []analysis.Fact{new(isText), new(hasParts)},
		Run: func(pass *analysis.Pass) (any, error) {
			// Go vet also comes with the standard library, which is in no module, and with the
			// modules that we use.
			if pass.Module == nil || !pass.Module.Main {
				return nil, nil
			}
			for _, file := range pass.Files {
				rememberMarks(pass, file)
			}
			rules := check{pass: pass, others: interfacesOfOthers(pass), given: map[*ast.FuncType]bool{}, added: map[ast.Expr]bool{}}
			for _, file := range pass.Files {
				name := nameOf(pass, file)
				if strings.HasSuffix(name, "_test.go") || ast.IsGenerated(file) || strings.HasPrefix(name, examples) {
					continue
				}
				rules.mayBePlain, rules.hasPlain = slices.Contains(plainStrings, name), new(bool)
				rules.in(file)
				if rules.mayBePlain && !*rules.hasPlain {
					pass.Reportf(file.Package, "this file has no plain strings now: take it out of plainStrings")
				}
			}
			return nil, nil
		},
	}
}

// nameOf returns the path of a file in the module.
func nameOf(pass *analysis.Pass, file *ast.File) string {
	folder := strings.TrimPrefix(strings.TrimPrefix(pass.Pkg.Path(), pass.Module.Path), "/")
	return path.Join(folder, path.Base(pass.Fset.Position(file.FileStart).Filename))
}

// rememberMarks finds the types with a textMark or a partsMark.
func rememberMarks(pass *analysis.Pass, file *ast.File) {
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
			if doc == nil {
				continue
			}
			for _, line := range doc.List {
				switch line.Text {
				case textMark:
					pass.ExportObjectFact(pass.TypesInfo.Defs[spec.Name], new(isText))
				case partsMark:
					pass.ExportObjectFact(pass.TypesInfo.Defs[spec.Name], new(hasParts))
				}
			}
		}
	}
}

// check looks at one part of a file.
type check struct {
	pass *analysis.Pass
	// inConst means that this part declares constants, and makes is the type that it is a
	// constructor of, or nil. There, text becomes a value of a type.
	inConst bool
	makes   *types.TypeName
	// given has the types of the function literals that another module gets, which decides their
	// shape. What is around a literal is looked at before the literal itself.
	given map[*ast.FuncType]bool
	// added has the texts that are added to a value of a type with a partsMark.
	added map[ast.Expr]bool
	// others are the interfaces that can decide the shape of a method, see interfacesOfOthers.
	others []*types.Interface
	// mayBePlain means that a plain string is fine in this file, and hasPlain is set when there is
	// one.
	mayBePlain bool
	hasPlain   *bool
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
			decided := c.implements(n)
			if c.makes == nil && !decided {
				c.plain(n.Type.Params)
			}
			if !returnsText(n) && !decided {
				c.plain(n.Type.Results)
			}
			if !decided { // the functions among them
				c.in(n.Type.Params)
				if n.Type.Results != nil {
					c.in(n.Type.Results)
				}
			}
			if n.Body != nil {
				c.in(n.Body)
			}
			return false
		case *ast.FuncType:
			if !c.given[n] {
				c.plain(n.Params)
				c.plain(n.Results)
			}
		case *ast.StructType:
			c.plain(n.Fields)
		case *ast.CallExpr:
			if c.conversion(n) {
				return false
			}
			for _, arg := range n.Args {
				c.give(n.Fun, arg)
			}
		case *ast.BinaryExpr:
			c.add(n)
		case *ast.KeyValueExpr:
			c.give(n.Key, n.Value)
		case *ast.AssignStmt:
			for i, to := range n.Lhs {
				if len(n.Lhs) == len(n.Rhs) {
					c.give(to, n.Rhs[i])
				}
			}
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

// give notes a function literal that a function or a field of another module gets.
func (c check) give(to, what ast.Expr) {
	literal, ok := what.(*ast.FuncLit)
	if !ok {
		return
	}
	switch generic := ast.Unparen(to).(type) { // with its types written out
	case *ast.IndexExpr:
		to = generic.X
	case *ast.IndexListExpr:
		to = generic.X
	}
	var name *ast.Ident
	switch to := ast.Unparen(to).(type) {
	case *ast.Ident:
		name = to
	case *ast.SelectorExpr:
		name = to.Sel
	default:
		return
	}
	if of := c.pass.TypesInfo.Uses[name]; of != nil && of.Pkg() != nil && !c.isOurs(of.Pkg()) {
		c.given[literal.Type] = true
	}
}

// add looks at a sum: it notes text in quotes that is added to a value of a type with a
// partsMark, and reports a sum of nothing but texts that is used as a value of a type.
func (c check) add(sum *ast.BinaryExpr) {
	t := c.typed(sum)
	if t == nil || sum.Op != token.ADD {
		return
	}
	if c.pass.TypesInfo.TypeOf(sum.X) == types.Typ[types.UntypedString] { // then Y is too
		if !c.mayMake(t) {
			c.pass.Reportf(sum.Pos(), "text used as %s: use a constant or a constructor of that type", c.nameOf(t))
		}
		return
	}
	if c.pass.ImportObjectFact(t, new(hasParts)) {
		c.added[sum.X], c.added[sum.Y] = true, true
	}
}

// implements says if a method is one of an interface of another module, which decides its shape.
func (c check) implements(f *ast.FuncDecl) bool {
	if f.Recv == nil {
		return false
	}
	of := c.pass.TypesInfo.Defs[f.Name].Type().(*types.Signature).Recv().Type()
	if _, ok := of.(*types.Pointer); !ok {
		of = types.NewPointer(of) // it has all methods
	}
	return slices.ContainsFunc(c.others, func(known *types.Interface) bool {
		method, _, _ := types.LookupFieldOrMethod(known, false, c.pass.Pkg, f.Name.Name)
		return method != nil && types.Implements(of, known)
	})
}

// interfacesOfOthers returns the exported interfaces of the other modules that a package imports.
func interfacesOfOthers(pass *analysis.Pass) (all []*types.Interface) {
	for _, in := range pass.Pkg.Imports() {
		if (check{pass: pass}).isOurs(in) {
			continue
		}
		for _, name := range in.Scope().Names() {
			if t, ok := in.Scope().Lookup(name).(*types.TypeName); ok && t.Exported() {
				if known, ok := t.Type().Underlying().(*types.Interface); ok {
					all = append(all, known)
				}
			}
		}
	}
	return all
}

// isOurs says if a package is in the module that is checked.
func (c check) isOurs(p *types.Package) bool {
	return p.Path() == c.pass.Module.Path || strings.HasPrefix(p.Path(), c.pass.Module.Path+"/")
}

// returnsText says if a function is a method that the standard library knows as one that
// returns text.
func returnsText(f *ast.FuncDecl) bool {
	return f.Recv != nil && f.Type.Params.NumFields() == 0 && slices.Contains([]string{"String", "Error"}, f.Name.Name)
}

// plain finds each string in the types of parameters, results or fields. Functions and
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
					*c.hasPlain = true
					if !c.mayBePlain {
						c.pass.Reportf(n.Pos(), "plain string: give this kind of value a type of its own")
					}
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
	case t == nil || c.mayMake(t) || c.added[text]:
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
	if t == nil || c.inConst || t.Pkg() == c.pass.Pkg {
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
	if !ok || basic.Kind() != types.String || !c.isOurs(named.Obj().Pkg()) {
		return nil
	}
	if c.pass.ImportObjectFact(named.Obj(), new(isText)) {
		return nil
	}
	return named.Obj()
}

// mayMake says if text can become a value of a type here. Constants are with the code that knows
// them, which can be in any package.
func (c check) mayMake(t *types.TypeName) bool { return c.inConst || c.makes == t }

// nameOf returns the name of a type as the package that is checked writes it.
func (c check) nameOf(t *types.TypeName) string {
	return types.TypeString(t.Type(), func(p *types.Package) string {
		if p == c.pass.Pkg {
			return ""
		}
		return p.Name()
	})
}
