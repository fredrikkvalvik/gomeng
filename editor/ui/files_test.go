package ui

import (
	"image"
	"image/color"
	"image/png"
	"maps"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func filesNamed(all ...paths.InGame) (files []session.File) {
	for _, p := range all {
		files = append(files, session.File{Path: p, Kind: filekind.Of(p)})
	}
	return files
}

func TestCardsInAFolder(t *testing.T) {
	files := filesNamed("assets/hero.png", "assets/rocks/big.glb", "assets/rocks/moss.png", "assets/rocks/old/big rock.glb", "assets/sounds/click.wav")
	towers := session.Table{Name: "towers", Entries: []api.DataEntry{{Key: "archer"}, {Key: "assets/v1.5"}}}
	all := append([]asset{pixelFont}, assetsOf(files, []session.Table{towers}, []paths.InGame{"templates/arrow.toml"}, []paths.InGame{"scenes/main.toml"})...)
	image, model, font := api.RefKind{What: api.RefImage}, api.RefKind{What: api.RefModel}, api.RefKind{What: api.RefFont}
	for name, c := range map[string]struct {
		kind   api.RefKind
		folder paths.InGame
		search string
		want   []string
	}{
		"folders first":                  {anyKind, "assets", "", []string{"assets/rocks", "assets/sounds", "assets/hero.png"}},
		"only folders with the kind":     {model, "assets", "", []string{"assets/rocks"}},
		"inside":                         {model, "assets/rocks", "", []string{"assets/rocks/old", "assets/rocks/big.glb"}},
		"search goes deeper":             {anyKind, "assets", "BIG", []string{"assets/rocks/big.glb", "assets/rocks/old/big rock.glb"}},
		"search in other folders":        {anyKind, "assets/rocks", "hero", []string{"assets/hero.png"}},
		"every word":                     {anyKind, "assets", "rock old", []string{"assets/rocks/old/big rock.glb"}},
		"search by folder":               {image, "assets", "rocks", []string{"assets/rocks/moss.png"}},
		"not by its ending":              {anyKind, "assets", "glb", nil},
		"nothing":                        {model, "assets/sounds", "", nil},
		"the font of the engine":         {font, "assets", "", []string{"pixel"}},
		"entries, which have no folders": {api.RefKind{What: api.RefData, Table: "towers"}, "assets", "", []string{"archer", "assets/v1.5"}},
		"all of a key counts":            {api.RefKind{What: api.RefData, Table: "towers"}, "assets", "1.5", []string{"assets/v1.5"}},
		"templates":                      {templateKind, "assets", "", []string{"arrow"}},
		"scenes":                         {sceneKind, "assets", "", []string{"main"}},
		"only what is in the folder":     {anyKind, "assets", "main", nil},
	} {
		var got []string
		for _, card := range cardsIn(all, c.kind, c.folder, c.search) {
			got = append(got, card.path())
		}
		assert.Equal(t, c.want, got, name)
	}
}

func TestWhatIsNotMissing(t *testing.T) {
	m := newModel()
	m.dir.Set(paths.OnDisk(t.TempDir()))
	require.NoError(t, os.WriteFile(string(m.dir.Get().Join("elsewhere.png")), nil, 0o644))
	image := api.RefKind{What: api.RefImage}
	assert.False(t, m.isMissing(asset{image, "elsewhere.png"}, nil), "a path outside of the folder can be right too")
	assert.False(t, m.isMissing(asset{image, ""}, nil))
	assert.False(t, m.isMissing(pixelFont, nil), "the engine has that one")
	assert.True(t, m.isMissing(asset{image, "assets/gone.png"}, nil))
	assert.True(t, m.isMissing(asset{sceneKind, "gone"}, nil))
	assert.False(t, m.isMissing(asset{api.RefKind{What: api.RefData, Table: "towers"}, "gone"}, nil), "the game has not said what there is")
	m.tables.Set([]session.Table{{Name: "towers"}})
	assert.True(t, m.isMissing(asset{api.RefKind{What: api.RefData, Table: "towers"}, "gone"}, nil))
}

// A picture is loaded whenever it is painted, so that must not look at the file.
func TestAPictureIsReadWhenItsFileWasWritten(t *testing.T) {
	path := paths.OnDisk(t.TempDir()).Join("hero.png")
	save := func(side int) {
		file, err := os.Create(string(path))
		require.NoError(t, err)
		defer file.Close()
		require.NoError(t, png.Encode(file, image.NewNRGBA(image.Rect(0, 0, side, side))))
	}
	var picture pictureFile
	written := time.Now()
	require.Error(t, picture.load(path, time.Time{}), "there is no file yet")
	save(4)
	require.Error(t, picture.load(path, time.Time{}), "nobody has seen it")
	require.NoError(t, picture.load(path, written))
	save(8)
	require.NoError(t, picture.load(path, written))
	assert.Equal(t, 4, picture.size.X, "it was painted again, and not read")
	require.NoError(t, picture.load(path, written.Add(time.Second)))
	assert.Equal(t, 8, picture.size.X)
}

func TestThumbnails(t *testing.T) {
	dir := paths.OnDisk(t.TempDir())
	save := func(name paths.OnDisk, w, h int) {
		picture := image.NewNRGBA(image.Rect(0, 0, w, h))
		for i := range w * h {
			picture.SetNRGBA(i%w, i/w, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
		}
		file, err := os.Create(string(dir.Join(name)))
		require.NoError(t, err)
		defer file.Close()
		require.NoError(t, png.Encode(file, picture))
	}
	save("small.png", 16, 8)
	save("large.png", 1000, 300)
	require.NoError(t, os.WriteFile(string(dir.Join("broken.png")), []byte("no"), 0o644))
	var woken atomic.Int32
	thumbs := newThumbnails(func() { woken.Add(1) }, nil)
	now := time.Now()
	files := filesNamed("small.png", "large.png", "broken.png")
	times := func(small time.Time) map[paths.InGame]time.Time {
		return map[paths.InGame]time.Time{"small.png": small, "large.png": now, "broken.png": now}
	}
	thumbs.follow(dir, times(now), nil)
	for _, file := range files {
		assert.Nil(t, thumbs.of(file))
	}
	require.Eventually(t, func() bool { return woken.Load() == 4 }, 2*time.Second, time.Millisecond)
	assert.Equal(t, image.Pt(128, 64), thumbs.of(files[0]).Pixels().Rect.Size())
	large := thumbs.of(files[1]).Pixels()
	assert.Equal(t, image.Pt(128, 38), large.Rect.Size())
	assert.Equal(t, color.RGBA{R: 200, G: 100, B: 50, A: 255}, large.RGBAAt(60, 20))
	assert.Nil(t, thumbs.of(files[2]))
	thumbs.follow(dir, times(now), []api.DataEntry{{Key: "new"}})
	require.Eventually(t, func() bool { return woken.Load() == 5 }, 2*time.Second, time.Millisecond, "it paints again")
	thumbs.of(files[0])
	assert.False(t, thumbs.working, "an image does not depend on the sheets")

	thumbs.follow(dir, times(now.Add(time.Second)), nil)
	old := thumbs.of(files[0])
	assert.NotNil(t, old, "the old one shows until the new one is there")
	require.Eventually(t, func() bool { return thumbs.of(files[0]) != old }, 2*time.Second, time.Millisecond)
}

func TestThumbnailsThatTheGameDraws(t *testing.T) {
	asked := make(chan paths.InGame, 9)
	thumbs := newThumbnails(func() {}, func(file paths.InGame) { asked <- file })
	next := func() paths.InGame {
		select {
		case file := <-asked:
			return file
		case <-time.After(2 * time.Second):
			return "nothing"
		}
	}
	draw := func(file paths.InGame, uses ...paths.InGame) {
		thumbs.take(protocol.Thumbnail{File: file, Uses: uses, Pixels: make([]byte, 4*thumbnailSide*thumbnailSide)})
	}
	now := time.Now()
	times := map[paths.InGame]time.Time{"templates/goblin.toml": now, "assets/rock.glb": now, "assets/skin.png": now}
	thumbs.follow("game", times, nil)
	goblin, rock := session.File{Path: "templates/goblin.toml", Kind: api.RefTemplate}, session.File{Path: "assets/rock.glb", Kind: api.RefModel}
	assert.Nil(t, thumbs.of(goblin))
	assert.Equal(t, goblin.Path, next())
	assert.Nil(t, thumbs.of(rock))
	assert.Empty(t, asked, "one at a time")
	draw("templates/other.toml")
	assert.Equal(t, goblin.Path, next(), "that was an answer to something else")
	draw(goblin.Path, goblin.Path, "assets/skin.png")
	assert.Equal(t, rock.Path, next())
	thumbs.take(protocol.Thumbnail{File: rock.Path})
	assert.NotNil(t, thumbs.of(goblin))
	assert.Nil(t, thumbs.of(rock), "there is nothing to see")

	times = maps.Clone(times)
	times["assets/skin.png"] = now.Add(time.Second)
	thumbs.follow("game", times, nil)
	assert.NotNil(t, thumbs.of(goblin))
	assert.Equal(t, goblin.Path, next(), "its image has changed")
	thumbs.of(rock)
	thumbs.follow("other game", times, nil)
	assert.Nil(t, thumbs.of(goblin))
	assert.Equal(t, goblin.Path, next(), "the old game does not hold it up")
	draw(goblin.Path)
	assert.Empty(t, asked)

	thumbs.follow("other game", times, []api.DataEntry{{Key: "sheet"}})
	thumbs.of(goblin)
	assert.Equal(t, goblin.Path, next(), "it can be from a sheet")
}
