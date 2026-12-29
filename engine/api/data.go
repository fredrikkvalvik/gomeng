package api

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
	Fields []FieldShape
	Tools  []ToolType
}

// StructShape has the fields of a struct type, in the order of the code.
type StructShape struct{ Fields []FieldShape }

// FieldShape describes one field.
type FieldShape struct {
	Name  string
	Shape Shape
	Gizmo string // how the editor shows the field in the scene, or empty
	File  string // the kind of file that the field has the path of, such as FileImage, or empty
}

// The gizmos that a field can have. GizmoSize is for components: it is in pixels, and
// the others are in units.
const (
	GizmoRadius = "radius" // a circle around the entity
	GizmoBox    = "box"    // how far something reaches to each side of the entity
	GizmoPoint  = "point"  // a place, relative to the entity
	GizmoSize   = "size"   // the width and height of what is around the entity
)

// The kinds of files that a field can hold the path of. A string field says which with
// a tag, such as `file:"image"`, and the editor then offers those files. Package
// filekind says which files are of which kind.
const (
	FileImage = "image"
	FileModel = "model"
	FileSound = "sound"
	FileFont  = "font"
	// FileTemplate is for the name of a template, as Spawn takes it, and not for a path.
	FileTemplate = "template"
)

// Shape says which values fit.
type Shape struct {
	Kind     Kind
	Vec2     bool   // a KindList that is a Vec2
	Vec3     bool   // a KindList that is a Vec3
	Bits     int    // of a KindInt or KindFloat that is smaller than usual
	Unsigned bool   // a KindInt that cannot be less than 0
	Item     *Shape // of every other KindList; see Numbers
	Struct   int    // of a KindStruct: index in Types.Structs
	Curve    bool   // a KindList that is a Curve
	// Trajectory is for a KindStruct that is one.
	Trajectory bool
	Tools      []ToolType // of a KindStruct
	Block      int        // of a KindStruct that is a block: index in Types.Blocks, from 1
	RefersTo   string     // of a KindString that is a key: the name of the DataTable
	Choices    []string   // of a KindString that can only be one of these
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
