package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// These are the components that Get and Set know.
type (
	// Sprite shows an image, or plays an animation of a Sheet.
	Sprite = api.Sprite
	// Text shows words.
	Text = api.Text
	// Camera makes the screen centre on the entity.
	Camera = api.Camera
	// Fixed keeps the entity in its place on the screen.
	Fixed = api.Fixed
	// Area makes the entity react to the mouse.
	Area = api.Area
	// Realtime makes the entity ignore the speed of the game.
	Realtime = api.Realtime
	// DepthSort draws what moves with the entity by how far down it is.
	DepthSort = api.DepthSort
	// Projection lays what moves with the entity on a grid that is seen at an angle.
	Projection = api.Projection
	// Transform3D puts the entity in the 3D world.
	Transform3D = api.Transform3D
	// Facing says how what is 2D on a 3D entity is turned.
	Facing = api.Facing
	// Shape is a box, a ball, a cylinder or a plane in 3D.
	Shape = api.Shape3D
	// Model shows a glTF file.
	Model = api.Model
	// MeshShape shows a Mesh.
	MeshShape = api.MeshShape
	// ModelAnimationRef points to an animation that a glTF file has.
	ModelAnimationRef = api.ModelAnimationRef
	// Light is the sun of the 3D world.
	Light = api.Light
	// Shading says if something takes light and throws a shadow.
	Shading = api.Shading
	// Surroundings are the sky, the light from all sides and the fog.
	Surroundings = api.Surroundings
	// Camera3D shows the 3D world.
	Camera3D = api.Camera3D
	// View3D is a picture of the 3D world in 2D.
	View3D = api.View3D
	// Turn is what a Facing turns a picture to.
	Turn = api.Turn
	// Form is what a Shape looks like.
	Form = api.Form
	// Button is a Panel that can be pressed.
	Button = api.Button
	// Panel is a frame of any size.
	Panel = api.Panel
	// Window keeps what the user does from what is behind it.
	Window = api.Window
	// Menu lets the user move between buttons with the keyboard.
	Menu = api.Menu
	// Theme says how the panels, buttons and texts below it look.
	Theme = api.Theme
	// Stack places the children in a row or a column.
	Stack = api.Stack
	// Anchor keeps the entity at a side of its parent or the screen.
	Anchor = api.Anchor
	// TextAlign is which side the lines of a Text keep to.
	TextAlign = api.TextAlign
	// Direction is which way the children of a Stack go.
	Direction = api.Direction
	// StackAlign is where the smaller children of a Stack go.
	StackAlign = api.StackAlign
	// Side is where an Anchor keeps the entity.
	Side = api.Side
)

const (
	TurnEntity  = api.TurnEntity
	TurnUpright = api.TurnUpright // to the camera, but upright
	TurnCamera  = api.TurnCamera
	TurnGround  = api.TurnGround // lying on the ground

	FormBox      = api.FormBox
	FormBall     = api.FormBall
	FormCylinder = api.FormCylinder
	FormPlane    = api.FormPlane

	TextLeft   = api.TextLeft
	TextCenter = api.TextCenter
	TextRight  = api.TextRight

	DirectionColumn = api.DirectionColumn // down
	DirectionRow    = api.DirectionRow    // to the right

	StackStart  = api.StackStart // to the left in a column, and to the top in a row
	StackCenter = api.StackCenter
	StackEnd    = api.StackEnd

	SideTopLeft     = api.SideTopLeft
	SideTop         = api.SideTop
	SideTopRight    = api.SideTopRight
	SideLeft        = api.SideLeft
	SideCenter      = api.SideCenter
	SideRight       = api.SideRight
	SideBottomLeft  = api.SideBottomLeft
	SideBottom      = api.SideBottom
	SideBottomRight = api.SideBottomRight
)

// Get returns a copy of an entity's component, or false if it has none of that
// type. To change the component, change the copy and give it to Set.
//
//	eye, ok := script.Get[script.Camera](entity)
func Get[T any](entity Entity) (T, bool) {
	var none T
	found, ok := entity.Component(none)
	if !ok {
		return none, false
	}
	return found.(T), true
}

// Set changes an entity's component of that type. If the entity has none, or if
// something is wrong with the new one, nothing changes, and the log says why.
func Set[T any](entity Entity, component T) { entity.SetComponent(component) }
