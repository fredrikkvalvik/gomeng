package editortest

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"maps"
	"os"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Project is a small game for tests: the contents of its files, by their paths. Its scripts
// and types of data are those that the test package registers, as a real game does. It needs
// scenes/main.toml. Without a game.toml it gets one that starts with that scene, and has
// scenes/global.toml as its global scene if that is there.
type Project map[paths.InGame]string

// With returns the project with one more file, or another one in place of the one there is.
func (p Project) With(file paths.InGame, content string) Project {
	with := maps.Clone(p)
	with[file] = content
	return with
}

// Without returns the project without a file.
func (p Project) Without(file paths.InGame) Project {
	without := maps.Clone(p)
	delete(without, file)
	return without
}

func (p Project) writeTo(t require.TestingT, dir paths.OnDisk) {
	settings := usualSettings
	if _, ok := p[filekind.FileOf(api.RefTo[api.SceneRef]("global"))]; ok {
		settings += "global = \"global\"\n"
	}
	write(t, dir, data.FileOf(api.SettingsTable), settings)
	for file, content := range p {
		write(t, dir, file, content)
	}
}

const usualSettings = "format = 1\ntitle = \"Test\"\nstart = \"main\"\n"

func write(t require.TestingT, dir paths.OnDisk, file paths.InGame, content string) {
	path := file.OnDisk(dir)
	require.NoError(t, os.MkdirAll(string(path.Folder()), 0o755))
	require.NoError(t, os.WriteFile(string(path), []byte(content), 0o644))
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
