package draw

import (
	"flag"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}
	code := 1
	if err := window.Beside(func() { code = m.Run() }); err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow: needs a graphics card")
	}
}

const tile = 32

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 200, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
)

// middle is a green picture of a sheet that has blue ones next to it.
var middle = image.Rect(tile, 0, 2*tile, tile)

func sheet() *graphics.Image {
	return painted(3*tile, tile, func(x, y int) color.Color {
		if image.Pt(x, y).In(middle) {
			return green
		}
		return blue
	})
}

// painted returns an image with a color for each pixel.
func painted(width, height int, of func(x, y int) color.Color) *graphics.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.Set(x, y, of(x, y))
		}
	}
	return graphics.NewImage(img)
}

func at(x, y, scale, degrees float64) scene.Matrix {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	return scene.Matrix{A: scale * cos, B: scale * sin, C: -scale * sin, D: scale * cos, X: x, Y: y}
}

func box(x, y, w, h float64) scene.Rect {
	return scene.Rect{Min: api.Vec2{X: x, Y: y}, Max: api.Vec2{X: x + w, Y: y + h}}
}

const side = 400

// drawn returns the pixels of a target after draw.
func drawn(background color.Color, draw func(target *graphics.Target)) *image.RGBA {
	pixels := image.NewRGBA(image.Rect(0, 0, side, side))
	window.Do(func() {
		target := graphics.NewTarget(pixels.Rect.Size())
		defer target.Free()
		target.Fill(background)
		draw(target)
		target.Read(pixels.Pix)
	})
	return pixels
}

// Tiles that touch leave no gaps, and show nothing of their neighbours in the sheet.
func TestTilesTouch(t *testing.T) {
	skipIfShort(t)
	for _, style := range []Style{Crisp, Smooth} {
		tilesTouch(t, style)
	}
}

func tilesTouch(t *testing.T, style Style) {
	t.Helper()
	const cells = 4
	img := sheet()
	var pieces []Piece
	for i := range cells * cells {
		x, y := i%cells, i/cells
		pieces = append(pieces, Piece{
			Picture: middle, From: middle, To: box(float64(x*tile), float64(y*tile), tile, tile),
			Joined: Sides{Left: x > 0, Top: y > 0, Right: x < cells-1, Bottom: y < cells-1},
		})
	}
	for _, degrees := range []float64{0, 10, 45} {
		for _, scale := range []float64{0.2, 0.43, 0.75, 1, 1.37, 2} {
			place := at(190.3, 20.7, scale, degrees)
			pixels := drawn(red, func(target *graphics.Target) { Image(target, img, place, graphics.White, style, pieces...) })
			back, _ := place.Inverse()
			seen, wrong, soft := 0, 0, 0
			for y := range side {
				for x := range side {
					p := back.Apply(api.Vec2{X: float64(x) + 0.5, Y: float64(y) + 0.5})
					edge := 1.5 / scale
					c := pixels.RGBAAt(x, y)
					if p.X > edge && p.Y > edge && p.X < cells*tile-edge && p.Y < cells*tile-edge {
						seen++
						if c != green {
							wrong++
						}
					} else if c != green && c != red {
						soft++
					}
				}
			}
			assert.Positive(t, seen)
			assert.Zero(t, wrong, "scale %v, turned %v", scale, degrees)
			if degrees != 0 {
				assert.Positive(t, soft, "the outline at scale %v, turned %v", scale, degrees)
			}
		}
	}
}

// A sprite shows even a small movement, and nothing of its neighbours.
func TestSprite(t *testing.T) {
	skipIfShort(t)
	for _, style := range []Style{Crisp, Smooth} {
		showsSprite(t, style)
	}
}

func showsSprite(t *testing.T, style Style) {
	t.Helper()
	img := sheet()
	frame := img.Part(middle)
	// look returns where the middle of the sprite is, how large it is and what else shows.
	look := func(place scene.Matrix) (x, area float64, others, soft int) {
		pixels := drawn(color.Transparent, func(target *graphics.Target) { Image(target, frame, place, graphics.White, style, Whole(frame)...) })
		for i := 0; i < len(pixels.Pix); i += 4 {
			covered := float64(pixels.Pix[i+3]) / 255
			area += covered
			x += covered * (float64(i/4%side) + 0.5)
			if pixels.Pix[i+2] > 0 {
				others++
			}
			if covered > 0.02 && covered < 0.98 {
				soft++
			}
		}
		return x / area, area, others, soft
	}
	for _, scale := range []float64{0.3, 1, 2} {
		for _, moved := range []float64{0, 0.1, 0.2, 0.5, 0.75} {
			x, area, others, _ := look(at(50+moved, 50, scale, 0))
			assert.InDelta(t, 50+moved+scale*tile/2, x, 0.05, "scale %v, moved %v", scale, moved)
			assert.InEpsilon(t, scale*scale*tile*tile, area, 0.02, "scale %v, moved %v", scale, moved)
			assert.Zero(t, others)
		}
		_, _, others, soft := look(at(100, 50, scale, 10))
		assert.Zero(t, others)
		assert.Positive(t, soft, "a turned edge at scale %v", scale)
	}
	_, _, _, soft := look(at(50, 50, 1, 0))
	assert.Zero(t, soft, "on whole pixels, the edges stay sharp")
	_, area, _, _ := look(at(50, 50, 0, 0))
	assert.True(t, math.IsNaN(area) || area == 0, "a flat one cannot be seen")
}

