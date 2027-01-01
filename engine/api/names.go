package api

import (
	"errors"
	"strings"
)

// EntityID says which entity is meant, for the engine, the editor, files and messages. It never
// changes. Scripts and fields have an EntityRef, which no text fits in.
type EntityID string

// NoEntity is the ID that says that no entity is meant.
const NoEntity EntityID = ""

// NewEntityID returns the ID in a text from elsewhere.
func NewEntityID(text string) (EntityID, error) {
	if text == "" {
		return NoEntity, errors.New("an entity needs an ID")
	}
	return EntityID(text), nil
}

// MustEntityID is NewEntityID for a text that is an ID for sure.
func MustEntityID(text string) EntityID {
	id, err := NewEntityID(text)
	if err != nil {
		panic(err)
	}
	return id
}

// IsSet says if it is the ID of any entity.
func (id EntityID) IsSet() bool { return id != NoEntity }

// Ref returns what a script has to point to the entity.
func (id EntityID) Ref() EntityRef { return RefTo[EntityRef](string(id)) }

// ID returns the ID of the entity that a script or a field points to.
func (r EntityRef) ID() EntityID { return EntityID(r.name) }

// ComponentName is the name of a type of component. Scene files have it, so a name that changes
// breaks them. That of a type of a package has the name of the package, such as physics2d.Body.
type ComponentName string

// NoComponent is for what belongs to an entity itself, such as its Position.
const NoComponent ComponentName = ""

// The components of the engine that several packages treat in their own way. The catalogue in
// engine/scene has all of them.
const (
	AreaComponent        ComponentName = "Area"
	ButtonComponent      ComponentName = "Button"
	ModelComponent       ComponentName = "Model"
	ScriptComponent      ComponentName = "Script"
	SpriteComponent      ComponentName = "Sprite"
	TilemapComponent     ComponentName = "Tilemap"
	Transform3DComponent ComponentName = "Transform3D"
)

// NewComponentName returns the name in a text from elsewhere. Only a catalogue of components
// knows if there is such a type.
func NewComponentName(text string) (ComponentName, error) {
	if text == "" {
		return NoComponent, errors.New("a component needs the name of its type")
	}
	return ComponentName(text), nil
}

// MustComponentName is NewComponentName for a text that is a name for sure.
func MustComponentName(text string) ComponentName {
	name, err := NewComponentName(text)
	if err != nil {
		panic(err)
	}
	return name
}

// IsSet says if it is the name of any component.
func (n ComponentName) IsSet() bool { return n != NoComponent }

// ScriptName is what the method ScriptName of a script returns: scene files have it, as the Name
// of a component Script.
type ScriptName string

// NoScript is for what is no script.
const NoScript ScriptName = ""

// NewScriptName returns the name in a text. Only the game knows if it has such a script.
func NewScriptName(text string) ScriptName { return ScriptName(text) }

// IsSet says if it is the name of any script.
func (n ScriptName) IsSet() bool { return n != NoScript }

// ToolID says which tool or workbench of a game is meant.
type ToolID string

// NewToolID returns the ID in a text. Only the game knows if it has such a tool.
func NewToolID(text string) ToolID { return ToolID(text) }

// NoTool is the ID of no tool.
const NoTool ToolID = ""

// IsSet says if it is the ID of any tool.
func (id ToolID) IsSet() bool { return id != NoTool }

// ControlID says which control or mark of a tool is meant. It begins with those of its groups, and
// a slash after each.
type ControlID string

// NoControl is for an act that is not on a control or a mark, and for when no group is selected.
const NoControl ControlID = ""

// NewControlID returns the ID in a text. Only the tool knows if it shows such a control.
func NewControlID(text string) ControlID { return ControlID(text) }

// In returns the ID that it has in a group, or that of something to pick in a menu.
func (id ControlID) In(group ControlID) ControlID {
	return NewControlID(string(group) + "/" + string(id))
}

// IsIn says if it is the ID of something in a group.
func (id ControlID) IsIn(group ControlID) bool {
	return strings.HasPrefix(string(id), string(group)+"/")
}

// IsSet says if it is the ID of any control or mark.
func (id ControlID) IsSet() bool { return id != NoControl }

// MarkName is the name of something that the user can select with a tool, which is a handle, a spot
// or a row, or that of a handle in a preview. Unlike a ControlID, it is the same in all modes and
// panels of a workbench.
type MarkName string

// NoMark is for where no handle and no spot is.
const NoMark MarkName = ""

// NewMarkName returns the name in a text. What is selected can be gone, so any text can be one.
func NewMarkName(text string) MarkName { return MarkName(text) }

// IsSet says if it is the name of anything.
func (n MarkName) IsSet() bool { return n != NoMark }

// FieldName is the name of a Field: that of a field of a struct, as it is in Go, or a key of a
// map. In files, those of structs begin with a small letter.
type FieldName string

// NoField is for when no field is meant.
const NoField FieldName = ""

// The fields that several packages treat in their own way.
const (
	PositionField FieldName = "Position" // of a Transform and a Transform3D, like the next two
	RotationField FieldName = "Rotation"
	ScaleField    FieldName = "Scale"
	NameField     FieldName = "Name"   // of a Script; it also stands for the name of an entity
	FieldsField   FieldName = "Fields" // of a Script, with those of its struct
	SizeField     FieldName = "Size"
	RowsField     FieldName = "Rows" // of a Tilemap
	FileField     FieldName = "File" // of a Model
)

// NewFieldName returns the name in a text. Any text can be the key of a map, so only a struct
// knows if it has such a field.
func NewFieldName(text string) FieldName { return FieldName(text) }

// IsSet says if it is the name of any field.
func (n FieldName) IsSet() bool { return n != NoField }
