package session

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestListingFiles(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	write := func(file paths.InGame, text string) { writeFile(t, file.OnDisk(dir), text) }
	a := &assets{dir: dir}
	kinds := func(before []File) map[paths.InGame]api.RefType {
		found := map[paths.InGame]api.RefType{}
		for _, f := range a.list(before) {
			found[f.Path] = f.Kind
		}
		return found
	}
	assert.Empty(t, a.list([]File{{Path: "assets/gone.png"}}), "there is no directory")

	write("assets/hero.png", "")
	write("assets/hero.aseprite", "")
	write("assets/.hidden.png", "")
	write("assets/.git/old.png", "")
	write("assets/sounds/ui/click.wav", "")
	write("assets/broken.gltf", "{")
	write("assets/rocks/rock.gltf", `{"asset":{"version":"2.0"},"images":[{"uri":"my%20bark.png"}],"buffers":[{"uri":"rock.bin","byteLength":1}]}`)
	write("assets/rocks/my bark.png", "")
	write("assets/rocks/moss.png", "")
	write("elsewhere/hero.png", "")
	want := map[paths.InGame]api.RefType{
		"assets/hero.png": api.RefImage, "assets/sounds/ui/click.wav": api.RefSound,
		"assets/broken.gltf": api.RefModel, "assets/rocks/rock.gltf": api.RefModel, "assets/rocks/moss.png": api.RefImage,
	}
	assert.Equal(t, want, kinds(nil))
	assert.Equal(t, want, kinds(nil), "with what is known of the model")

	write("assets/rocks/rock.gltf", `{"asset":{"version":"2.0"}}`)
	later := time.Now().Add(time.Second)
	require.NoError(t, os.Chtimes(string(dir.Join("assets/rocks/rock.gltf")), later, later))
	want["assets/rocks/my bark.png"] = api.RefImage
	assert.Equal(t, want, kinds(nil), "the model has let go of it")
}

func TestNewFilesShowUp(t *testing.T) {
	s, _ := running(t)
	path := s.dir.Join("assets/new.png")
	writeFile(t, path, "")
	s.waitFor(t, "the file", func(v View) bool {
		return len(v.Files) == 1 && v.Files[0].Path == "assets/new.png" && v.Files[0].Kind == api.RefImage
	})
	require.NoError(t, os.Remove(string(path)))
	s.waitFor(t, "no file", func(v View) bool { return len(v.Files) == 0 })
}

func TestTheTimesOfFiles(t *testing.T) {
	s, _ := running(t)
	write := func(file paths.InGame) time.Time {
		path := file.OnDisk(s.dir)
		writeFile(t, path, "")
		info, err := os.Stat(string(path))
		require.NoError(t, err)
		return info.ModTime()
	}
	for _, file := range []paths.InGame{"assets/new.png", "assets/rock.bin", "templates/goblin.toml"} {
		written := write(file)
		s.waitFor(t, string(file), func(v View) bool { return v.Changed[file].Equal(written) })
	}
}
