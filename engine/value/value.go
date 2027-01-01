// Package value converts Go data to and from api.Value. It is the one place
// that decides how fields of components and scripts are stored and edited.
//
// Like package script, it is interpreted in dev builds.
package value

import (
	"fmt"
	"math"
	"reflect"
	"sort"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Of converts v. A Vec2 becomes a list of two floats, a Vec3 one of three, and a map
// with string keys a struct. Pointers, functions, channels and interfaces have no
// Value and give an error.
func Of(v any) (api.Value, error) { return reader{}.of(reflect.ValueOf(v)) }

// Into stores v in the variable target points to. An int fits in a float, but
// no other kinds mix.
func Into(v api.Value, target any) error {
	return into(v, reflect.ValueOf(target).Elem())
}

// Fields reads the exported fields of the struct that ptr points to.
func Fields(ptr any) ([]api.Field, error) {
	s, err := structOf(ptr)
	if err != nil {
		return nil, err
	}
	return reader{}.fieldsOf(s)
}

// DataFields is Fields for an entry of data, which can have blocks.
func DataFields(ptr any) ([]api.Field, error) {
	s, err := structOf(ptr)
	if err != nil {
		return nil, err
	}
	return reader{blocks: true}.fieldsOf(s)
}

// reader turns Go values into Values.
type reader struct {
	blocks bool // an interface is a block; otherwise it has no Value
}

// SetField sets one exported field of the struct that ptr points to. If v does
// not fit, the field keeps its value.
func SetField(ptr any, name api.FieldName, v api.Value) error {
	s, err := structOf(ptr)
	if err != nil {
		return err
	}
	return setField(s, name, v)
}

func structOf(ptr any) (reflect.Value, error) {
	v := reflect.ValueOf(ptr)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("%T is not a pointer to a struct", ptr)
	}
	return v.Elem(), nil
}

func (r reader) fieldsOf(s reflect.Value) ([]api.Field, error) {
	var fields []api.Field
	for i := 0; i < s.NumField(); i++ {
		f := s.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		v, err := r.of(s.Field(i))
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", f.Name, err)
		}
		fields = append(fields, api.Field{Name: api.NewFieldName(f.Name), Value: v})
	}
	return fields, nil
}

func setField(s reflect.Value, name api.FieldName, v api.Value) error {
	f, ok := s.Type().FieldByName(string(name))
	if !ok || !f.IsExported() {
		return fmt.Errorf("there is no field %s", name)
	}
	fresh := reflect.New(f.Type).Elem()
	if err := into(v, fresh); err != nil {
		return fmt.Errorf("field %s: %w", name, err)
	}
	s.FieldByIndex(f.Index).Set(fresh)
	return nil
}

func (r reader) of(v reflect.Value) (api.Value, error) {
	if !v.IsValid() {
		return api.Value{}, fmt.Errorf("nil has no value")
	}
	if r.blocks && v.Kind() == reflect.Interface {
		return r.blockOf(v)
	}
	switch x := v.Interface().(type) {
	case api.Value:
		return x, nil
	case reference:
		return x.Value(), nil
	case api.Vec2:
		return api.Value{Kind: api.KindList, List: []api.Value{
			{Kind: api.KindFloat, Float: x.X},
			{Kind: api.KindFloat, Float: x.Y},
		}}, nil
	case api.Vec3:
		return api.Value{Kind: api.KindList, List: []api.Value{
			{Kind: api.KindFloat, Float: x.X},
			{Kind: api.KindFloat, Float: x.Y},
			{Kind: api.KindFloat, Float: x.Z},
		}}, nil
	case api.Curve:
		return ofCurve(x), nil
	}
	switch v.Kind() {
	case reflect.Bool:
		return api.Value{Kind: api.KindBool, Bool: v.Bool()}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return api.Value{Kind: api.KindInt, Int: v.Int()}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > math.MaxInt64 {
			return api.Value{}, fmt.Errorf("%d is too large", v.Uint())
		}
		return api.Value{Kind: api.KindInt, Int: int64(v.Uint())}, nil
	case reflect.Float32, reflect.Float64:
		return api.Value{Kind: api.KindFloat, Float: v.Float()}, nil
	case reflect.String:
		return api.Value{Kind: api.KindString, String: v.String()}, nil
	case reflect.Slice, reflect.Array:
		// Yaegi copies a slice inside a compiled struct for every append, so a long list
		// is built outside of the Value.
		var items []api.Value
		for i := 0; i < v.Len(); i++ {
			item, err := r.of(v.Index(i))
			if err != nil {
				return api.Value{}, fmt.Errorf("item %d: %w", i, err)
			}
			items = append(items, item)
		}
		return api.Value{Kind: api.KindList, List: items}, nil
	case reflect.Struct:
		fields, err := r.fieldsOf(v)
		return api.Value{Kind: api.KindStruct, Fields: fields}, err
	case reflect.Map:
		return r.ofMap(v)
	}
	return api.Value{}, fmt.Errorf("type %s has no value", v.Type())
}

// reference is what all references can do. It is not api.Reference, because interpreted types
// have to fit it too.
type reference interface {
	RefersTo() api.RefKind
	Value() api.Value
}

// settable is a pointer to a reference.
type settable interface{ SetValue(v api.Value) error }

