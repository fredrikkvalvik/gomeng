package api

import "errors"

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

// The components of the engine.
const (
	AnchorComponent       ComponentName = "Anchor"
	AreaComponent         ComponentName = "Area"
	ButtonComponent       ComponentName = "Button"
	CameraComponent       ComponentName = "Camera"
	Camera3DComponent     ComponentName = "Camera3D"
	DepthSortComponent    ComponentName = "DepthSort"
	FacingComponent       ComponentName = "Facing"
	FixedComponent        ComponentName = "Fixed"
	LightComponent        ComponentName = "Light"
	MenuComponent         ComponentName = "Menu"
	ModelComponent        ComponentName = "Model"
	PanelComponent        ComponentName = "Panel"
	ProjectionComponent   ComponentName = "Projection"
	RealtimeComponent     ComponentName = "Realtime"
	ScriptComponent       ComponentName = "Script"
	ShadingComponent      ComponentName = "Shading"
	ShapeComponent        ComponentName = "Shape"
	SpriteComponent       ComponentName = "Sprite"
	StackComponent        ComponentName = "Stack"
	SurroundingsComponent ComponentName = "Surroundings"
	TextComponent         ComponentName = "Text"
	ThemeComponent        ComponentName = "Theme"
	TilemapComponent      ComponentName = "Tilemap"
	Transform3DComponent  ComponentName = "Transform3D"
	View3DComponent       ComponentName = "View3D"
	WindowComponent       ComponentName = "Window"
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

// FieldName is the name of a Field: that of a field of a struct, as it is in Go, or a key of a
// map. In files, those of structs begin with a small letter.
type FieldName string

// NoField is for when no field is meant.
const NoField FieldName = ""

// The fields that the engine and the editor treat in their own way.
const (
	PositionField FieldName = "Position" // of a Transform and a Transform3D, like the next two
	RotationField FieldName = "Rotation"
	ScaleField    FieldName = "Scale"
	NameField     FieldName = "Name"   // of a Script; it also stands for the name of an entity
	FieldsField   FieldName = "Fields" // of a Script, with those of its struct
	LayerField    FieldName = "Layer"
	HiddenField   FieldName = "Hidden"
	TintField     FieldName = "Tint"
	SizeField     FieldName = "Size"
	RowsField     FieldName = "Rows"   // of a Tilemap
	HeightField   FieldName = "Height" // of a Camera3D
	FileField     FieldName = "File"   // of a Model

	// Of a Sprite.
	ImageField     FieldName = "Image"
	SheetField     FieldName = "Sheet"
	AnimationField FieldName = "Animation"
	FrameField     FieldName = "Frame"

	// Of a sheet, and of its animations.
	AnimationsField FieldName = "Animations"
	GroupsField     FieldName = "Groups"
	FirstField      FieldName = "First"
	FramesField     FieldName = "Frames"

	// Of the settings of a game.
	StartField        FieldName = "Start"
	GlobalField       FieldName = "Global"
	PlayerFolderField FieldName = "PlayerFolder"

	// EntityField is the only field of an EntityRef in files.
	EntityField FieldName = "Entity"

	// Of a CurvePoint. A value of a placed template is a value in files too.
	AtField     FieldName = "At"
	ValueField  FieldName = "Value"
	CornerField FieldName = "Corner"

	// Of the PreviewScript, which the engine tells what the editor asks for.
	TableField      FieldName = "Table"
	KeyField        FieldName = "Key"
	MovedField      FieldName = "Moved"
	RememberedField FieldName = "Remembered"
	SelectionField  FieldName = "Selection"
	ChangedField    FieldName = "Changed"
)

// NewFieldName returns the name in a text. Any text can be the key of a map, so only a struct
// knows if it has such a field.
func NewFieldName(text string) FieldName { return FieldName(text) }

// IsSet says if it is the name of any field.
func (n FieldName) IsSet() bool { return n != NoField }
