package graphics

import (
	"image"
	"image/draw"
	"runtime"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Mesh is something in 3D made of triangles. Its fields must not change once it is drawn.
type Mesh struct {
	Points []Point
	// Corners has three points for each triangle, counterclockwise as seen from the front.
	Corners []uint32
	// Once is set if the mesh is made anew for each picture, as that of a model that
	// moves its legs. Then it is not kept on the graphics card.
	Once bool

	layout, buffer uint32
}

// Point is a corner of triangles in a Mesh.
type Point struct {
	At, Normal api.Vec3
	From       api.Vec2 // in the Texture: 0, 0 is its left top corner, and 1, 1 its right bottom one
	Tint       Tint
}

// Box returns the smallest box around the mesh.
func (m *Mesh) Box() (box scene.Box) {
	for i, p := range m.Points {
		if i == 0 {
			box = scene.Box{Min: p.At, Max: p.At}
		}
		box = box.With(scene.Box{Min: p.At, Max: p.At})
	}
	return box
}

// largestJoined is how many corners a mesh has at most to be drawn together with others,
// which costs less than to draw it alone.
const largestJoined = 400

func (m *Mesh) joins() bool { return m.Once || len(m.Corners) <= largestJoined }

// solidVertex is a corner of a triangle in 3D, as the shader gets it.
type solidVertex struct {
	at, normal [3]float32
	from       [2]float32
	tint       Tint
	lit        float32
}

var solidParts = []int32{3, 3, 2, 4, 1}

func three32(v api.Vec3) [3]float32 { return [3]float32{float32(v.X), float32(v.Y), float32(v.Z)} }

// make puts the mesh on the graphics card, if it is drawn alone.
func (m *Mesh) make() {
	if m.buffer != 0 {
		return
	}
	vertices := make([]solidVertex, len(m.Corners))
	for i, corner := range m.Corners {
		p := m.Points[corner]
		vertices[i] = solidVertex{three32(p.At), three32(p.Normal), [2]float32{float32(p.From.X), float32(p.From.Y)}, p.Tint, 1}
	}
	m.layout = rl.LoadVertexArray()
	rl.EnableVertexArray(m.layout)
	m.buffer = rl.LoadVertexBuffer(vertices, false)
	describe(int32(unsafe.Sizeof(solidVertex{})), solidParts)
	rl.DisableVertexArray()
	runtime.AddCleanup(m, discard, handles{layout: m.layout, buffer: m.buffer})
}

// Texture is a picture for a Mesh. Other than an Image, it can repeat.
type Texture struct {
	pixels         *image.RGBA // nil once the graphics card has them
	size           image.Point
	smooth, repeat bool
	id             uint32
}

// NewTexture copies a picture from memory. One that is smooth is blended when it is shown
// larger than it is. One that repeats goes on outside of 0 and 1.
func NewTexture(img image.Image, smooth, repeat bool) *Texture {
	size := img.Bounds().Size()
	pixels := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(pixels, pixels.Rect, img, img.Bounds().Min, draw.Src)
	return &Texture{pixels: pixels, size: size, smooth: smooth, repeat: repeat}
}

func (t *Texture) make() {
	if t.id != 0 {
		return
	}
	made := texture(newTexture(t.size, t.pixels.Pix), t.size)
	rl.GenTextureMipmaps(&made) // without them it would glitter far away
	near, wrap := int32(rl.TextureFilterNearest), int32(rl.TextureWrapClamp)
	if t.smooth {
		near = rl.TextureFilterLinear
	}
	if t.repeat {
		wrap = rl.TextureWrapRepeat
	}
	rl.TextureParameters(made.ID, rl.TextureMagFilter, near)
	rl.TextureParameters(made.ID, rl.TextureMinFilter, rl.TextureFilterMipLinear)
	rl.TextureParameters(made.ID, rl.TextureWrapS, wrap)
	rl.TextureParameters(made.ID, rl.TextureWrapT, wrap)
	t.id, t.pixels = made.ID, nil
	runtime.AddCleanup(t, discard, handles{texture: t.id})
}
