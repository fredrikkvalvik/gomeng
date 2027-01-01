package session

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// level returns the file of one of the scenes that makeLarge makes.
func level(i int) paths.InGame { return filekind.Path(api.RefScene, fmt.Sprintf("level-%d", i)) }

// makeLarge fills a game with as much as a large one could have: 200 scenes with 50
// entities or placed templates each, 200 templates, and 5000 weapons.
func (s *studio) makeLarge() {
	s.t.Helper()
	for i := range 200 {
		template := scene.New()
		top := template.Add(fmt.Sprintf("Thing %d", i))
		for range 4 {
			require.NoError(s.t, template.Add("Part").SetParent(top))
		}
		contents, err := template.Encode()
		require.NoError(s.t, err)
		s.writeTemplate(fmt.Sprintf("thing-%d.toml", i), string(contents))

		text := strings.Builder{}
		text.WriteString("format = 2\n")
		for j := range 40 {
			fmt.Fprintf(&text, "\n[[entity]]\nid = \"e%d\"\nname = \"Enemy\"\n\n[[entity.component]]\ntype = \"Script\"\nname = \"Mover\"\nfields = { Holds = \"w%d\" }\n", j, i)
		}
		for j := range 10 {
			fmt.Fprintf(&text, "\n[[entity]]\nid = \"p%d\"\ntemplate = \"thing-%d\"\n", j, (i+j)%200)
		}
		require.NoError(s.t, os.WriteFile(level(i).OnDisk(s.dir), []byte(text.String()), 0o644))
	}
	var entries strings.Builder
	entries.WriteString("format = 1\n")
	for i := range 5000 {
		fmt.Fprintf(&entries, "\n[[entry]]\nkey = \"w%d\"\nlevels = [\"shared\"]\n", i)
	}
	s.writeData("weapons.toml", entries.String())
	s.waitFor(s.t, "all of it", func(v View) bool {
		return len(v.Scenes) == 201 && len(v.Templates) == 200 && len(s.table("weapons").Entries) == 5000
	})
}

func TestALargeGame(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	s, _ := withWeapons(t)
	s.makeLarge()
	// Other tests can keep the computer busy, so one try of a few has to be fast enough.
	within := func(limit time.Duration, what string, do func(try int)) {
		t.Helper()
		fastest := time.Duration(math.MaxInt64)
		for try := 0; try < 5 && fastest >= limit; try++ {
			start := time.Now()
			do(try)
			fastest = min(fastest, time.Since(start))
		}
		t.Log(what, fastest)
		assert.Less(t, fastest, limit, what)
	}
	look := func(int) {
		uses, err := s.Uses()
		require.NoError(t, err)
		assert.Equal(t, 200*(40+10)+5000+1, len(uses), "entries, placed templates, and the start scene")
	}
	within(2*time.Second, "finding uses for the first time", look)
	within(200*time.Millisecond, "finding uses again", look)
	name := "w7"
	within(200*time.Millisecond, "renaming an entry", func(try int) {
		require.NoError(t, s.RenameEntry("weapons", name, fmt.Sprintf("sword-%d", try)))
		name = fmt.Sprintf("sword-%d", try)
	})
	assert.Equal(t, []paths.InGame{level(7)}, s.viewer.view().UnsavedScenes)
	within(200*time.Millisecond, "opening a scene", func(try int) { require.NoError(t, s.OpenScene(level(8+try))) })
	within(200*time.Millisecond, "an edit", func(try int) {
		require.NoError(t, s.Edit(scene.Rename{Entity: "e1", Name: scene.EntityName(fmt.Sprintf("Boss %d", try))}))
	})
	within(500*time.Millisecond, "deleting an entity", func(try int) {
		require.NoError(t, s.Edit(scene.RemoveEntity{Entity: api.EntityID(fmt.Sprintf("e%d", 2+try))}))
	})
}
