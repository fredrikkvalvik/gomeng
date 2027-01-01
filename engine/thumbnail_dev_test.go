//go:build dev

package engine

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

func TestThumbnails(t *testing.T) {
	root, err := os.Getwd()
	require.NoError(t, err)
	const side = 128
	size := image.Pt(side, side)
	for name, files := range map[string][]paths.InGame{
		"ferry": {"assets/whale.glb", "templates/isle.toml"}, "defense": {"templates/tower.toml"}, "bird": {"templates/pipes.toml"},
	} {
		g, _ := previewed(t, filepath.Join(root, "../examples", name))
		window.Do(func() {
			for _, file := range files {
				pixels, uses := g.thumbnail(file, side)
				require.Len(t, pixels, 4*side*side, file)
				seen := drawnOn(pixels, size)
				assert.Greater(t, max(seen.Dx(), seen.Dy()), side/2, "%s fills it", file)
				assert.False(t, seen.Min.X == 0 || seen.Min.Y == 0 || seen.Max.X == side || seen.Max.Y == side, "%s has some space around it, but takes %v", file, seen)
				assert.Contains(t, uses, file)
			}
			if name == "defense" {
				_, uses := g.thumbnail("templates/tower.toml", side)
				assert.Contains(t, uses, paths.InGame("assets/things.png"), "the image of its sheet")
				pixels, uses := g.thumbnail("templates/gone.toml", side)
				assert.Nil(t, pixels)
				assert.Contains(t, uses, paths.InGame("templates/gone.toml"), "it may come")
			}
		})
	}
}
