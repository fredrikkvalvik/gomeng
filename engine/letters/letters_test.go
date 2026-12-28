package letters

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/fredrikkvalvik/gomeng/engine/pixelfont"
)

func faces(t *testing.T) map[string]Face {
	t.Helper()
	f, err := Parse(goregular.TTF)
	require.NoError(t, err)
	small, err := pixelfont.Small()
	require.NoError(t, err)
	return map[string]Face{"outline": f.Face(24), "pixel": Pixel(small)}
}

func TestLay(t *testing.T) {
	for name, face := range faces(t) {
		letters := Lay("æø å\r\nÅ\n", face, Start, 30)
		require.Len(t, letters, 4, "%s: a space has no image", name)
		assert.Less(t, letters[0].At.X, letters[1].At.X, name)
		assert.Greater(t, letters[3].At.Y, letters[0].At.Y+10, "%s: the next line", name)

		width, height := Measure("æøå\nÅ\n", face, 30)
		assert.Equal(t, Width("æøå", face), width, "%s: the longest line", name)
		_, one := Measure("Å", face, 30)
		assert.Equal(t, one+30, height, name)

		first := func(align Align) float64 { return Lay("oooo", face, align, 30)[0].At.X }
		wide := Width("oooo", face)
		assert.InDelta(t, first(Start)-wide/2, first(Center), 1, name)
		assert.InDelta(t, first(Start)-wide, first(End), 1, name)

		again := Lay("æ", face, Start, 30)
		assert.Same(t, letters[0].Image, again[0].Image, "%s: each image is made once", name)
	}
}

// Letters that are small are drawn a bit to the right or left, so that they are evenly
// apart.
func TestPlacesBetweenPixels(t *testing.T) {
	f, err := Parse(goregular.TTF)
	require.NoError(t, err)
	different := func(size float64) int {
		images := map[any]bool{}
		for _, l := range Lay("llllllllllllllllllllllllllllllll", f.Face(size), Start, 0) {
			images[l.Image] = true
		}
		return len(images)
	}
	assert.Greater(t, different(13), 2)
	assert.Equal(t, 1, different(100))
}

// Text from the right begins on the right, but numbers in there do not.
func TestOrder(t *testing.T) {
	f, err := Parse(goregular.TTF) // it has no Hebrew letters, but what stands for them is placed too
	require.NoError(t, err)
	line := f.shape("ab שלום 12", 20)
	var order []int
	for _, g := range line.glyphs {
		order = append(order, g.TextIndex())
	}
	assert.Equal(t, []int{0, 1, 2, 8, 9, 7, 6, 5, 4, 3}, order)
}

func TestBrokenFont(t *testing.T) {
	_, err := Parse([]byte("no font"))
	assert.Error(t, err)
}