// Parts of one picture that are stretched join without a line.
func TestSmoothParts(t *testing.T) {
	skipIfShort(t)
	img := painted(30, 30, func(int, int) color.Color { return green })
	all := img.Bounds()
	pieces := []Piece{
		{Picture: all, From: image.Rect(0, 0, 10, 30), To: box(0, 0, 10, 30)},
		{Picture: all, From: image.Rect(10, 0, 20, 30), To: box(10, 0, 100, 30)},
		{Picture: all, From: image.Rect(20, 0, 30, 30), To: box(110, 0, 10, 30)},
	}
	pixels := drawn(red, func(target *graphics.Target) {
		Image(target, img, at(5.3, 5.6, 1.7, 0), graphics.White, Smooth, pieces...)
	})
	for x := 7; x < 5+int(1.7*120)-1; x++ {
		assert.Equal(t, green, pixels.RGBAAt(x, 30), "at %d", x)
	}
}

// A small screen gets the pixels of the art as they are.
func TestPixelsAreCopied(t *testing.T) {
	skipIfShort(t)
	img := sheet()
	pixels := drawn(red, func(target *graphics.Target) {
		Image(target, img, at(10, 10, 2.5, 10), graphics.White, Pixels, Whole(img)...)
	})
	for y := range side {
		for x := range side {
			assert.Contains(t, []color.RGBA{red, green, blue}, pixels.RGBAAt(x, y))
		}
	}
}

// Crisp art keeps the exact color of its pixels, and blends over one pixel of the
// target where two of them meet, wherever it is.
func TestCrisp(t *testing.T) {
	skipIfShort(t)
	const count = 8
	img := painted(count, count, func(x, y int) color.Color { return []color.Color{green, blue}[(x+y)%2] })
	for _, scale := range []float64{3, 4.69, 10} {
		for _, moved := range []float64{0, 0.1, 0.5} {
			left := 20 + moved
			pixels := drawn(red, func(target *graphics.Target) {
				Image(target, img, at(left, 20, scale, 0), graphics.White, Crisp, Whole(img)...)
			})
			y := 20 + int(scale/2)
			for x := range side {
				from, to := (float64(x)-left)/scale, (float64(x)+1-left)/scale // in the art
				if from < 0 || to > count {
					continue
				}
				first, last := int(from), min(int(to), count-1)
				if to == math.Floor(to) {
					last = first
				}
				want := []color.RGBA{green, blue}[first%2]
				if first == last {
					assert.Equal(t, want, pixels.RGBAAt(x, y), "scale %v, moved %v, at %d", scale, moved, x)
					continue
				}
				next := (to - float64(last)) / (to - from) // how much of this pixel is the next one of the art
				if first%2 == 1 {
					next = 1 - next
				}
				assert.InDelta(t, 255*next, pixels.RGBAAt(x, y).B, 3, "scale %v, moved %v, at %d", scale, moved, x)
			}
		}
	}
}

// A small screen that is enlarged by a whole number keeps every pixel as it is.
func TestCrispByWholeNumbers(t *testing.T) {
	skipIfShort(t)
	img := painted(50, 50, func(x, y int) color.Color { return color.RGBA{uint8(x * 5), uint8(y * 5), uint8((x * y) % 256), 255} })
	for _, scale := range []float64{1, 3, 4} {
		place := at(7, 9, scale, 0)
		crisp := drawn(red, func(target *graphics.Target) { Image(target, img, place, graphics.White, Crisp, Whole(img)...) })
		copied := drawn(red, func(target *graphics.Target) { Image(target, img, place, graphics.White, Pixels, Whole(img)...) })
		assert.Equal(t, copied.Pix, crisp.Pix, "scale %v", scale)
	}
}

func TestTint(t *testing.T) {
	skipIfShort(t)
	img := sheet()
	tint := graphics.White.Times(color.RGBA{255, 127, 255, 255}).Fade(0.5)
	for _, style := range []Style{Smooth, Crisp} {
		pixels := drawn(color.Black, func(target *graphics.Target) { Image(target, img, at(0, 0, 1, 0), tint, style, Whole(img)...) })
		assert.InDelta(t, 50, pixels.RGBAAt(tile+5, 5).G, 1, "style %v", style)
	}
}

func TestSnap(t *testing.T) {
	assert.Equal(t, scene.Matrix{A: 2, D: 2, X: 11, Y: -3}, Snap(scene.Matrix{A: 2, D: 2, X: 10.5, Y: -3.4}))
}
