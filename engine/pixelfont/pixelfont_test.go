package pixelfont

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/math/fixed"
)

// picture draws a letter with # and spaces, one line for each row of pixels.
func picture(t *testing.T, f *Face, r rune) string {
	t.Helper()
	box, mask, from, _, ok := f.Glyph(fixed.P(0, 0), r)
	require.True(t, ok)
	var lines []string
	for y := range box.Dy() {
		var line strings.Builder
		for x := range box.Dx() {
			if _, _, _, a := mask.At(from.X+x, from.Y+y).RGBA(); a != 0 {
				line.WriteByte('#')
			} else {
				line.WriteByte(' ')
			}
		}
		lines = append(lines, strings.TrimRight(line.String(), " "))
	}
	return strings.Join(lines, "\n")
}

func TestFonts(t *testing.T) {
	small, err := Small()
	require.NoError(t, err)
	large, err := Large()
	require.NoError(t, err)
	assert.Equal(t, 8, small.Height())
	assert.Equal(t, 10, large.Height())
	assert.Equal(t, "\n####\n#\n###\n#\n#\n####\n", picture(t, small, 'E'))
	for _, r := range "æøåÆØÅéü€–…“”" {
		assert.Contains(t, small.glyphs, r)
		assert.Contains(t, large.glyphs, r)
	}
	assert.Equal(t, picture(t, small, '?'), picture(t, small, '漢'), "it has no such letter")
	width, _ := large.GlyphAdvance('W')
	assert.Equal(t, 6, width.Round())
}

func TestBrokenFont(t *testing.T) {
	_, err := parse([]byte("FONT_ASCENT x\n"))
	assert.ErrorContains(t, err, "line 1")
	_, err = parse([]byte("BITMAP\nF0\n"))
	assert.ErrorContains(t, err, "bitmap is broken")
}
