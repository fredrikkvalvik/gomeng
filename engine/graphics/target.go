package graphics

import (
	"image"
	"image/color"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Target is something to draw on, or a part of it. Nothing gets outside of the part.
type Target struct {
	on    *source
	part  image.Rectangle
	sheet *Sheet // if it is not a real one
}

// NewTarget returns an empty target.
func NewTarget(size image.Point) *Target {
	return &Target{on: &source{size: size}, part: image.Rectangle{Max: size}}
}

// Bounds is where the target is in the whole one, in pixels.
func (t *Target) Bounds() image.Rectangle { return t.part }

// Part returns the part of the target in r, which is measured like Bounds.
func (t *Target) Part(r image.Rectangle) *Target { return &Target{t.on, r.Intersect(t.part), t.sheet} }

// Image returns what is drawn on the target, to draw it on another one.
func (t *Target) Image() *Image { return &Image{t.on, t.part} }

// Fill gives all pixels one color.
func (t *Target) Fill(c color.Color) {
	r, g, b, a := c.RGBA()
	waiting.add(command{target: t.on, clip: t.part, fill: true, color: color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}})
}

// Corner is a corner of a Quad.
type Corner struct {
	At   api.Vec2 // where it is, before it is placed
	From api.Vec2 // the place in the image it shows, measured like its Bounds
	// Sides is how far From is from the left, top, right and bottom of the picture that
	// the quad belongs to. No pixels from outside of that show, and its sides fade out.
	Sides [4]float64
}

// Joined is added to the Sides where the picture goes on in another quad, and does not
// fade out. It is more than any distance in an image.
const Joined = 16384

// Quad is a part of an image, by its corners: left top, right top, left bottom and right
// bottom.
type Quad [4]Corner

// Blending is how the pixels of an image become those of a target.
type Blending float32

const (
	// Mixed blends the pixels that are closest.
	Mixed Blending = iota
	// Kept keeps them, and blends only over one pixel of the target where two meet.
	Kept
	// Copied takes the one that is closest. Nothing fades out at the sides.
	Copied
)

// Draw draws quads of img where place puts them, with their colors multiplied with tint.
func (t *Target) Draw(img *Image, quads []Quad, place scene.Matrix, tint Tint, blending Blending) {
	if len(quads) == 0 || t.part.Empty() {
		return
	}
	if t.sheet != nil {
		t.sheet.Drawings = append(t.sheet.Drawings, Drawing{img, quads, place, tint, blending})
		return
	}
	texture, moved := textureOf(img.from)
	first := len(waiting.vertices)
	for _, quad := range quads {
		var corners [4]vertex
		for i, c := range quad {
			at := place.Apply(c.At)
			corners[i] = vertex{
				at:       [2]float32{float32(at.X), float32(at.Y)},
				from:     [2]float32{float32(c.From.X + float64(moved.X)), float32(c.From.Y + float64(moved.Y))},
				tint:     tint,
				sides:    [4]float32{float32(c.Sides[0]), float32(c.Sides[1]), float32(c.Sides[2]), float32(c.Sides[3])},
				blending: blending,
			}
		}
		waiting.vertices = append(waiting.vertices, corners[0], corners[1], corners[2], corners[1], corners[2], corners[3])
	}
	waiting.add(command{target: t.on, clip: t.part, texture: texture, first: first, count: 6 * len(quads)})
}

// Read copies the pixels of the whole target, four bytes each, from the top. It draws what
// is waiting first, so it needs a window.
func (t *Target) Read(pixels []byte) {
	Submit()
	t.on.makeTarget()
	img := rl.LoadImageFromTexture(texture(t.on.texture, t.on.size))
	defer rl.UnloadImage(img)
	copy(pixels, unsafe.Slice((*byte)(img.Data), 4*t.on.size.X*t.on.size.Y))
}

// Free gives back the memory of the whole target now, instead of when nothing has it any
// more. After that it is empty.
func (t *Target) Free() {
	if t.on.texture == 0 {
		return
	}
	t.on.cleanup.Stop()
	discard(handles{texture: t.on.texture, framebuffer: t.on.framebuffer})
	t.on.texture, t.on.framebuffer = 0, 0
}
