package api

import (
	"image"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

// spaced has 3 by 2 frames of 16 by 8 pixels in an image of 60 by 27, with some
// pixels to spare.
var spaced = Sheet{
	Image: RefTo[ImageRef]("a.png"), FrameSize: Vec2{X: 16, Y: 8}, Offset: Vec2{X: 1, Y: 2}, Gap: Vec2{X: 3, Y: 4},
	Animations: []Animation{
		{Name: "walk", First: 1, Frames: 2, Directions: 2},
		{Name: "long", First: 4, Frames: 3},
		{Name: "still", First: 2},
	},
}

var spacedSize = image.Pt(60, 27)

func TestCut(t *testing.T) {
	cut := func(s Sheet, frame int) image.Rectangle {
		part, ok := s.Cut(frame, spacedSize)
		assert.True(t, ok, frame)
		return part
	}
	assert.Equal(t, image.Rect(1, 2, 17, 10), cut(spaced, 0))
	assert.Equal(t, image.Rect(39, 2, 55, 10), cut(spaced, 2))
	assert.Equal(t, image.Rect(20, 14, 36, 22), cut(spaced, 4), "in the second row")
	assert.Equal(t, image.Rect(16, 8, 32, 16), cut(Sheet{FrameSize: spaced.FrameSize}, 4), "without gaps")
	assert.Equal(t, image.Rectangle{Max: spacedSize}, cut(Sheet{}, 0), "the whole image")
	for _, frame := range []int{-1, 6} {
		_, ok := spaced.Cut(frame, spacedSize)
		assert.False(t, ok, frame)
	}
}

func TestGrid(t *testing.T) {
	grid := func(s Sheet) []int {
		columns, rows := s.Grid(image.Pt(60, 27))
		return []int{columns, rows}
	}
	assert.Equal(t, []int{3, 2}, grid(spaced))
	assert.Equal(t, []int{1, 1}, grid(Sheet{}))
	assert.Equal(t, []int{6, 1}, grid(Sheet{FrameSize: Vec2{X: 10, Y: 27}}), "they fit exactly")
	for name, s := range map[string]Sheet{
		"one side":       {FrameSize: Vec2{X: 16}},
		"negative":       {FrameSize: Vec2{X: -16, Y: 8}},
		"too large":      {FrameSize: Vec2{X: 61, Y: 8}},
		"endless":        {FrameSize: Vec2{X: math.Inf(1), Y: 8}},
		"no number":      {FrameSize: Vec2{X: math.NaN(), Y: 8}},
		"offset":         {FrameSize: Vec2{X: 16, Y: 8}, Offset: Vec2{Y: 20}},
		"offset before":  {FrameSize: Vec2{X: 16, Y: 8}, Offset: Vec2{Y: -1}},
		"gap":            {FrameSize: Vec2{X: 16, Y: 8}, Gap: Vec2{X: -16}},
		"nothing left":   {Offset: Vec2{X: 60}},
		"half of a tile": {FrameSize: Vec2{X: 0.5, Y: 8}},
	} {
		assert.Equal(t, []int{0, 0}, grid(s), name)
	}
}

func TestShown(t *testing.T) {
	first := func(s Sprite) image.Point {
		part, ok := spaced.Shown(&s, spacedSize)
		assert.True(t, ok, "%+v", s)
		return part.Min
	}
	second, third, fifth, sixth := image.Pt(20, 2), image.Pt(39, 2), image.Pt(20, 14), image.Pt(39, 14)
	assert.Equal(t, sixth, first(Sprite{Frame: 5}))
	assert.Equal(t, image.Pt(1, 2), first(Sprite{Frame: 6}), "that is not there")
	assert.Equal(t, third, first(Sprite{Animation: ofHero("walk"), Frame: 1}))
	assert.Equal(t, sixth, first(Sprite{Animation: ofHero("walk"), Frame: 1, Direction: 1}), "a row down")
	assert.Equal(t, second, first(Sprite{Animation: ofHero("walk"), Direction: 2}), "there is no third direction")
	assert.Equal(t, second, first(Sprite{Animation: ofHero("walk"), Direction: -1}))
	assert.Equal(t, second, first(Sprite{Animation: ofHero("walk"), Frame: 2}), "the animation has become shorter")
	assert.Equal(t, fifth, first(Sprite{Animation: ofHero("long"), Frame: 2}), "the image has become smaller")
	assert.Equal(t, third, first(Sprite{Animation: ofHero("still"), Frame: 0}))
	_, ok := spaced.Shown(&Sprite{Animation: ofHero("fly")}, spacedSize)
	assert.False(t, ok, "there is no such animation")
}

func TestSheetCheck(t *testing.T) {
	check := func(s Sprite) error { return spaced.Check(&s, spacedSize) }
	assert.NoError(t, check(Sprite{Frame: 5}))
	assert.NoError(t, check(Sprite{Animation: ofHero("walk")}))
	assert.NoError(t, check(Sprite{Animation: ofHero("still")}))
	assert.EqualError(t, check(Sprite{Animation: ofHero("long")}), `there is no frame 6 in the sheet "hero": its frames are 0 to 5`)
	assert.Error(t, check(Sprite{Frame: 6}))
	assert.Error(t, check(Sprite{Frame: -1}))
	large := Sheet{Image: RefTo[ImageRef]("a.png"), FrameSize: Vec2{X: 80, Y: 8}}
	assert.EqualError(t, large.Check(&Sprite{}, spacedSize), "a frame of 80 by 8 does not fit in a.png, which is 60 by 27")
}
