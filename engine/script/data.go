package script

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Ref points to an entry of data of type T, by its key, or to nothing. T is registered with
// RegisterData. As a field, it is a choice between the entries.
type Ref[T any] struct{ api.Named }

// refTo returns a reference to the entry with a key.
func refTo[T any](key string) (r Ref[T]) {
	_ = r.SetValue(api.Value{Kind: api.KindString, String: key}) // which only fails for another kind
	return r
}

// Get returns the entry, or false if there is none with that key. It is a copy, so changing it
// changes nothing else.
func (r Ref[T]) Get() (T, bool) {
	t := tableOf[T]()
	found, ok := t.entries[r.String()]
	if !ok {
		var none T
		return none, false
	}
	entry := found.(T)
	if t.shared {
		value.Separate(&entry)
	}
	return entry, true
}

// RefersTo makes it a Reference. Without a table, T is not registered as data.
func (r Ref[T]) RefersTo() api.RefKind {
	to := api.RefKind{What: api.RefData}
	if t := dataTables[typeOf[T]()]; t != nil {
		to.Table = t.name
	}
	return to
}

// DataType is T. The engine names it when it cannot be referred to.
func (r Ref[T]) DataType() reflect.Type { return typeOf[T]() }

// dataTable is all data of one type.
type dataTable struct {
	name    string
	typ     reflect.Type
	entries map[string]any
	keys    []string // in the order of the file
	shared  bool     // copies of an entry would share lists

	fresh func() ([]api.Field, error)
	entry func(fields []api.Field) (any, error)
}

var (
	dataTables = map[reflect.Type]*dataTable{}
	dataLoaded bool // it is not while the init functions run
)

// RegisterData makes a type of data available, from the file data/<name>.toml.
// Call it from init, once per type. fresh returns what an entry has where the
// file says nothing.
func RegisterData[T any](name string, fresh func() T) {
	typ := typeOf[T]()
	for _, t := range dataTables {
		if t.name == name {
			panic(fmt.Sprintf("script: two types of data are named %s: %s and %s", name, fullName(t.typ), fullName(typ)))
		}
	}
	if t, taken := dataTables[typ]; taken {
		panic("script: the types of data " + t.name + " and " + name + " are the same")
	}
	if typ.Kind() != reflect.Struct {
		panic("script: the type of data " + name + " is not a struct")
	}
	for other, create := range registry {
		if reflect.TypeOf(create()) == reflect.PointerTo(typ) {
			panic(bothKinds(typ, other, name))
		}
	}
	if _, taken := typ.FieldByName("Key"); taken {
		panic("script: the type of data " + name + " cannot have a field Key, because files have the key of an entry there")
	}
	dataTables[typ] = &dataTable{
		name:   name,
		typ:    typ,
		shared: value.HoldsLists(typ),
		fresh: func() ([]api.Field, error) {
			entry := fresh()
			return value.DataFields(&entry)
		},
		entry: func(fields []api.Field) (any, error) {
			entry := fresh()
			err := value.Fill(&entry, fields)
			return entry, err
		},
	}
}

// bothKinds is the problem with a type that is registered as a script and as data. A Ref to it
// could mean an entity or an entry.
func bothKinds(typ reflect.Type, script, table string) string {
	return fmt.Sprintf("script: %s is registered as the script %s and as the type of data %s: use two types", fullName(typ), script, table)
}

// RegisterBlock makes a kind of block available to data: a struct whose methods fit
// the interface that a field has as its type, or that its list is of. In a file, a
// block says which one it is, as in { kind = "name" }. Call it from init, once per type.
// fresh returns what one has where the file says nothing.
func RegisterBlock[T any](name string, fresh func() T) {
	err := value.RegisterBlock(name, typeOf[T](), func() any {
		block := fresh()
		return &block
	})
	if err != nil {
		panic("script: " + err.Error())
	}
}

