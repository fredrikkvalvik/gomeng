// Package graphics keeps pictures on the graphics card and draws them there. It decides
// nothing about how a game looks: the package draw says which pieces an image is drawn
// in, and gives them to a Target.
//
// This package and window are the only ones that know raylib.
//
// An Image is only memory until it is drawn. What is drawn is written down first, and
// goes to the graphics card with Submit, so a game without a window can do everything but
// Read. All that draws belongs on the main thread; making an Image can be done anywhere.
package graphics

import (
	"image"
	"image/draw"
	"runtime"
)

// Image is a picture, or a part of one.
type Image struct {
	from *source
	part image.Rectangle
}

// source is what an Image takes its pixels from: a picture from memory, or a Target.
type source struct {
	size   image.Point
	pixels *image.RGBA // nil if they are only on the graphics card

	// A small picture has a place on a page, together with others.
	page  *page
	place image.Point
	turn  int // that of the page when the picture got its place; another one is there since

	// A large one has a texture of its own, as a Target does, which also has a
	// framebuffer. They are zero until Submit makes them.
	texture, framebuffer uint32
	cleanup              runtime.Cleanup
}

// LargestSide is how wide and high an image can be. Every graphics card that is likely to
// run a game can do it, and few can do more.
const LargestSide = 16384

// NewImage copies a picture from memory. Its corner becomes the origin. No side can be
// longer than LargestSide.
func NewImage(img image.Image) *Image {
	size := img.Bounds().Size()
	pixels := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(pixels, pixels.Rect, img, img.Bounds().Min, draw.Src)
	return &Image{&source{size: size, pixels: pixels}, pixels.Rect}
}

// Bounds is where the image is in the whole picture, in pixels.
func (i *Image) Bounds() image.Rectangle { return i.part }

// Part returns the part of the image in r, which is measured like Bounds.
func (i *Image) Part(r image.Rectangle) *Image { return &Image{i.from, r.Intersect(i.part)} }
