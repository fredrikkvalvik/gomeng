//go:build dev

package engine

import (
	"image"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestAChangedImageIsNoticed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.png")
	paintFile(t, path, image.Pt(4, 4))
	h := newPainter(t, part(t, "a", "", &scene.Sprite{Image: api.RefTo[api.ImageRef](path)}))
	h.redraws()
	h.g.files = newChanges()
	paintFile(t, path, image.Pt(8, 6))
	require.Eventually(t, func() bool {
		h.g.reloadImages()
		return h.shows("a").Size() == image.Pt(8, 6)
	}, 5*time.Second, 10*time.Millisecond)
}
