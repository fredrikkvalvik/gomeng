package engine

import (
	"errors"
	"fmt"
	"image"
	_ "image/png" // the only image format games use
	"io/fs"
	"iter"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// images holds the images of a game by path, each loaded once. One that is not there
// is nil.
type images map[api.ImageRef]*graphics.Image

// changes knows when files of the game change. In release builds they never do.
type changes interface {
	// Changed returns those of the files that have changed since the last time. It
	// never blocks.
	Changed(files iter.Seq[paths.InGame]) []paths.InGame
}

// loadAll loads images, also after one that is not there. Empty paths have not been
// chosen yet.
func (im images) loadAll(files fs.FS, all ...api.ImageRef) error {
	var problems []error
	for _, path := range all {
		if path.IsSet() {
			problems = append(problems, im.load(files, path))
		}
	}
	return errors.Join(problems...)
}

// has says if something has asked for an image.
func (im images) has(path api.ImageRef) bool {
	_, ok := im[path]
	return ok
}

// load makes sure the image at path is there.
func (im images) load(files fs.FS, path api.ImageRef) error {
	if im[path] != nil {
		return nil
	}
	im[path] = nil // so that it is noticed when the file comes
	return im.read(files, path)
}

// read takes the image from its file. If that fails, the old one stays.
func (im images) read(files fs.FS, path api.ImageRef) error {
	img, err := readImage(files, path)
	if err != nil {
		return err
	}
	im[path] = graphics.NewImage(img)
	return nil
}

func readImage(files fs.FS, path api.ImageRef) (image.Image, error) {
	file, err := files.Open(path.String())
	if err != nil {
		return nil, fmt.Errorf("load image: %w", err)
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("load image %s: %w", path, err)
	}
	if size := img.Bounds().Size(); max(size.X, size.Y) > graphics.LargestSide {
		return nil, fmt.Errorf("load image %s: it is %d by %d pixels, and a side can have %d at most", path, size.X, size.Y, graphics.LargestSide)
	}
	return img, nil
}

// shownFiles goes through the files of all images and models.
func (g *game) shownFiles() iter.Seq[paths.InGame] {
	return func(yield func(paths.InGame) bool) {
		for path := range g.images {
			if !yield(filekind.FileOf(path)) {
				return
			}
		}
		g.models.files()(yield)
	}
}

// reloadImages loads the images and models again whose files have changed.
func (g *game) reloadImages() {
	changed := g.files.Changed(g.shownFiles())
	if len(changed) == 0 {
		return
	}
	for _, file := range changed {
		if image := api.RefTo[api.ImageRef](string(filekind.NameOf(file))); g.images.has(image) {
			if err := g.images.read(g.source, image); err != nil {
				g.logger().Warn("image not reloaded, keeping the old one", "error", err)
			}
		}
		for _, path := range g.models.from(file) {
			if err := g.models.read(g.source, path); err != nil {
				g.logger().Warn("model not reloaded, keeping the old one", "error", err)
			}
		}
	}
	g.lookAgain()
	g.editor.Redraw()
}
