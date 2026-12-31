package api

import (
	"fmt"
	"math"
)

// DataTable is what a file in the directory data holds: entries of one type.
type DataTable struct {
	Name    string // of the file, without .toml
	Entries []DataEntry
}

// DataEntry is one entry, such as one enemy. It has only the fields that are in
// the file.
type DataEntry struct {
	Key    string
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
	Name   string  // of its DataTable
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
const PreviewScript = "(preview)"

// PreviewHandle is a place in a preview that the user can drag.
type PreviewHandle struct {
	Name  string
	Place Vec3 // without a Z in 2D
	Is3D  bool
}

// ScriptType is what the fields of a script can hold.
type ScriptType struct {
	Name string
	// Fields has only those that can be described. A map, for example, cannot.
	Fields  []FieldShape
	Tools   []ToolType
	Overlay bool   // it has one
	In      string // its Go struct, as in a FieldShape, for the editor to find its comment
}

// StructShape has the fields of a struct type, in the order of the code.
type StructShape struct{ Fields []FieldShape }

// FieldShape describes one field.
type FieldShape struct {
	Name  string
	Shape Shape
	Gizmo string // how the editor shows the field in the scene, or empty
	// Around is for a GizmoSize: the field with the place that is in its middle, counted inside
	// the entity like the size, or empty for the entity itself.
	Around string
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
	Name   string // of its Go type with that of its package, such as physics2d.Body
	Fields []FieldShape
	Fresh  []Field // what a new one has, in the order of Fields
	In     string  // its Go struct, as in a FieldShape, for the editor to find its comment
	Icon   string  // what Lucide calls it; empty for none
}

// The gizmos that a field can have. They are in units, except for GizmoPixels. That one is for
// components of the engine, and no tag can ask for it: 0 there follows what the entity shows.
const (
	GizmoRadius = "radius" // a circle around the entity
	GizmoBox    = "box"    // how far something reaches to each side of the entity
	GizmoPoint  = "point"  // a place, relative to the entity
	GizmoSize   = "size"   // from side to side, turned and scaled like the entity
	GizmoPixels = "pixels" // the same in pixels
)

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
const BlockKindField = "Kind"
