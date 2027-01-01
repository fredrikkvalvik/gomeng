package value

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// blockKind is a struct type that a field of an interface type can hold in data.
type blockKind struct {
	name  string
	typ   reflect.Type
	fresh func() any // returns a pointer
}

// fits says if a field of an interface type can hold it. In that of a compiled package only the
// blocks of such packages can be, because the package has not heard of those of the game.
func (k blockKind) fits(t reflect.Type) bool {
	return k.typ.Implements(t) && (!api.IsCompiled(t.PkgPath()) || api.IsCompiled(k.typ.PkgPath()))
}

var blockKinds []blockKind // sorted by name

// RegisterBlock makes a kind of block known. fresh returns a pointer to one, with
// what it has where a file says nothing.
func RegisterBlock(name string, typ reflect.Type, fresh func() any) error {
	if typ.Kind() != reflect.Struct {
		return fmt.Errorf("the block %s is not a struct", name)
	}
	if _, taken := typ.FieldByName(string(api.BlockKindField)); taken {
		return fmt.Errorf("the block %s cannot have a field %s, because files have its name there", name, api.BlockKindField)
	}
	for _, k := range blockKinds {
		if k.name == name {
			return fmt.Errorf("two blocks are named %s", name)
		}
		if k.typ == typ {
			return fmt.Errorf("the blocks %s and %s have the same type", k.name, name)
		}
	}
	blockKinds = append(blockKinds, blockKind{name: name, typ: typ, fresh: fresh})
	sort.Slice(blockKinds, func(i, j int) bool { return blockKinds[i].name < blockKinds[j].name })
	return nil
}

// ofBlock describes an interface type, by the kinds that implement it.
func (s *Shapes) ofBlock(t reflect.Type) (api.Shape, error) {
	if s.inScene {
		return api.Shape{}, fmt.Errorf("only data can have blocks")
	}
	if t.NumMethod() == 0 {
		return api.Shape{}, fmt.Errorf("an interface without methods cannot be in data, because everything would fit it")
	}
	if at, ok := s.blocks[t]; ok {
		return api.Shape{Kind: api.KindStruct, Block: at}, nil
	}
	s.Blocks = append(s.Blocks, api.BlockShape{})
	at := len(s.Blocks) // from 1
	s.blocks[t] = at    // before its kinds, because they can hold it again
	shape := api.Shape{Kind: api.KindStruct, Block: at}
	var kinds []api.BlockKind
	for _, k := range blockKinds {
		if !k.fits(t) {
			if !k.typ.Implements(t) && reflect.PointerTo(k.typ).Implements(t) {
				return shape, fmt.Errorf("the block %s has methods with a pointer: write func (b %s) instead of func (b *%s)", k.name, k.typ.Name(), k.typ.Name())
			}
			continue
		}
		inner, err := s.ofStruct(k.typ)
		if err != nil {
			return shape, fmt.Errorf("block %s: %w", k.name, err)
		}
		fresh, err := DataFields(k.fresh())
		if err != nil {
			return shape, fmt.Errorf("block %s: %w", k.name, err)
		}
		kinds = append(kinds, api.BlockKind{Name: k.name, Struct: inner.Struct, Fresh: fresh})
	}
	s.Blocks[at-1] = api.BlockShape{Kinds: kinds}
	return shape, nil
}

// blockOf returns a block with its kind as a field, or nothing for an empty one.
func (r reader) blockOf(v reflect.Value) (api.Value, error) {
	if v.IsNil() {
		return api.Value{}, nil
	}
	v = v.Elem()
	for _, k := range blockKinds {
		if k.typ != v.Type() {
			continue
		}
		fields := []api.Field{{Name: api.BlockKindField, Value: api.Value{Kind: api.KindString, String: k.name}}}
		rest, err := r.fieldsOf(v)
		return api.Value{Kind: api.KindStruct, Fields: append(fields, rest...)}, err
	}
	return api.Value{}, fmt.Errorf("type %s is not registered as a block", v.Type())
}

// makeBlock returns the block that v describes, or false if none fits the interface.
func (takes filter) makeBlock(v api.Value, t reflect.Type) (block reflect.Value, ok bool) {
	for _, k := range blockKinds {
		if k.name == KindOf(v) && k.fits(t) {
			block := reflect.ValueOf(k.fresh()).Elem()
			takes.fill(v, block)
			return block, true
		}
	}
	return reflect.Value{}, false
}

// KindOf returns the name of a block's kind, or nothing if it has none.
func KindOf(block api.Value) string {
	for _, f := range block.Fields {
		if f.Name == api.BlockKindField {
			return f.Value.String
		}
	}
	return ""
}
