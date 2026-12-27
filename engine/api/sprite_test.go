package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpritePlays(t *testing.T) {
	frames := func(s Sprite, dt float64) (got []int) {
		for range 6 {
			s.Advance(dt)
			got = append(got, s.Frame)
		}
		return got
	}
	assert.Equal(t, []int{0, 1, 1, 2, 2, 0}, frames(Sprite{Frames: 3, Rate: 10}, 0.05))
	assert.Equal(t, []int{0, 1, 1, 2, 2, 2}, frames(Sprite{Frames: 3, Rate: 10, Once: true}, 0.05))
	assert.Equal(t, []int{1, 2, 0, 1, 2, 0}, frames(Sprite{Frames: 3, Rate: 10}, 0.4), "several at once")
	assert.Equal(t, []int{2, 2, 2, 2, 2, 2}, frames(Sprite{Frame: 2, Rate: 10}, 1), "it does not play")
}

func TestSpriteCheck(t *testing.T) {
	sheet := func(first, frame, frames int) error {
		s := Sprite{Image: "a.png", FrameSize: Vec2{X: 16, Y: 8}, First: first, Frame: frame, Frames: frames}
		return s.Check(70, 16) // 4 by 2 frames, and some pixels to spare
	}
	assert.NoError(t, sheet(0, 7, 0))
	assert.NoError(t, sheet(4, 0, 4))
	assert.EqualError(t, sheet(4, 0, 5), "there is no frame 8 in a.png: its frames are 0 to 7")
	assert.Error(t, sheet(-1, 0, 0))
	assert.Error(t, sheet(0, -1, 0))
	assert.Error(t, (&Sprite{FrameSize: Vec2{X: 16}}).Check(70, 16))
	assert.Error(t, (&Sprite{FrameSize: Vec2{X: 80, Y: 8}}).Check(70, 16))
	assert.NoError(t, (&Sprite{}).Check(70, 16))
	assert.Error(t, (&Sprite{Frame: 1}).Check(70, 16))
}
