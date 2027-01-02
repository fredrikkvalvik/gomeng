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
//
// A package that calls Compile gives the references to its data a name, and others use that:
//
//	type EffectRef struct{ script.Ref[Effect] }
type Ref[T any] struct{ api.Named }

// TableName is the name of a type of data.
type TableName = api.TableName

// EntryKey says which entry of a type of data is meant, for a tool that makes one.
type EntryKey = api.EntryKey

// NewEntryKey returns the key in a text that a tool has put together. It can have a to z, digits,
// - and _.
func NewEntryKey(text string) EntryKey { return api.NewEntryKey(text) }

// refTo returns a reference to the entry with a key.
func refTo[T any](key EntryKey) (r Ref[T]) {
	if t := dataTables[typeOf[T]()]; t != nil && t.brought {
		panic(notNamed(t.typ))
	}
	_ = r.SetValue(api.Value{Kind: api.KindString, String: string(key)}) // which only fails for another kind
	return r
}

// notNamed is the problem with a Ref to the data of a package that calls Compile. In a dev
// build, the one of the scripts and the one of the package are two types.
func notNamed(typ reflect.Type) string {
	return fmt.Sprintf("script.Ref[%v] is only for the package of %s: use the reference that it has, such as type %sRef struct{ script.Ref[%s] }, and a function of it for all entries",
		typ, typ.Name(), typ.Name(), typ.Name())
}

