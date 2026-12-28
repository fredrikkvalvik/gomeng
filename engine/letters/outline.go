// Copyright 2023 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This file has parts of the package text/v2 of Ebitengine, changed for Gomeng: only
// lines from left to right, only letters that are an outline, and simpler caches.

package letters

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"slices"

	"github.com/go-text/typesetting/bidi"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
)

const (
	// mostLines is how many shaped lines a font remembers, and mostPixels how many
	// pixels the images of its letters have in all. Texts and sizes that change all the
	// time would fill the memory.
	mostLines  = 1000
	mostPixels = 4 << 20
)

// Font is a font from a file, whose letters are outlines.
type Font struct {
	face         *font.Face
	above, below float64 // the base line, for a size of 1
	shaper       shaping.HarfbuzzShaper
	segmenter    shaping.Segmenter
	bidi         bidi.Paragraph
	lines        map[sizedLine]shapedLine
	images       map[glyph]*graphics.Image
	pixels       int // of the images
}

type sizedLine struct {
	text string
	size float64
}

type shapedLine struct {
	glyphs []shaping.Glyph // from left to right
	width  fixed.Int26_6
}

// glyph is a letter with a size and with how far it is moved between two pixels.
type glyph struct {
	id    font.GID
	size  float64
	moved fixed.Point26_6
}

