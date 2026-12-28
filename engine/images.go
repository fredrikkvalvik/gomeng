package engine

import (
	"errors"
	"fmt"
	"image"
	_ "image/png" // the only image format games use
	"io/fs"
	"iter"
	"maps"

	"github.com/fredrikkvalvik/gomeng/engine/graphics"
)

// images holds the images of a game by path, each loaded once. One that is not there
// is nil.
type images map[string]*graphics.Image

// imageFiles knows when the files of images change. In release builds they never do.
type imageFiles interface {
	// Changed returns those of the files that have changed since the last time. It
	// never blocks.
	Changed(paths iter.Seq[string]) []string
}

// loadAll loads images, also after one that is not there. Empty paths have not been
// chosen yet.
func (im images) loadAll(files fs.FS, paths ...string) error {
	var problems []error
	for _, path := range paths {
		if path != "" {
			problems = append(problems, im.load(files, path))
		}
	}
	return errors.Join(problems...)
}

// load makes sure the image at path is there.
func (im images) load(files fs.FS, path string) error {
	if im[path] != nil {
		return nil
	}
	im[path] = nil // so that it is noticed when the file comes
	return im.read(files, path)
}

// read takes the image from its file. If that fails, the old one stays.
func (im images) read(files fs.FS, path string) error {
	file, err := files.Open(path)
	if err != nil {
		return fmt.Errorf("load image: %w", err)
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("load image %s: %w", path, err)
	}
	im[path] = graphics.NewImage(img)
	return nil
}

// reloadImages loads the images again whose files have changed.
func (g *game) reloadImages() {
	changed := g.files.Changed(maps.Keys(g.images))
	if len(changed) == 0 {
		return
	}
	for _, path := range changed {
		if err := g.images.read(g.source, path); err != nil {
			g.logger().Warn("image not reloaded, keeping the old one", "error", err)
		}
	}
	g.lookAgain()
	g.editor.Redraw()
}
