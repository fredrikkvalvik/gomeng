package scene

// EntityName is what people call an entity.
//
//gomeng:text
type EntityName string

// ComponentName is the name of a type in the Catalogue. Packages of games have more of them, so
// only those are here that the engine or the editor treats in its own way.
type ComponentName string

// The components that something else depends on.
const (
	ScriptComponent      ComponentName = "Script"
	Transform3DComponent ComponentName = "Transform3D"
)

// FieldName is the name of a field of a component, a script or a Transform, as it is in Go.
type FieldName string

// The fields that say where an entity is. A Transform and a Transform3D both have them.
const (
	PositionField FieldName = "Position"
	RotationField FieldName = "Rotation"
	ScaleField    FieldName = "Scale"
)

// NameField stands for the name of an entity in an OwnField.
const NameField FieldName = "Name"
