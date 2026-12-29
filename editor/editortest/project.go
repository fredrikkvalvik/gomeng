package editortest

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"maps"
	"os"
	"path/filepath"

	"github.com/stretchr/testify/require"
)

// Project is a small game for tests: the contents of its files, by their paths. Its scripts
// and types of data are those that the test package registers, as a real game does. It needs
// scenes/main.toml, and scenes/global.toml is its global scene if it has one.
type Project map[string]string

// With returns the project with one more file, or another one in place of the one there is.
func (p Project) With(path, content string) Project {
	with := maps.Clone(p)
	with[path] = content
	return with
}

// Without returns the project without a file.
func (p Project) Without(path string) Project {
	without := maps.Clone(p)
	delete(without, path)
	return without
}

func (p Project) writeTo(t require.TestingT, dir string) {
	for path, content := range p {
		write(t, dir, path, content)
	}
}

func write(t require.TestingT, dir, path, content string) {
	path = filepath.Join(dir, path)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

// Image returns the contents of a PNG file of a size in pixels, all in one colour.
func Image(width, height int) string {
	img := image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{color.NRGBA{R: 200, G: 120, B: 40, A: 255}})
	var file bytes.Buffer
	if err := png.Encode(&file, img); err != nil {
		panic(err) // only for a size that no image can have
	}
	return file.String()
}
