package ui

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func filesNamed(paths ...string) (files []session.File) {
	for _, p := range paths {
		files = append(files, session.File{Path: p, Kind: filekind.Of(p)})
	}
	return files
}

var someFiles = filesNamed("assets/hero.png", "assets/rocks/big.glb", "assets/rocks/moss.png", "assets/rocks/old/big rock.glb", "assets/sounds/click.wav")

func TestCardsInAFolder(t *testing.T) {
	for name, c := range map[string]struct {
		kind, folder, search string
		want                 []string
	}{
		"folders first":              {anyKind, "assets", "", []string{"assets/rocks", "assets/sounds", "assets/hero.png"}},
		"only folders with the kind": {api.FileModel, "assets", "", []string{"assets/rocks"}},
		"inside":                     {api.FileModel, "assets/rocks", "", []string{"assets/rocks/old", "assets/rocks/big.glb"}},
		"search goes deeper":         {anyKind, "assets", "BIG", []string{"assets/rocks/big.glb", "assets/rocks/old/big rock.glb"}},
		"every word":                 {anyKind, "assets", "rock old", []string{"assets/rocks/old/big rock.glb"}},
		"search by folder":           {api.FileImage, "assets", "rocks", []string{"assets/rocks/moss.png"}},
		"not by its ending":          {anyKind, "assets", "glb", nil},
		"nothing":                    {api.FileFont, "assets", "", nil},
	} {
		var got []string
		for _, card := range cardsIn(someFiles, c.kind, c.folder, c.search) {
			got = append(got, card.path())
		}
		assert.Equal(t, c.want, got, name)
	}
}

const towerIcon = "data/towers/wall/Icon/5"

// newFileScreen shows an entry of data with an image.
func newFileScreen(t *testing.T) *screen {
	t.Helper()
	s := newScreen(t)
	v := towersView()
	v.Dir, v.Files = t.TempDir(), someFiles
	v.Tables[1].Fields = append(v.Tables[1].Fields[:len(towerFields):len(towerFields)],
		api.FieldShape{Name: "Icon", Shape: api.Shape{Kind: api.KindString}, File: api.FileImage})
	v.Tables[1].Fresh = append(v.Tables[1].Fresh, api.Field{Name: "Icon", Value: text("")})
	v.Tables[1].Entries[1].Fields = []api.Field{{Name: "Icon", Value: text("assets/rocks/moss.png")}}
	s.show(v)
	s.m.table.Set("towers")
	s.m.entry.Set("wall")
	s.frame()
	return s
}

func TestPickAFile(t *testing.T) {
	s := newFileScreen(t)
	s.press(towerIcon + "/file")
	assert.True(t, s.m.asking())
	b := s.m.picker.browser
	assert.Equal(t, "assets/rocks", b.folder.Get(), "it begins where the file is")
	assert.Equal(t, []fileCard{{file: someFiles[2]}}, b.shown.Get(), "only images")
	s.press("pick-file/up")
	assert.Equal(t, "assets", b.folder.Get())
	s.press("pick-file/assets/rocks")
	assert.Equal(t, "assets/rocks", b.folder.Get())
	s.press("pick-file/up")
	s.press("pick-file/assets/hero.png")
	assert.False(t, s.m.asking())
	s.press(towerIcon + "/file")
	s.press("file-picker-none")
	assert.Equal(t, []any{setTower("wall", "Icon", text("assets/hero.png")), setTower("wall", "Icon", api.Value{})}, []any{s.r.data[0], s.r.data[1]})
}

func TestEnterPicksTheFirstFileFound(t *testing.T) {
	s := newFileScreen(t)
	s.press(towerIcon + "/file")
	s.press("pick-file/up")
	s.typeOver("pick-file/search", "her")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	require.Len(t, s.r.data, 1)
	assert.Equal(t, setTower("wall", "Icon", text("assets/hero.png")), s.r.data[0])
}

func TestAMissingFileIsMarked(t *testing.T) {
	s := newFileScreen(t)
	assert.False(t, s.shown(towerIcon+"/missing"))
	s.m.files.Set(someFiles[:2])
	s.frame()
	assert.True(t, s.shown(towerIcon+"/missing"))
	path := filepath.Join(s.m.dir.Get(), "elsewhere.png")
	require.NoError(t, os.WriteFile(path, nil, 0o644))
	assert.False(t, s.m.isMissing("elsewhere.png", nil), "a path outside of the folder can be right too")
	assert.False(t, s.m.isMissing(noChoice, nil))
	assert.False(t, s.m.isMissing(scene.PixelFont, nil), "the engine has that one")
}

func TestThumbnails(t *testing.T) {
	dir := t.TempDir()
	save := func(name string, w, h int) {
		picture := image.NewNRGBA(image.Rect(0, 0, w, h))
		for i := range w * h {
			picture.SetNRGBA(i%w, i/w, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
		}
		file, err := os.Create(filepath.Join(dir, name))
		require.NoError(t, err)
		defer file.Close()
		require.NoError(t, png.Encode(file, picture))
	}
	save("small.png", 16, 8)
	save("large.png", 1000, 300)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.png"), []byte("no"), 0o644))
	var woken atomic.Int32
	thumbs := newThumbnails(func() { woken.Add(1) })
	now := time.Now()
	files := filesNamed("small.png", "large.png", "broken.png")
	for i := range files {
		files[i].Changed = now
		assert.Nil(t, thumbs.of(dir, files[i]))
	}
	require.Eventually(t, func() bool { return woken.Load() == 3 }, 2*time.Second, time.Millisecond)
	assert.Equal(t, image.Pt(128, 64), thumbs.of(dir, files[0]).Pixels().Rect.Size())
	large := thumbs.of(dir, files[1]).Pixels()
	assert.Equal(t, image.Pt(128, 38), large.Rect.Size())
	assert.Equal(t, color.RGBA{R: 200, G: 100, B: 50, A: 255}, large.RGBAAt(60, 20))
	assert.Nil(t, thumbs.of(dir, files[2]))
	assert.Equal(t, int32(3), woken.Load(), "none is made twice")

	files[0].Changed = now.Add(time.Second)
	assert.NotNil(t, thumbs.of(dir, files[0]), "the old one shows until the new one is there")
	require.Eventually(t, func() bool { return woken.Load() == 4 }, 2*time.Second, time.Millisecond)
}
