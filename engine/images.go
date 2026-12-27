package engine

import (
	"fmt"
	"image"
	_ "image/png" // the only image format games use
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

// images holds the images of a game by path, each loaded once.
type images map[string]*ebiten.Image

// load makes sure the image at path is there.
func (im images) load(path string) error {
	if _, ok := im[path]; ok {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("load image: %w", err)
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("load image %s: %w", path, err)
	}
	im[path] = ebiten.NewImageFromImage(img)
	return nil
}
