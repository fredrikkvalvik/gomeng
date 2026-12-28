package draw

import (
	"flag"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Pixels can only be read while Ebitengine runs, so the slow tests run inside of
// it, in a window that is never shown.
func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}
	ebiten.SetWindowVisible(false)
	h := &harness{tests: m}
	if err := ebiten.RunGame(h); err != nil {
		log.Fatal(err)
	}
	os.Exit(h.code)
}

type harness struct {
	tests *testing.M
	code  int
	done  bool
}

func (h *harness) Layout(w, height int) (int, int) { return w, height }

func (h *harness) Update() error {
	if h.done {
		return ebiten.Termination
	}
	return nil
}

func (h *harness) Draw(*ebiten.Image) {
	if !h.done {
		h.code, h.done = h.tests.Run(), true
	}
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

func sheet() *ebiten.Image {
	img := ebiten.NewImage(3*tile, tile)
	img.Fill(blue)
	img.SubImage(middle).(*ebiten.Image).Fill(green)
	return img
}

func at(x, y, scale, degrees float64) (place ebiten.GeoM) {
	place.Scale(scale, scale)
	place.Rotate(degrees * math.Pi / 180)
	place.Translate(x, y)
	return place
}

func box(x, y, w, h float64) scene.Rect {
	return scene.Rect{Min: api.Vec2{X: x, Y: y}, Max: api.Vec2{X: x + w, Y: y + h}}
}

const side = 400

// drawn returns the pixels of a target after draw.
func drawn(background color.Color, draw func(target *ebiten.Image)) *image.RGBA {
	target := ebiten.NewImage(side, side)
	defer target.Deallocate()
	target.Fill(background)
	draw(target)
	pixels := image.NewRGBA(image.Rect(0, 0, side, side))
	target.ReadPixels(pixels.Pix)
	return pixels
}

// Tiles that touch leave no gaps, and show nothing of their neighbours in the sheet.
func TestSmoothTiles(t *testing.T) {
	skipIfShort(t)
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
			pixels := drawn(red, func(target *ebiten.Image) { Image(target, img, place, ebiten.ColorScale{}, Smooth, pieces...) })
			back := place
			back.Invert()
			seen, wrong, soft := 0, 0, 0
			for y := range side {
				for x := range side {
					px, py := back.Apply(float64(x)+0.5, float64(y)+0.5)
					edge := 1.5 / scale
					c := pixels.RGBAAt(x, y)
					if px > edge && py > edge && px < cells*tile-edge && py < cells*tile-edge {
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

func TestSmoothSprite(t *testing.T) {
	skipIfShort(t)
	img := sheet()
	frame := img.SubImage(middle).(*ebiten.Image)
	// look returns where the middle of the sprite is, how large it is and what else shows.
	look := func(place ebiten.GeoM) (x, area float64, others, soft int) {
		pixels := drawn(color.Transparent, func(target *ebiten.Image) { Image(target, frame, place, ebiten.ColorScale{}, Smooth, Whole(frame)...) })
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
	img := ebiten.NewImage(30, 30)
	img.Fill(green)
	all := img.Bounds()
	pieces := []Piece{
		{Picture: all, From: image.Rect(0, 0, 10, 30), To: box(0, 0, 10, 30)},
		{Picture: all, From: image.Rect(10, 0, 20, 30), To: box(10, 0, 100, 30)},
		{Picture: all, From: image.Rect(20, 0, 30, 30), To: box(110, 0, 10, 30)},
	}
	pixels := drawn(red, func(target *ebiten.Image) {
		Image(target, img, at(5.3, 5.6, 1.7, 0), ebiten.ColorScale{}, Smooth, pieces...)
	})
	for x := 7; x < 5+int(1.7*120)-1; x++ {
		assert.Equal(t, green, pixels.RGBAAt(x, 30), "at %d", x)
	}
}

// Pixel art and plain colors keep their pixels.
func TestKeepsPixels(t *testing.T) {
	skipIfShort(t)
	img := sheet()
	for _, style := range []Style{Sharp, Pixels} {
		pixels := drawn(red, func(target *ebiten.Image) {
			Image(target, img, at(10, 10, 2.5, 10), ebiten.ColorScale{}, style, Whole(img)...)
		})
		for y := range side {
			for x := range side {
				assert.Contains(t, []color.RGBA{red, green, blue}, pixels.RGBAAt(x, y))
			}
		}
	}
}

func TestTint(t *testing.T) {
	skipIfShort(t)
	img := sheet()
	var tint ebiten.ColorScale
	tint.Scale(1, 0.5, 1, 1)
	tint.ScaleAlpha(0.5)
	for _, style := range []Style{Smooth, Sharp} {
		pixels := drawn(color.Black, func(target *ebiten.Image) { Image(target, img, at(0, 0, 1, 0), tint, style, Whole(img)...) })
		assert.InDelta(t, 50, pixels.RGBAAt(tile+5, 5).G, 1, "style %v", style)
	}
}

func TestSnap(t *testing.T) {
	var g ebiten.GeoM
	g.Translate(10.5, -3.4)
	Snap(&g)
	assert.Equal(t, 11.0, g.Element(0, 2))
	assert.Equal(t, -3.0, g.Element(1, 2))
}