// Parse reads a font from the bytes of a TTF or OTF file.
func Parse(file []byte) (*Font, error) {
	face, err := font.ParseTTF(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	lines, ok := face.FontHExtents()
	if !ok || face.Upem() == 0 {
		return nil, fmt.Errorf("the font does not say how high its lines are")
	}
	f := &Font{face: face, lines: map[sizedLine]shapedLine{}, images: map[glyph]*graphics.Image{}}
	f.above, f.below = float64(lines.Ascender)/float64(face.Upem()), -float64(lines.Descender)/float64(face.Upem())
	return f, nil
}

// Face returns the font in a size.
func (f *Font) Face(size float64) Face { return outlineFace{f, size} }

type outlineFace struct {
	font *Font
	size float64
}

func (f outlineFace) height() (above, below float64) {
	return f.font.above * f.size, f.font.below * f.size
}

func (f outlineFace) width(line string) float64 {
	return fromFixed(f.font.shape(line, f.size).width)
}

func (f outlineFace) lay(letters []Letter, line string, x, y float64) []Letter {
	above, below := f.height()
	step := 64 / places(above+below)
	at := toFixed(x)
	for _, g := range f.font.shape(line, f.size).glyphs {
		origin := fixed.Point26_6{
			X: (at + g.XOffset) / step * step,
			Y: fixed.I((toFixed(y) - g.YOffset).Floor()),
		}
		if img, corner := f.font.image(g.GlyphID, f.size, origin); img != nil {
			letters = append(letters, Letter{img, api.Vec2{X: float64(corner.X), Y: float64(corner.Y)}})
		}
		at += g.Advance
	}
	return letters
}

// places is in how many places between two pixels a letter can be. Each needs an image,
// and with large letters nobody sees a difference.
func places(height float64) fixed.Int26_6 {
	switch {
	case height < 20:
		return 8
	case height < 40:
		return 4
	case height < 80:
		return 2
	}
	return 1
}

// onlyFace is a set of fonts with one in it.
type onlyFace struct{ face *font.Face }

func (o onlyFace) ResolveFace(rune) *font.Face { return o.face }

// shape finds the letters of a line and how far apart they are.
func (f *Font) shape(line string, size float64) shapedLine {
	key := sizedLine{line, size}
	if done, ok := f.lines[key]; ok {
		return done
	}
	text := []rune(line)
	parts := f.segmenter.Split(shaping.Input{
		Text: text, RunEnd: len(text), Direction: di.DirectionLTR, Face: f.face, Size: toFixed(size),
	}, onlyFace{f.face})
	var shaped shapedLine
	for _, i := range f.leftToRight(text, parts) {
		out := f.shaper.Shape(parts[i])
		shaped.glyphs = append(shaped.glyphs, out.Glyphs...)
		shaped.width += out.Advance
	}
	if len(f.lines) >= mostLines {
		clear(f.lines)
	}
	f.lines[key] = shaped
	return shaped
}

// leftToRight returns the order in which parts of a line are seen. In a sentence in
// Hebrew the first word is on the right, but a number in there still begins on the left:
// see rule L2 of https://www.unicode.org/reports/tr9.
func (f *Font) leftToRight(text []rune, parts []shaping.Input) []int {
	order := make([]int, len(parts))
	for i := range order {
		order[i] = i
	}
	if len(parts) < 2 {
		return order
	}
	runs := f.bidi.Segment(text, bidi.LeftToRight)
	levels, highest, run := make([]bidi.Level, len(parts)), bidi.Level(0), 0
	for i, part := range parts {
		for run+1 < runs.NumRuns() && runs.Run(run).End <= part.RunStart {
			run++
		}
		levels[i] = runs.Run(run).Level
		highest = max(highest, levels[i])
	}
	for level := highest; level > 0; level-- {
		for from := 0; from < len(order); from++ {
			to := from
			for to < len(order) && levels[order[to]] >= level {
				to++
			}
			slices.Reverse(order[from:to])
			from = to
		}
	}
	return order
}

// image returns the image of a letter whose base line starts at origin, and where its
// corner goes. It is nil for a space.
func (f *Font) image(id font.GID, size float64, origin fixed.Point26_6) (*graphics.Image, image.Point) {
	scale := float32(size) / float32(f.face.Upem())
	extents, ok := f.face.GlyphExtents(id)
	if !ok {
		return nil, image.Point{}
	}
	// In a font, up is more.
	toPixels := func(units float32) fixed.Int26_6 { return fixed.Int26_6(units * scale * 64) }
	left, top := toPixels(extents.XBearing), toPixels(-extents.YBearing)
	right, bottom := toPixels(extents.XBearing+extents.Width), toPixels(-extents.YBearing-extents.Height)
	if right <= left || bottom <= top {
		return nil, image.Point{}
	}
	corner := image.Pt((origin.X + left).Floor(), (origin.Y + top).Floor())
	g := glyph{id, size, fixed.Point26_6{X: (origin.X + left) & 63, Y: (origin.Y + top) & 63}}
	if img, ok := f.images[g]; ok {
		return img, corner
	}
	outline, ok := f.face.GlyphDataOutline(id)
	if !ok {
		return nil, image.Point{}
	}
	drawn := vector.NewRasterizer((right-left).Ceil()+1, (bottom-top).Ceil()+1)
	drawn.DrawOp = draw.Src
	moveX, moveY := float32(g.moved.X-left)/64, float32(g.moved.Y-top)/64
	at := func(p opentype.SegmentPoint) (x, y float32) { return p.X*scale + moveX, -p.Y*scale + moveY }
	for _, s := range outline.Segments {
		ax, ay := at(s.Args[0])
		bx, by := at(s.Args[1])
		cx, cy := at(s.Args[2])
		switch s.Op {
		case opentype.SegmentOpMoveTo:
			drawn.MoveTo(ax, ay)
		case opentype.SegmentOpLineTo:
			drawn.LineTo(ax, ay)
		case opentype.SegmentOpQuadTo:
			drawn.QuadTo(ax, ay, bx, by)
		case opentype.SegmentOpCubeTo:
			drawn.CubeTo(ax, ay, bx, by, cx, cy)
		}
	}
	drawn.ClosePath()
	pixels := image.NewRGBA(drawn.Bounds())
	drawn.Draw(pixels, pixels.Rect, image.Opaque, image.Point{})
	img := graphics.NewImage(pixels)
	if f.pixels += len(pixels.Pix) / 4; f.pixels > mostPixels {
		clear(f.images)
		f.pixels = len(pixels.Pix) / 4
	}
	f.images[g] = img
	return img, corner
}
