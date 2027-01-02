package engine

import (
	"image"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
)

// viewer is an editor that looks at a preview.
type viewer struct {
	editorlink.Link
	wants    *editorlink.Preview
	others   []editorlink.Preview // beside that
	problems []string
}

func (v *viewer) WantsPreviews() []editorlink.Preview {
	all := slices.Clone(v.others)
	if v.wants != nil {
		all = append(all, *v.wants)
	}
	return all
}

func (v *viewer) SendPreview(p editorlink.PreviewPicture) bool {
	v.problems = append(v.problems, p.Problem)
	return true
}

func (v *viewer) ask(table api.TableName, key api.EntryKey) {
	v.wants = &editorlink.Preview{Of: api.DataID{Table: table, Key: key}, Speed: 1, Size: image.Pt(200, 200)}
	v.problems = nil
}

// previewed starts a game in dir with an editor. In a release build, that can only be
// testdata/world, whose scripts are compiled into the test.
func previewed(t testing.TB, dir string) (*game, *viewer) {
	t.Helper()
	t.Chdir(dir)
	settings, err := data.LoadSettings(os.DirFS("."))
	require.NoError(t, err)
	settings.Width, settings.Height, settings.UnitPixels, settings.SmallScreen, settings.WholeSteps = 320, 180, 16, true, true
	g, err := newGame(settings, scripts.Host())
	require.NoError(t, err)
	g.adjust = func(s *api.GameSettings) { *s = settings }
	require.NoError(t, g.open(settings.Start))
	v := &viewer{Link: editorlink.None}
	g.editor = v
	t.Cleanup(g.scripts.Close)
	t.Cleanup(func() {
		v.wants, v.others = nil, nil
		g.previews.update(g)
		if g.previews.spare != nil {
			g.previews.spare.close()
		}
	})
	return g, v
}

// waitForPreview returns when the copy of the scripts is there.
func waitForPreview(t testing.TB, g *game) {
	t.Helper()
	require.Eventually(t, func() bool {
		g.previews.update(g)
		return !slices.ContainsFunc(g.previews.open, func(p *previewer) bool { return p.game == nil })
	}, 10*time.Second, time.Millisecond)
}