// ofCurve leaves out what most points are not, so that files stay short.
func ofCurve(c api.Curve) api.Value {
	const (
		at     api.FieldName = "At"
		level  api.FieldName = "Value"
		corner api.FieldName = "Corner"
	)
	var points []api.Value
	for _, p := range c {
		fields := []api.Field{
			{Name: at, Value: api.Value{Kind: api.KindFloat, Float: p.At}},
			{Name: level, Value: api.Value{Kind: api.KindFloat, Float: p.Value}},
		}
		if p.Corner {
			fields = append(fields, api.Field{Name: corner, Value: api.Value{Kind: api.KindBool, Bool: true}})
		}
		points = append(points, api.Value{Kind: api.KindStruct, Fields: fields})
	}
	return api.Value{Kind: api.KindList, List: points}
}

func (r reader) ofMap(v reflect.Value) (api.Value, error) {
	if !isKey(v.Type().Key()) {
		return api.Value{}, fmt.Errorf("type %s has no value: its keys are neither strings nor references", v.Type())
	}
	// Sort before storing the slice in a Value: Yaegi loses changes made in place
	// to a slice inside a compiled struct.
	var fields []api.Field
	for _, key := range v.MapKeys() {
		item, err := r.of(v.MapIndex(key))
		name := key.String()
		if r, ok := key.Interface().(reference); ok {
			name = r.Value().String
		}
		if err != nil {
			return api.Value{}, fmt.Errorf("key %s: %w", name, err)
		}
		fields = append(fields, api.Field{Name: api.NewFieldName(name), Value: item})
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	return api.Value{Kind: api.KindStruct, Fields: fields}, nil
}

// isKey says if the keys of a map can be of a type.
func isKey(t reflect.Type) bool { return t.Kind() == reflect.String || isReference(t) }

func isReference(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	_, ok := reflect.New(t).Elem().Interface().(reference)
	return ok
}

func into(v api.Value, target reflect.Value) error {
	if isReference(target.Type()) {
		if err := target.Addr().Interface().(settable).SetValue(v); err != nil {
			return fmt.Errorf("%s does not fit in %s", describe(v), target.Type())
		}
		return nil
	}
	switch target.Interface().(type) {
	case api.Value:
		target.Set(reflect.ValueOf(v))
		return nil
	case api.Vec2:
		var xy [2]float64
		if err := Into(v, &xy); err != nil {
			return err
		}
		target.Set(reflect.ValueOf(api.Vec2{X: xy[0], Y: xy[1]}))
		return nil
	case api.Vec3:
		var xyz [3]float64
		if err := Into(v, &xyz); err != nil {
			return err
		}
		target.Set(reflect.ValueOf(api.Vec3{X: xyz[0], Y: xyz[1], Z: xyz[2]}))
		return nil
	}
	switch target.Kind() {
	case reflect.Bool:
		if v.Kind == api.KindBool {
			target.SetBool(v.Bool)
			return nil
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Kind == api.KindInt && !target.OverflowInt(v.Int) {
			target.SetInt(v.Int)
			return nil
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Kind == api.KindInt && v.Int >= 0 && !target.OverflowUint(uint64(v.Int)) {
			target.SetUint(uint64(v.Int))
			return nil
		}
	case reflect.Float32, reflect.Float64:
		if v.Kind == api.KindFloat && !target.OverflowFloat(v.Float) {
			target.SetFloat(v.Float)
			return nil
		}
		if v.Kind == api.KindInt {
			target.SetFloat(float64(v.Int))
			return nil
		}
	case reflect.String:
		if v.Kind == api.KindString {
			target.SetString(v.String)
			return nil
		}
	case reflect.Slice:
		if v.Kind == api.KindList {
			target.Set(reflect.MakeSlice(target.Type(), len(v.List), len(v.List)))
			return intoItems(v.List, target)
		}
	case reflect.Array:
		if v.Kind == api.KindList && len(v.List) == target.Len() {
			return intoItems(v.List, target)
		}
	case reflect.Struct:
		if v.Kind == api.KindStruct {
			for _, f := range v.Fields {
				if err := setField(target, f.Name, f.Value); err != nil {
					return err
				}
			}
			return nil
		}
	case reflect.Map:
		if v.Kind == api.KindStruct && isKey(target.Type().Key()) {
			return intoMap(v.Fields, target)
		}
	}
	return fmt.Errorf("%s does not fit in %s", describe(v), target.Type())
}

func intoItems(items []api.Value, target reflect.Value) error {
	for i, item := range items {
		if err := into(item, target.Index(i)); err != nil {
			return fmt.Errorf("item %d: %w", i, err)
		}
	}
	return nil
}

func intoMap(fields []api.Field, target reflect.Value) error {
	t := target.Type()
	target.Set(reflect.MakeMap(t))
	for _, f := range fields {
		item := reflect.New(t.Elem()).Elem()
		if err := into(f.Value, item); err != nil {
			return fmt.Errorf("key %s: %w", f.Name, err)
		}
		key := reflect.New(t.Key()).Elem()
		name := api.Value{Kind: api.KindString, String: string(f.Name)}
		if r, ok := key.Interface().(reference); ok {
			name = r.RefersTo().Value(api.NewRefName(name.String))
		}
		if err := into(name, key); err != nil {
			return err
		}
		target.SetMapIndex(key, item)
	}
	return nil
}

// describe names a value in an error message.
func describe(v api.Value) string {
	switch v.Kind {
	case api.KindBool:
		return fmt.Sprintf("bool %t", v.Bool)
	case api.KindInt:
		return fmt.Sprintf("int %d", v.Int)
	case api.KindFloat:
		return fmt.Sprintf("float %v", v.Float)
	case api.KindString:
		return fmt.Sprintf("string %q", v.String)
	case api.KindList:
		return fmt.Sprintf("a list of %d", len(v.List))
	case api.KindStruct:
		return "a struct"
	case api.KindEntity:
		return "an entity"
	}
	return "no value"
}