// Get returns the entry, or false if there is none with that key. It is a copy, so changing it
// changes nothing else.
func (r Ref[T]) Get() (T, bool) {
	t := tableOf[T]()
	found, ok := entriesOf(t).ByKey[api.NewEntryKey(r.String())]
	if !ok {
		var none T
		return none, false
	}
	entry, ok := found.(T)
	if !ok {
		panic(tooSoon) // these are the entries of the scripts that are about to be replaced
	}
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

// dataTable is a type of data. A GameData has the entries.
type dataTable struct {
	name    TableName
	typ     reflect.Type
	by      any  // a function of who has registered it
	brought bool // by a compiled package, see takeOver
	shared  bool // copies of an entry would share lists

	fresh func() ([]api.Field, error)
	entry func(fields []api.Field) (any, error)
}

var dataTables = map[reflect.Type]*dataTable{}

// RegisterData makes a type of data available, from the file data/<name>.toml.
// Call it from init, once per type. fresh returns what an entry has where the
// file says nothing.
func RegisterData[T any](name TableName, fresh func() T) {
	addTable(&dataTable{
		name: name,
		typ:  typeOf[T](),
		by:   fresh,
		fresh: func() ([]api.Field, error) {
			entry := fresh()
			return value.DataFields(&entry)
		},
		entry: func(fields []api.Field) (any, error) {
			entry := fresh()
			err := value.Fill(&entry, fields)
			return entry, err
		},
	})
}

func addTable(added *dataTable) {
	name, typ := added.name, added.typ
	for _, t := range dataTables {
		if t.name == name {
			panic(fmt.Sprintf("script: two types of data are named %s: %s and %s", name, fullName(t.typ), fullName(typ)))
		}
	}
	if t, taken := dataTables[typ]; taken {
		panic(fmt.Sprintf("script: the types of data %s and %s are the same", t.name, name))
	}
	if typ.Kind() != reflect.Struct {
		panic(fmt.Sprintf("script: the type of data %s is not a struct", name))
	}
	for other, create := range registry {
		if reflect.TypeOf(create()) == reflect.PointerTo(typ) {
			panic(bothKinds(typ, other, name))
		}
	}
	if _, taken := typ.FieldByName("Key"); taken {
		panic(fmt.Sprintf("script: the type of data %s cannot have a field Key, because files have the key of an entry there", name))
	}
	added.shared = value.HoldsLists(typ)
	dataTables[typ] = added
}

// bothKinds is the problem with a type that is registered as a script and as data. A Ref to it
// could mean an entity or an entry.
func bothKinds(typ reflect.Type, script api.ScriptName, table TableName) string {
	return fmt.Sprintf("script: %s is registered as the script %s and as the type of data %s: use two types", fullName(typ), script, table)
}

// RegisterBlock makes a kind of block available to data: a struct whose methods fit
// the interface that a field has as its type, or that its list is of. In a file, a
// block says which one it is, as in { kind = "name" }. Call it from init, once per type.
// fresh returns what one has where the file says nothing.
func RegisterBlock[T any](name string, fresh func() T) {
	addBlock(block{name: name, typ: typeOf[T](), by: fresh, fresh: func() any {
		one := fresh()
		return &one
	}})
}

// block is a kind of block.
type block struct {
	name  string
	typ   reflect.Type
	by    any // a function of who has registered it
	fresh func() any
}

var blocks []block

func addBlock(b block) {
	if err := value.RegisterBlock(b.name, b.typ, b.fresh); err != nil {
		panic("script: " + err.Error())
	}
	blocks = append(blocks, b)
}

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func tableOf[T any]() *dataTable {
	t, ok := dataTables[typeOf[T]()]
	if !ok {
		var none T
		panic(fmt.Sprintf("script: %T is not registered with RegisterData", none))
	}
	return t
}

// entriesOf returns the entries of a type in the game that runs now.
func entriesOf(t *dataTable) api.Entries {
	entries, ok := api.DataInUse().Tables[t.name]
	if !ok {
		panic(tooSoon)
	}
	return entries
}

const tooSoon = "script: data is not there yet: ask for it in a script, not in init or in a variable of the package"

// AllData returns references to all entries, in the order of the file.
func AllData[T any]() []Ref[T] {
	t := tableOf[T]()
	if t.brought {
		panic(notNamed(t.typ))
	}
	var all []Ref[T]
	for _, key := range entriesOf(t).Keys {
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
				if f.Gizmo != api.NoGizmo {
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
		made := registry[name]()
		typ := reflect.TypeOf(made)
		if typ.Kind() == reflect.Pointer && typ.Elem().Kind() == reflect.Struct {
			described = append(described, api.ScriptType{Name: name, Fields: shapes.FieldsOf(typ.Elem()), Tools: toolsOf(typ.Elem()), Overlay: hasOverlay(made), Preview: hasPreview(made), In: value.NameOf(typ.Elem())})
		}
	}
	return api.Types{Data: all, Scripts: described, Structs: shapes.Structs, Blocks: shapes.Blocks, Problems: shapes.Problems}, nil
}

// readEntry is an entry of data as its type, and the fields that it was made from.
type readEntry struct {
	fields []api.Field
	entry  any
}

// LoadData replaces all data of this host. What does not fit is left out. An entry with the
// same fields as before is not made again: interpreted code takes long for a lot of data, and
// an edit changes only one entry of it.
func (h *Host) LoadData(data []api.DataTable) (err error) {
	defer catch(&err)
	all, read := map[TableName]api.Entries{}, map[api.DataID]readEntry{}
	for _, t := range dataTables {
		entries, keys := map[EntryKey]any{}, []EntryKey{}
		for _, table := range data {
			if table.Name != t.name {
				continue
			}
			for _, e := range table.Entries {
				id := api.DataID{Table: t.name, Key: e.Key}
				one, known := h.read[id]
				if !known || !reflect.DeepEqual(one.fields, e.Fields) {
					entry, err := t.entry(e.Fields)
					if err != nil {
						return fmt.Errorf("%s %s: %w", t.name, e.Key, err)
					}
					one = readEntry{e.Fields, entry}
				}
				read[id] = one
				entries[e.Key] = one.entry
				keys = append(keys, e.Key)
			}
		}
		all[t.name] = api.Entries{ByKey: entries, Keys: keys}
	}
	h.data.Tables, h.read = all, read
	for _, in := range h.live {
		if in.preview != nil {
			in.preview.changed = true
		}
	}
	return nil
}

// UseData makes the data of this host the one that references find.
func (h *Host) UseData() error {
	api.UseData(h.data)
	return nil
}
