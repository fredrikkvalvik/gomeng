package api

// Kind says which part of a Value is in use.
type Kind int

// The zero Kind means there is no value.
const (
	KindBool Kind = iota + 1
	KindInt
	KindFloat
	KindString
	KindList
	KindStruct
	KindEntity // the ID of an entity, in String
)

// Value is a piece of data that describes itself, so code that does not know
// the Go type behind it can still store, show and edit it. Package value
// converts to and from Go types.
type Value struct {
	Kind   Kind
	Bool   bool
	Int    int64
	Float  float64
	String string
	List   []Value
	Fields []Field
}

// Field is one named value: a field of a script, a component or a struct.
type Field struct {
	Name  FieldName
	Value Value
}