func typeOf[T any]() reflect.Type { return reflect.TypeOf((*T)(nil)).Elem() }

func tableOf[T any]() *dataTable {
	if !dataLoaded {
		panic("script: data is not there yet: ask for it in a script, not in init or in a variable of the package")
	}
	t, ok := dataTables[typeOf[T]()]
	if !ok {
		var none T
		panic(fmt.Sprintf("script: %T is not registered with RegisterData", none))
	}
	return t
}

// AllData returns references to all entries, in the order of the file.
func AllData[T any]() []Ref[T] {
	var all []Ref[T]
	for _, key := range tableOf[T]().keys {
		all = append(all, refTo[T](key))
	}
	return all
}

// Types describes all registered types of data, and the fields of all scripts.
func (h *Host) Types() (types api.Types, err error) {
	defer catch(&err)
	var tables []*dataTable
	for _, t := range dataTables {
		tables = append(tables, t)
	}
	sort.Slice(tables, func(i, j int) bool { return tables[i].name < tables[j].name })
	shapes := value.NewShapes()
	shapes.ToolsOf = toolsOf
	var all []api.DataType
	for _, t := range tables {
		shape, err := shapes.Of(t.typ)
		if err != nil {
			return types, fmt.Errorf("type of data %s: %w", t.name, err)
		}
		if previews[t.typ] == nil {
			for _, f := range shapes.Structs[shape.Struct].Fields {
				if f.Gizmo != "" {
					shapes.Problems = append(shapes.Problems, fmt.Sprintf("%s.%s: the gizmo %s of data is only seen in a preview, see RegisterPreview", t.typ.Name(), f.Name, f.Gizmo))
				}
			}
		}
		if bench := workbenches[t.typ]; previews[t.typ] == nil && len(bench.modes) > 0 {
			shapes.Problems = append(shapes.Problems, fmt.Sprintf("the workbench %s: its modes are only seen on a preview, see RegisterPreview", bench.Name))
		}
		fresh, err := t.fresh()
		if err != nil {
			return types, fmt.Errorf("type of data %s: %w", t.name, err)
		}
		all = append(all, api.DataType{Name: t.name, Struct: shape.Struct, Fresh: fresh, Preview: previews[t.typ] != nil, Tools: shape.Tools, Workbench: workbenchOf(t.typ)})
	}
	for typ := range previews {
		if dataTables[typ] == nil {
			return types, fmt.Errorf("there is a preview for %s, but it is not registered with RegisterData", typ)
		}
	}
	for typ := range workbenches {
		if dataTables[typ] == nil {
			return types, fmt.Errorf("there is a workbench for %s, but it is not registered with RegisterData", typ)
		}
	}
	scripts, err := h.Names()
	if err != nil {
		return types, err
	}
	var described []api.ScriptType
	for _, name := range scripts {
		typ := reflect.TypeOf(registry[name]())
		if typ.Kind() == reflect.Pointer && typ.Elem().Kind() == reflect.Struct {
			described = append(described, api.ScriptType{Name: name, Fields: shapes.FieldsOf(typ.Elem()), Tools: toolsOf(typ.Elem())})
		}
	}
	return api.Types{Data: all, Scripts: described, Structs: shapes.Structs, Blocks: shapes.Blocks, Problems: shapes.Problems}, nil
}

// LoadData replaces all data. What does not fit is left out.
func (h *Host) LoadData(data []api.DataTable) (err error) {
	defer catch(&err)
	for _, t := range dataTables {
		entries, keys := map[string]any{}, []string{}
		for _, table := range data {
			if table.Name != t.name {
				continue
			}
			for _, e := range table.Entries {
				entry, err := t.entry(e.Fields)
				if err != nil {
					return fmt.Errorf("%s %s: %w", t.name, e.Key, err)
				}
				entries[e.Key] = entry
				keys = append(keys, e.Key)
			}
		}
		t.entries, t.keys = entries, keys
	}
	dataLoaded = true
	return nil
}
