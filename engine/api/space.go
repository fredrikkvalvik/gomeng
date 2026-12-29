package api

import "math"

// Vec3 is a place or a direction in three dimensions. X goes to the right, Y up, and Z
// towards the viewer. One unit is a metre.
type Vec3 struct{ X, Y, Z float64 }

// Add returns the place that is o away from v.
func (v Vec3) Add(o Vec3) Vec3 { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }

// Sub returns the way from o to v.
func (v Vec3) Sub(o Vec3) Vec3 { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }

// Mul returns v with its length multiplied.
func (v Vec3) Mul(by float64) Vec3 { return Vec3{v.X * by, v.Y * by, v.Z * by} }

// Dot returns how far v goes in the direction of o, times the length of o.
func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }

// Cross returns the direction that is at a right angle to both.
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X}
}

// Length returns how long v is.
func (v Vec3) Length() float64 { return math.Sqrt(v.Dot(v)) }

// Unit returns v with the length 1. A v without a length stays as it is.
func (v Vec3) Unit() Vec3 {
	if length := v.Length(); length > 0 {
		return v.Mul(1 / length)
	}
	return v
}

// Transform3D puts the entity in the 3D world. Its position, rotation and scale in 2D do
// not count then. It can only move with another entity that is in the 3D world too.
type Transform3D struct {
	Position Vec3 // relative to the parent, if the entity has one
	// Rotation is in degrees around each axis. A larger Y turns to the left, a larger X
	// tilts up what looks along -Z, and a larger Z leans to the left. Y counts after X,
	// and X after Z.
	Rotation Vec3
	Scale    Vec3
}

// LookAt turns a camera or a light towards a place, counted like its Position.
func (t *Transform3D) LookAt(place Vec3) {
	way := place.Sub(t.Position)
	if way.Length() == 0 {
		return
	}
	flat := math.Hypot(way.X, way.Z)
	t.Rotation = Vec3{X: degrees(math.Atan2(way.Y, flat))}
	if flat > 0 {
		t.Rotation.Y = degrees(math.Atan2(-way.X, -way.Z))
	}
}

// TurnTo turns the front of a model towards a place, counted like its Position. It stays
// upright. The front of a model looks along Z, but a camera and a light look along -Z.
func (t *Transform3D) TurnTo(place Vec3) {
	if way := place.Sub(t.Position); way.X != 0 || way.Z != 0 {
		t.Rotation = Vec3{Y: degrees(math.Atan2(way.X, way.Z))}
	}
}

func degrees(radians float64) float64 { return radians * 180 / math.Pi }

// Facing says how the picture of a 3D entity is turned: everything that is 2D on it.
// Without one, it is turned as the entity is.
type Facing struct {
	Turn Turn
}

// Turn is what a Facing turns a picture to.
type Turn string

const (
	TurnEntity  Turn = "entity"  // as its entity is turned
	TurnUpright Turn = "upright" // to the camera, but upright: for figures that stand
	TurnCamera  Turn = "camera"  // fully to the camera
	// TurnGround lays it on the ground of its entity, so that the place x, y in 2D is x,
	// 0, y there.
	TurnGround Turn = "ground"
)

// Choices are what a Turn can be.
func (t Turn) Choices() []string {
	return []string{string(TurnEntity), string(TurnUpright), string(TurnCamera), string(TurnGround)}
}

// Shape3D is a simple solid, centred on its 3D entity. Scripts know it as Shape.
type Shape3D struct {
	Form  Form
	Size  Vec3   // from side to side. A plane is as thin as nothing, whatever its Y is
	Color string // written like that of a Text
}

// Form is what a Shape3D looks like.
type Form string

const (
	FormBox      Form = "box"
	FormBall     Form = "ball"
	FormCylinder Form = "cylinder" // it stands
	FormPlane    Form = "plane"    // it lies on the ground
)

// Choices are what a Form can be.
func (f Form) Choices() []string {
	return []string{string(FormBox), string(FormBall), string(FormCylinder), string(FormPlane)}
}

