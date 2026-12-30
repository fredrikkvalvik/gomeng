package value

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Reference is a string type that holds the key of an entry of data.
type Reference interface{ RefersTo() reflect.Type }

// FileRef is a string type that names a file of some kind.
type FileRef interface{ FileKind() string }

// Chooser is a string type that can only have some values.
type Chooser interface{ Choices() []string }

// noData means that a Reference refers to a type that is not registered as data.
type noData struct{ typ reflect.Type }

func (e noData) Error() string {
	if _, ok := reflect.New(e.typ).Elem().Interface().(FileRef); ok {
		return fmt.Sprintf("a file needs no Ref: use %s", e.typ.Name())
	}
	return fmt.Sprintf("it refers to %s, which is not registered as data", e.typ.Name())
}

// Shapes describes types. It is stricter than Of: data has to fit in tables, and
// tell its fields apart.
type Shapes struct {
	Structs []api.StructShape
	Blocks  []api.BlockShape
	// Problems has the tags and references that have no effect.
	Problems []string
	// ToolsOf returns the tools for a struct type. It can be nil.
	ToolsOf func(reflect.Type) []api.ToolType

	known    map[reflect.Type]int    // index in Structs
	blocks   map[reflect.Type]int    // what Shape.Block is
	names    map[reflect.Type]string // of the types that a Reference can refer to
	noBlocks bool
}

// NewShapes returns an empty Shapes. names are the data tables that there are.
func NewShapes(names map[reflect.Type]string) *Shapes {
	return &Shapes{known: map[reflect.Type]int{}, blocks: map[reflect.Type]int{}, names: names}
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
	if t == reflect.TypeOf(api.Vec2{}) {
		return api.Shape{Kind: api.KindList, Vec2: true}, nil
	}
	if t == reflect.TypeOf(api.Vec3{}) {
		return api.Shape{Kind: api.KindList, Vec3: true}, nil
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
		return api.Shape{Kind: api.KindList, Item: &item, Curve: t == reflect.TypeOf(api.Curve{})}, err
	case reflect.Struct:
		return s.ofStruct(t)
	case reflect.Interface:
		return s.ofBlock(t)
	case reflect.Map:
		return api.Shape{}, fmt.Errorf("a map cannot be in data: use a list of structs")
	}
	return api.Shape{}, fmt.Errorf("a %s cannot be in data", t.Kind())
}

func (s *Shapes) ofString(t reflect.Type) (api.Shape, error) {
	shape := api.Shape{Kind: api.KindString}
	switch x := reflect.New(t).Elem().Interface().(type) {
	case Reference:
		name, ok := s.names[x.RefersTo()]
		if !ok {
			return shape, noData{x.RefersTo()}
		}
		shape.RefersTo = name
	case FileRef:
		switch kind := x.FileKind(); kind {
		case api.FileImage, api.FileModel, api.FileSound, api.FileFont, api.FileTemplate, api.FileScene:
			shape.File = kind
		default:
			problem := fmt.Sprintf("%s: there is no kind of file %q", t.Name(), kind)
			if !slices.Contains(s.Problems, problem) { // one is enough for all fields of the type
				s.Problems = append(s.Problems, problem)
			}
		}
	case Chooser:
		shape.Choices = x.Choices()
	}
	return shape, nil
}

func (s *Shapes) ofStruct(t reflect.Type) (api.Shape, error) {
	shape := api.Shape{Kind: api.KindStruct, Sprite: t == reflect.TypeOf(api.Sprite{})}
	if s.ToolsOf != nil {
		shape.Tools = s.ToolsOf(t)
	}
	if at, ok := s.known[t]; ok {
		shape.Struct = at
		return shape, nil
	}
	at := len(s.Structs)
	s.known[t] = at // before its fields, because they can hold it again
	s.Structs = append(s.Structs, api.StructShape{})
	shape.Struct = at
	var fields []api.FieldShape
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous {
			return shape, fmt.Errorf("field %s: a struct in data cannot embed another", f.Name)
		}
		if !f.IsExported() {
			continue
		}
		inner, err := s.Of(f.Type)
		if err != nil {
			return shape, fmt.Errorf("field %s: %w", f.Name, err)
		}
		fields = append(fields, api.FieldShape{Name: f.Name, Shape: inner, Gizmo: s.gizmoOf(t, f, inner)})
	}
	s.Structs[at] = api.StructShape{Fields: fields}
	return shape, nil
}

// FieldsOf describes the exported fields of a struct type, and leaves out those
// that cannot be described. Blocks are for data only, so those are left out too.
func (s *Shapes) FieldsOf(t reflect.Type) []api.FieldShape {
	s.noBlocks = true
	defer func() { s.noBlocks = false }()
	var fields []api.FieldShape
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() || f.Anonymous {
			continue
		}
		before := len(s.Structs)
		shape, err := s.Of(f.Type)
		if err == nil {
			fields = append(fields, api.FieldShape{Name: f.Name, Shape: shape, Gizmo: s.gizmoOf(t, f, shape)})
			continue
		}
		if wrong := (noData{}); errors.As(err, &wrong) {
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
func Fill(ptr any, fields []api.Field) error {
	s, err := structOf(ptr)
	if err != nil {
		return err
	}
	fill(api.Value{Kind: api.KindStruct, Fields: fields}, s)
	return nil
}

func fill(v api.Value, target reflect.Value) {
	isVector := target.Type() == reflect.TypeOf(api.Vec2{}) || target.Type() == reflect.TypeOf(api.Vec3{})
	switch {
	case target.Kind() == reflect.Interface:
		if block, ok := makeBlock(v, target.Type()); ok {
			target.Set(block)
		}
	case target.Kind() == reflect.Struct && v.Kind == api.KindStruct && !isVector:
		for _, f := range v.Fields {
			field, ok := target.Type().FieldByName(f.Name)
			if !ok || !field.IsExported() {
				continue
			}
			fresh := reflect.New(field.Type).Elem()
			fresh.Set(target.FieldByName(f.Name))
			fill(f.Value, fresh)
			target.FieldByName(f.Name).Set(fresh)
		}
	case target.Kind() == reflect.Slice && v.Kind == api.KindList && target.Type().Elem().Kind() == reflect.Interface:
		list := reflect.MakeSlice(target.Type(), 0, len(v.List))
		for _, item := range v.List {
			if block, ok := makeBlock(item, target.Type().Elem()); ok {
				list = reflect.Append(list, block)
			}
		}
		target.Set(list)
	case target.Kind() == reflect.Slice && v.Kind == api.KindList:
		list := reflect.MakeSlice(target.Type(), len(v.List), len(v.List))
		for i, item := range v.List {
			fill(item, list.Index(i))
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
		for i := 0; i < t.NumField(); i++ {
			if HoldsLists(t.Field(i).Type) {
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
