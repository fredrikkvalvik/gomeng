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