// Light is the sun: it shines everywhere, along the -Z of its entity. Its place does not
// matter. The first one counts.
type Light struct {
	Color    string
	Strength float64 // 1 is as bright as the Color says
	Shadows  bool
	Reach    float64 // how far from the camera there are shadows. The less, the sharper they are
}

// Shading says what light does with the entity, and with everything that moves with it and
// has no Shading of its own. Without one, it takes light and throws a shadow.
type Shading struct {
	Lit    bool // it takes light; or else its colors stay as they are
	Shadow bool // it throws a shadow
}

// Surroundings are what is around everything in 3D. The first one counts.
type Surroundings struct {
	Sky   string // the color behind everything; with some of it see-through, what is there shows
	Light string // the light that comes from all sides
	// Fog hides what is far away. It begins at a distance, and at another nothing else can
	// be seen. There is none if FogEnd is 0.
	Fog      string
	FogStart float64
	FogEnd   float64
}

// Camera3D looks along the -Z of its entity.
type Camera3D struct {
	// Angle is how much it sees from top to bottom, in degrees. With 0 there is no
	// perspective: what is far away is as large as what is close.
	Angle  float64
	Height float64 // how much it sees from top to bottom without perspective, in metres
	Far    float64 // how far it sees; without perspective also behind it
	// Screen says that what it sees fills the screen, behind everything that is 2D. The
	// first camera with it does.
	Screen bool
}

// Ray is a line that begins somewhere and goes on in one direction.
type Ray struct {
	From Vec3
	Way  Vec3 // with a length of 1
}

// At returns the place at a distance from the beginning.
func (r Ray) At(distance float64) Vec3 { return r.From.Add(r.Way.Mul(distance)) }

// Meets returns where the line goes through a plane, given by a place on it and the way it
// looks. That is up for a floor. It is false if they never meet.
func (r Ray) Meets(place, looks Vec3) (at Vec3, ok bool) {
	towards := r.Way.Dot(looks)
	distance := place.Sub(r.From).Dot(looks) / towards
	if towards == 0 || distance < 0 {
		return Vec3{}, false
	}
	return r.At(distance), true
}

// Hit is an entity that a line meets.
type Hit struct {
	Entity   Entity
	Place    Vec3    // where the line meets it first
	Distance float64 // from the beginning of the line
}

// Model shows a 3D model from a glTF file, with its own origin at the entity.
type Model struct {
	File string `file:"model"` // path of a .glb or .gltf file in the game's directory

	// Animation is the one of the model that plays. Without one, it stands still. Play
	// starts one from its beginning; setting it here keeps the Time.
	Animation string
	Time      float64 // how long the animation has played, in seconds
	Rate      float64 // how fast it plays: 1 as it was made, 0 not at all
	Once      bool    // it stops at the end, instead of beginning again
}

// Play starts an animation from its beginning, unless the model has it already. To start
// the same one over, set Time to 0.
func (m *Model) Play(animation string) {
	if m.Animation != animation {
		m.Animation, m.Time = animation, 0
	}
}

// Advance plays dt seconds of the animation, which has this length.
func (m *Model) Advance(length, dt float64) {
	m.Time += dt * m.Rate
	switch {
	case !(length > 0):
		m.Time = 0
	case m.Once:
		m.Time = min(max(m.Time, 0), length)
	case m.Time < 0 || m.Time >= length:
		m.Time -= length * math.Floor(m.Time/length)
	}
}

// View3D is a picture of the 3D world, centred on something 2D.
type View3D struct {
	Camera string // the name of the entity whose Camera3D is used; empty for the first that does not fill the screen
	Size   Vec2   // in pixels, as that of an image
	// Pixels is how many the picture has from top to bottom. With few of them, 3D looks
	// like pixel art. With 0 it is as sharp as the screen.
	Pixels int
	NoSky  bool // what is behind shows where there would be sky
}
