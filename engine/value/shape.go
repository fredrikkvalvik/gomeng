package value

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// dataReference is a reference to data that a script has the type of.
type dataReference interface{ DataType() reflect.Type }

// Chooser is a string type that can only have some values.
type Chooser interface{ Choices() []string }

// ownReferences are the references to data that the engine has types for.
var ownReferences = map[api.TableName]string{api.SheetTable: "SheetRef", api.ActionTable: "ActionRef", api.TileGroupTable: "TileGroupRef"}

// badReference means that a field has a reference of a type that does not work.
type badReference struct{ problem string }

func (e badReference) Error() string { return e.problem }

// Shapes describes types. It is stricter than Of: data has to fit in tables, and
// tell its fields apart.
type Shapes struct {
	Structs []api.StructShape
	Blocks  []api.BlockShape
	// Problems has the tags and references that have no effect.
	Problems []string
	// ToolsOf returns the tools for a struct type. It can be nil.
	ToolsOf func(reflect.Type) []api.ToolType

	known   map[reflect.Type]int // index in Structs
	blocks  map[reflect.Type]int // what Shape.Block is
	field   string               // the one that Of is for now, for nameOf
	inScene bool                 // it is for a script or a component: those can point to entities, but have no blocks
}

// NewShapes returns an empty Shapes.
func NewShapes() *Shapes {
	return &Shapes{known: map[reflect.Type]int{}, blocks: map[reflect.Type]int{}}
}

// nameOf returns what FieldShape.In is for the fields of a struct type.
func (s *Shapes) nameOf(t reflect.Type) string {
	if t.Name() == "" {
		return s.field
	}
	return NameOf(t)
}

// NameOf returns the name of a type as it is in the code, with the path of its package.
func NameOf(t reflect.Type) string {
	name, _, _ := strings.Cut(t.Name(), "[") // where the types for a generic one begin
	return t.PkgPath() + "." + name
}

// ofField describes the type of a field in a struct, for which nameOf has returned in.
func (s *Shapes) ofField(in string, f reflect.StructField) (api.Shape, error) {
	s.field = in + ":" + f.Name
	return s.Of(f.Type)
}

// bitsOf returns the size of a type of numbers, or 0 for the usual one.
func bitsOf(t reflect.Type) int {
	if bits := t.Bits(); bits < 64 {
		return bits
	}
	return 0
}

// Of describes a type, and adds the structs in it to Structs.
func (s *Shapes) Of(t reflect.Type) (api.Shape, error) {
	if t == reflect.TypeFor[api.Vec2]() {
		return api.Shape{Kind: api.KindList, Vec2: true}, nil
	}
	if t == reflect.TypeFor[api.Vec3]() {
		return api.Shape{Kind: api.KindList, Vec3: true}, nil
	}
	if isReference(t) {
		return s.ofReference(t)
	}
	switch t.Kind() {
	case reflect.Bool:
		return api.Shape{Kind: api.KindBool}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return api.Shape{Kind: api.KindInt, Bits: bitsOf(t)}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return api.Shape{Kind: api.KindInt, Bits: bitsOf(t), Unsigned: true}, nil
	case reflect.Float32, reflect.Float64:
		return api.Shape{Kind: api.KindFloat, Bits: bitsOf(t)}, nil
	case reflect.String:
		return s.ofString(t)
	case reflect.Slice:
		item, err := s.Of(t.Elem())
		return api.Shape{Kind: api.KindList, Item: &item, Curve: t == reflect.TypeFor[api.Curve]()}, err
	case reflect.Struct:
		return s.ofStruct(t)
	case reflect.Interface:
		return s.ofBlock(t)
	case reflect.Map:
		return api.Shape{}, fmt.Errorf("a map cannot be in data: use a list of structs")
	}
	return api.Shape{}, fmt.Errorf("a %s cannot be in data", t.Kind())
}

