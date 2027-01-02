package api

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// TableName is the name of a DataTable and of its type of data: that of the file, without .toml.
type TableName string

// NoTable is for when no table is meant.
const NoTable TableName = ""

// NewTableName returns the name in a text from elsewhere. Only the scripts of a game know if
// there is such a type of data.
func NewTableName(text string) TableName { return TableName(text) }

// IsSet says if it is the name of any table.
func (n TableName) IsSet() bool { return n != NoTable }

// EntryKey says which DataEntry of a table is meant. Scripts and fields have a reference, which
// no text fits in.
type EntryKey string

// NoKey is for when no entry is meant.
const NoKey EntryKey = ""

// NewEntryKey returns the key in a text from elsewhere. Only the table knows if it has such an
// entry. A new entry needs a key that Check allows.
func NewEntryKey(text string) EntryKey { return EntryKey(text) }

// IsSet says if it is the key of any entry.
func (k EntryKey) IsSet() bool { return k != NoKey }

// RefName returns what a field has for the entry. It is the reverse of RefKind.Entry.
func (k EntryKey) RefName() RefName { return RefName(k) }

// Check says what is wrong with a key. Keys are in code, scenes and saved games, so they are
// plain.
func (k EntryKey) Check() error {
	if !k.IsSet() {
		return errors.New("it has no key")
	}
	strange := func(r rune) bool { return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyz0123456789-_", r) }
	if strings.ContainsFunc(string(k), strange) {
		return fmt.Errorf("the key %q can only have a to z, digits, - and _", k)
	}
	return nil
}

// DataID says which entry is meant in all of the data.
type DataID struct {
	Table TableName
	Key   EntryKey
}

// Title is what messages call the entry.
func (id DataID) Title() string {
	if id.Table == SettingsTable {
		return "game settings"
	}
	return string(id.Table) + " " + string(id.Key)
}

// Kind returns the kind of references to the entries of a table.
func (n TableName) Kind() RefKind { return RefKind{What: RefData, Table: n} }

// DataTable is what a file in the directory data holds: entries of one type.
type DataTable struct {
	Name    TableName
	Entries []DataEntry
}

// DataEntry is one entry, such as one enemy. It has only the fields that are in
// the file.
type DataEntry struct {
	Key    EntryKey
	Fields []Field
}

// Types describes the types in a game's scripts that the editor makes forms for,
// as plain data.
type Types struct {
	Data    []DataType   // sorted by name
	Scripts []ScriptType // sorted by name
	// Components has those of packages. The editor knows those of the engine.
	Components []ComponentType
	Overlays   []OverlayType // sorted by name; those of the engine, of systems and of scripts
	// Structs has every struct type once, and shapes refer to it by index, because a
	// type can hold itself in a list.
	Structs []StructShape
	Blocks  []BlockShape // every interface that is a type of block, once
	// Problems says what in the code has no effect, such as a gizmo that does not exist.
	Problems []string
}

// DataType is one type of data.
type DataType struct {
	Name   TableName
	Struct int     // index in Types.Structs
	Fresh  []Field // what an entry has where the file says nothing
	// Preview says that the game can show an entry by itself.
	Preview bool
	Tools   []ToolType
	// Workbench is the window that the game has for an entry, or nil.
	Workbench *WorkbenchType
}

// PreviewScript is the name of the script that shows an entry of data, for the editor.
// It is in every game, but not among the names of its scripts. Its fields are those of
// preview in engine/script.
const PreviewScript ScriptName = "(preview)"

// PreviewHandle is a place in a preview that the user can drag.
type PreviewHandle struct {
	Name  MarkName
	Place Vec3 // without a Z in 2D
	Is3D  bool
}

// ScriptType is what the fields of a script can hold.
type ScriptType struct {
	Name ScriptName
	// Fields has only those that can be described. A map, for example, cannot.
	Fields  []FieldShape
	Tools   []ToolType
	Overlay bool   // it has one
	Preview bool   // it has one, for a scene that is not played
	In      string // its Go struct, as in a FieldShape, for the editor to find its comment
}

// StructShape has the fields of a struct type, in the order of the code.
type StructShape struct{ Fields []FieldShape }

// FieldShape describes one field.
type FieldShape struct {
	Name  FieldName
	Shape Shape
	Gizmo Gizmo
	// Around is for a GizmoSize: the field with the place that is in its middle, counted inside
	// the entity like the size, or empty for the entity itself.
	Around FieldName
	// Optional means that a reference can be empty, or those in a list. For all others that
	// is a mistake.
	Optional bool
	// Limits is for the number, or for each number of a vector. It is nil if it has none.
	Limits *Limits
	// Hidden is for a field of the engine that is only in the file. The editor does not show it.
	Hidden bool
	// In is the Go struct that the field is in, such as example.com/game/scripts.Enemy, for the
	// editor to find the comment of the field. A struct without a name is called after its field:
	// scripts.Enemy:Drops.
	In string
}

// Limits says between which values a number can be.
type Limits struct {
	Least, Most float64
	Above       bool // it has to be more than Least
	Whole       bool // it can only be a whole number, also in a field for others
}

// NoLimits is for numbers that can be anything.
func NoLimits() Limits { return Limits{Least: math.Inf(-1), Most: math.Inf(1)} }

// Allows says if a number is within the limits. NaN never is.
func (l Limits) Allows(number float64) bool {
	return number >= l.Least && number <= l.Most && !(l.Above && number == l.Least) && !(l.Whole && number != math.Trunc(number))
}

// String completes a sentence such as "Weight must be …".
func (l Limits) String() string {
	kind := "a number"
	if l.Whole {
		kind = "a whole number"
	}
	switch {
	case l.Above && math.IsInf(l.Most, 1):
		return fmt.Sprintf("%s more than %v", kind, l.Least)
	case l.Above:
		return fmt.Sprintf("%s more than %v, and %v at most", kind, l.Least, l.Most)
	case math.IsInf(l.Least, -1) && math.IsInf(l.Most, 1):
		return kind
	case math.IsInf(l.Most, 1):
		return fmt.Sprintf("%s from %v up", kind, l.Least)
	case math.IsInf(l.Least, -1):
		return fmt.Sprintf("%s of %v at most", kind, l.Most)
	}
	return fmt.Sprintf("%s from %v to %v", kind, l.Least, l.Most)
}

// ComponentType is a type of component that a package has registered.
type ComponentType struct {
	Name   ComponentName
	Fields []FieldShape
	Fresh  []Field // what a new one has, in the order of Fields
	In     string  // its Go struct, as in a FieldShape, for the editor to find its comment
	Icon   string  // what Lucide calls it; empty for none
}

// Gizmo says how the editor shows the value of a field next to its entity.
type Gizmo string

// The gizmos that a field can have. They are in units, except for GizmoPixels. That one is for
// components of the engine, and no tag can ask for it: 0 there follows what the entity shows.
const (
	NoGizmo     Gizmo = ""
	GizmoRadius Gizmo = "radius" // a circle around the entity
	GizmoBox    Gizmo = "box"    // how far something reaches to each side of the entity
	GizmoPoint  Gizmo = "point"  // a place, relative to the entity
	GizmoSize   Gizmo = "size"   // from side to side, turned and scaled like the entity
	GizmoPixels Gizmo = "pixels" // the same in pixels
)

// NewGizmo returns the gizmo that a tag asks for.
func NewGizmo(tag string) (Gizmo, error) {
	switch g := Gizmo(tag); g {
	case GizmoRadius, GizmoBox, GizmoPoint, GizmoSize:
		return g, nil
	default:
		return NoGizmo, fmt.Errorf("there is no gizmo %q", tag)
	}
}

// Shape says which values fit.
type Shape struct {
	Kind     Kind
	Vec2     bool       // a KindList that is a Vec2
	Vec3     bool       // a KindList that is a Vec3
	Bits     int        // of a KindInt or KindFloat that is smaller than usual
	Unsigned bool       // a KindInt that cannot be less than 0
	Item     *Shape     // of every other KindList; see Numbers
	Struct   int        // of a KindStruct: index in Types.Structs
	Curve    bool       // a KindList that is a Curve
	Sprite   bool       // a KindStruct that is a Sprite
	Tools    []ToolType // of a KindStruct
	Block    int        // of a KindStruct that is a block: index in Types.Blocks, from 1
	Refers   RefKind    // of a Reference: what it points to
	Choices  []string   // of a KindString that can only be one of these
	Color    bool       // a KindString that is a HexColor
}

// Numbers returns how many numbers a Vec2 or a Vec3 has, and 0 for anything else. Only a
// KindList for which it is 0 has an Item.
func (s Shape) Numbers() int {
	switch {
	case s.Vec2:
		return 2
	case s.Vec3:
		return 3
	}
	return 0
}

// BlockShape says which kinds of blocks fit an interface, sorted by name.
type BlockShape struct{ Kinds []BlockKind }

// BlockKind is a kind of block. It decides which fields the block has.
type BlockKind struct {
	Name   string
	Struct int     // index in Types.Structs
	Fresh  []Field // what one has where the file says nothing
}

// BlockKindField is the field of a block's Value that has the name of its kind.
const BlockKindField FieldName = "Kind"
