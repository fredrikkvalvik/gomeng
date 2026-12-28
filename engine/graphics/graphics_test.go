package graphics_test

import (
	"image"
	"image/color"
	"image/draw"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

func TestMain(m *testing.M) {
	code := 1
	if err := window.Beside(func() { code = m.Run() }); err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 200, 0, 255}
)

var unmoved = scene.Matrix{A: 1, D: 1}

func plain(size image.Point, c color.Color) image.Image {
	img := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(img, img.Rect, image.NewUniform(c), image.Point{}, draw.Src)
	return img
}

// whole draws an image with its corner at the origin.
func whole(img *graphics.Image) []graphics.Quad {
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	corner := func(x, y float64) graphics.Corner {
		return graphics.Corner{
			At:    api.Vec2{X: x, Y: y},
			From:  api.Vec2{X: float64(b.Min.X) + x, Y: float64(b.Min.Y) + y},
			Sides: [4]float64{x, y, w - x, h - y},
		}
	}
	return []graphics.Quad{{corner(0, 0), corner(w, 0), corner(0, h), corner(w, h)}}
}

func read(t *graphics.Target) *image.RGBA {
	pixels := image.NewRGBA(t.Bounds())
	t.Read(pixels.Pix)
	return pixels
}

func TestTargets(t *testing.T) {
	window.Do(func() {
		target := graphics.NewTarget(image.Pt(20, 10))
		defer target.Free()
		assert.Equal(t, color.RGBA{}, read(target).RGBAAt(3, 3), "a new one is empty")
		never := graphics.NewTarget(image.Pt(5, 5)).Image()
		target.Draw(never, whole(never), unmoved, graphics.White, graphics.Copied)
		assert.Equal(t, color.RGBA{}, read(target).RGBAAt(3, 3), "nothing was drawn on it")
		target.Fill(red)
		corner := target.Part(image.Rect(0, 0, 4, 3))
		large := graphics.NewImage(plain(image.Pt(50, 50), green))
		corner.Draw(large, whole(large), unmoved, graphics.White, graphics.Copied)
		pixels := read(target)
		assert.Equal(t, green, pixels.RGBAAt(3, 2), "the first row is the top")
		assert.Equal(t, red, pixels.RGBAAt(4, 2), "nothing gets outside of the part")
		assert.Equal(t, red, pixels.RGBAAt(3, 3))

		other := graphics.NewTarget(image.Pt(20, 10))
		defer other.Free()
		other.Draw(target.Image(), whole(target.Image()), unmoved, graphics.White, graphics.Mixed)
		assert.Equal(t, pixels.Pix, read(other).Pix, "a target can be drawn on another one")
	})
}

func TestTints(t *testing.T) {
	half := graphics.White.Times(color.NRGBA{255, 0, 0, 255}).Fade(0.5)
	assert.InDelta(t, 0.5, half.R, 0.01, "multiplied with A")
	assert.InDelta(t, 0.5, half.A, 0.01)
	assert.Zero(t, half.G)
	window.Do(func() {
		target := graphics.NewTarget(image.Pt(4, 4))
		defer target.Free()
		target.Fill(color.Black)
		img := graphics.NewImage(plain(image.Pt(4, 4), color.White))
		target.Draw(img, whole(img), unmoved, half, graphics.Kept)
		assert.InDelta(t, 128, read(target).RGBAAt(2, 2).R, 1)
	})
}

// More pictures than fit on the pages keep their pixels, also when they lose their place.
func TestManyImages(t *testing.T) {
	const count, size = 90, 500 // 16 fit on each page
	shade := func(i int) color.RGBA { return color.RGBA{uint8(i), uint8(255 - i), 7, 255} }
	var images []*graphics.Image
	for i := range count {
		images = append(images, graphics.NewImage(plain(image.Pt(size, size), shade(i))))
	}
	images = append(images, graphics.NewImage(plain(image.Pt(3000, 20), shade(count)))) // too large for a page
	window.Do(func() {
		target := graphics.NewTarget(image.Pt(len(images), 1))
		defer target.Free()
		show := func(i int) {
			target.Part(image.Rect(i, 0, i+1, 1)).Draw(images[i], whole(images[i]), unmoved, graphics.White, graphics.Copied)
		}
		check := func(how string) {
			pixels := read(target)
			for i := range images {
				assert.Equal(t, shade(i), pixels.RGBAAt(i, 0), "%s, image %d", how, i)
			}
		}
		for range 2 {
			target.Fill(color.Black)
			for i := range images {
				show(i)
				graphics.Submit()
			}
			check("one after the other")
		}
		target.Fill(color.Black)
		for i := range images {
			show(i)
		}
		check("all at once")
		assert.Greater(t, graphics.Pages(), graphics.MostPages)
		for range graphics.Patience + 1 {
			graphics.Submit()
		}
		assert.Equal(t, graphics.MostPages, graphics.Pages())
		for i := range images {
			show(i)
		}
		check("after pages were given back")
	})
}

// While somebody resizes a window, each picture has another size.
func TestResizingAWorld(t *testing.T) {
	window.Do(func() {
		for i := range 30 {
			target := graphics.NewTarget(image.Pt(100+i, 50))
			target.DrawWorld(graphics.World{Sky: graphics.White})
			graphics.Submit()
			target.Free()
			assert.LessOrEqual(t, graphics.Rooms(), 3)
		}
	})
}