func (s *Shapes) ofReference(t reflect.Type) (api.Shape, error) {
	empty := reflect.New(t).Elem().Interface().(reference)
	shape := api.Shape{Kind: empty.Value().Kind, Refers: empty.RefersTo()}
	if shape.Refers.What == api.RefEntity && !s.inScene {
		return shape, badReference{"data cannot refer to an entity, because no scene has to be there: let the entity refer to the entry"}
	}
	if of, ok := empty.(dataReference); ok {
		typ := of.DataType()
		if own := ownReferences[shape.Refers.Table]; own != "" {
			return shape, badReference{fmt.Sprintf("it needs no Ref: use %s", own)}
		}
		if isReference(typ) {
			return shape, badReference{fmt.Sprintf("it needs no Ref: use %s", typ.Name())}
		}
		if !shape.Refers.Table.IsSet() {
			return shape, badReference{fmt.Sprintf("it refers to %s, which is not registered as data: call RegisterData for it first", typ.Name())}
		}
		if hasNoName := t.Field(0).Type == reflect.TypeFor[api.Named](); hasNoName && api.IsCompiled(typ.PkgPath()) {
			return shape, badReference{fmt.Sprintf("it refers to %s of a compiled package: use the reference that the package has, such as type %sRef struct{ script.Ref[%s] }", typ.Name(), typ.Name(), typ.Name())}
		}
	}
	return shape, nil
}

func (s *Shapes) ofString(t reflect.Type) (api.Shape, error) {
	shape := api.Shape{Kind: api.KindString, Color: t == reflect.TypeFor[api.HexColor]()}
	if x, ok := reflect.New(t).Elem().Interface().(Chooser); ok {
		shape.Choices = x.Choices()
	}
	return shape, nil
}

func (s *Shapes) ofStruct(t reflect.Type) (api.Shape, error) {
	shape := api.Shape{Kind: api.KindStruct, Sprite: t == reflect.TypeFor[api.Sprite]()}
	if s.ToolsOf != nil {
		shape.Tools = s.ToolsOf(t)
	}
	if at, ok := s.known[t]; ok {
		shape.Struct = at
		return shape, nil
	}
	in, at := s.nameOf(t), len(s.Structs)
	s.known[t] = at // before its fields, because they can hold it again
	s.Structs = append(s.Structs, api.StructShape{})
	shape.Struct = at
	var fields []api.FieldShape
	for f := range t.Fields() {
		if f.Anonymous {
			return shape, fmt.Errorf("field %s: a struct in data cannot embed another", f.Name)
		}
		if !f.IsExported() {
			continue
		}
		inner, err := s.ofField(in, f)
		if err != nil {
			return shape, fmt.Errorf("field %s: %w", f.Name, err)
		}
		fields = append(fields, s.described(t, in, f, inner))
	}
	const entity api.FieldName = "Entity"
	if len(fields) == 1 && fields[0].Name == entity && fields[0].Shape.Kind == api.KindString {
		return shape, badReference{"files have an EntityRef as { entity = … }, so a struct cannot have a text called Entity as its only field"}
	}
	s.Structs[at] = api.StructShape{Fields: fields}
	return shape, nil
}

// FieldsOf describes the exported fields of a struct type, and leaves out those
// that cannot be described. Blocks are for data only, so those are left out too.
func (s *Shapes) FieldsOf(t reflect.Type) []api.FieldShape {
	s.inScene = true
	defer func() { s.inScene = false }()
	in := s.nameOf(t)
	var fields []api.FieldShape
	for f := range t.Fields() {
		if !f.IsExported() || f.Anonymous {
			continue
		}
		before := len(s.Structs)
		shape, err := s.ofField(in, f)
		if err == nil {
			fields = append(fields, s.described(t, in, f, shape))
			continue
		}
		if wrong := (badReference{}); errors.As(err, &wrong) {
			s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: %v", t.Name(), f.Name, err))
		}
		// Forget the structs in it, which are not complete.
		s.Structs = s.Structs[:before]
		for typ, at := range s.known {
			if at >= before {
				delete(s.known, typ)
			}
		}
	}
	return fields
}

// Fill sets the fields of the struct that ptr points to, at any depth, and leaves
// out what does not fit. Package data says what that is.
func Fill(ptr any, fields []api.Field) error { return fillStruct(ptr, fields, allows) }

// FillRaw is Fill for a value that is stored again after a change: it has the numbers that are
// outside of their limits too, which would be lost otherwise.
func FillRaw(ptr any, fields []api.Field) error {
	return fillStruct(ptr, fields, func(reflect.StructField, api.Value) bool { return true })
}

func fillStruct(ptr any, fields []api.Field, takes filter) error {
	s, err := structOf(ptr)
	if err != nil {
		return err
	}
	takes.fill(api.Value{Kind: api.KindStruct, Fields: fields}, s)
	return nil
}

// filter says which values a field takes.
type filter func(f reflect.StructField, v api.Value) bool

func (takes filter) fill(v api.Value, target reflect.Value) {
	isVector := target.Type() == reflect.TypeFor[api.Vec2]() || target.Type() == reflect.TypeFor[api.Vec3]()
	switch {
	case target.Kind() == reflect.Interface:
		if block, ok := takes.makeBlock(v, target.Type()); ok {
			target.Set(block)
		}
	case target.Kind() == reflect.Struct && v.Kind == api.KindStruct && !isVector:
		for _, f := range v.Fields {
			field, ok := target.Type().FieldByName(string(f.Name))
			if !ok || !field.IsExported() || !takes(field, f.Value) {
				continue
			}
			fresh := reflect.New(field.Type).Elem()
			fresh.Set(target.FieldByIndex(field.Index))
			takes.fill(f.Value, fresh)
			target.FieldByIndex(field.Index).Set(fresh)
		}
	case target.Kind() == reflect.Slice && v.Kind == api.KindList && target.Type().Elem().Kind() == reflect.Interface:
		list := reflect.MakeSlice(target.Type(), 0, len(v.List))
		for _, item := range v.List {
			if block, ok := takes.makeBlock(item, target.Type().Elem()); ok {
				list = reflect.Append(list, block)
			}
		}
		target.Set(list)
	case target.Kind() == reflect.Slice && v.Kind == api.KindList:
		list := reflect.MakeSlice(target.Type(), len(v.List), len(v.List))
		for i, item := range v.List {
			takes.fill(item, list.Index(i))
		}
		target.Set(list)
	default:
		fresh := reflect.New(target.Type()).Elem()
		if into(v, fresh) == nil {
			target.Set(fresh)
		}
	}
}

// HoldsLists says if copies of a type share something.
func HoldsLists(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Slice, reflect.Interface: // a block can have a list
		return true
	case reflect.Struct:
		for field := range t.Fields() {
			if HoldsLists(field.Type) {
				return true
			}
		}
	}
	return false
}

// Separate gives the struct that ptr points to its own copies of all lists.
func Separate(ptr any) { separate(reflect.ValueOf(ptr).Elem()) }

func separate(v reflect.Value) {
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return
		}
		block := reflect.New(v.Elem().Type()).Elem()
		block.Set(v.Elem())
		separate(block)
		v.Set(block)
	case reflect.Slice:
		if v.IsNil() {
			return
		}
		if curve, ok := v.Interface().(api.Curve); ok {
			v.Set(reflect.ValueOf(curve.Clone())) // which is compiled, and much faster
			return
		}
		list := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		reflect.Copy(list, v)
		if HoldsLists(v.Type().Elem()) {
			for i := 0; i < list.Len(); i++ {
				separate(list.Index(i))
			}
		}
		v.Set(list)
	case reflect.Struct:
		for _, i := range listFields(v.Type()) {
			separate(v.Field(i))
		}
	}
}

// withLists remembers what listFields found, because entries of data are read often.
var withLists sync.Map // of the fields by reflect.Type

// listFields returns the places of the exported fields of a struct that hold lists.
func listFields(t reflect.Type) []int {
	if known, ok := withLists.Load(t); ok {
		return known.([]int)
	}
	var fields []int
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).IsExported() && HoldsLists(t.Field(i).Type) {
			fields = append(fields, i)
		}
	}
	withLists.Store(t, fields)
	return fields
}
