package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const towers = "format = 1\n\n[[entry]]\nkey = \"archer\"\ndamage = 2\n"

// writeData writes a data file of the game, as another program would. The session
// looks at once, so that tests need not wait for it.
func (s *studio) writeData(name, text string) {
	s.t.Helper()
	path := filepath.Join(filepath.Dir(s.path), "data", name)
	require.NoError(s.t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(s.t, os.WriteFile(path, []byte(text), 0o644))
	s.followData()
}

func keysOf(tables []api.DataTable) (keys []string) {
	for _, t := range tables {
		for _, e := range t.Entries {
			keys = append(keys, e.Key)
		}
	}
	return keys
}

func TestTheGameGetsItsDataFromTheEditor(t *testing.T) {
	s, p := running(t)
	assert.Empty(t, p.begin.Data)
	s.writeData("towers.toml", towers)
	loaded, ok := (<-p.received).(protocol.LoadData)
	require.True(t, ok)
	assert.Equal(t, []string{"archer"}, keysOf(loaded.Tables))

	// The game says what the types are, and the editor what does not fit.
	require.NoError(t, p.conn.Send(protocol.Types{Types: api.Types{
		Data:    []api.DataType{{Name: "towers"}},
		Structs: []api.StructShape{{Fields: []api.FieldShape{{Name: "Damage", Shape: api.Shape{Kind: api.KindString}}}}},
	}}))
	s.waitFor(t, "a problem", func(v View) bool {
		return v.Problem == "towers archer, Damage: it must be text, not a whole number"
	})

	// While a file is broken, the last good data stays, and a new game gets that.
	s.writeData("towers.toml", towers+"range = \n")
	s.waitFor(t, "a broken file", func(v View) bool { return strings.Contains(v.Problem, "line 6") })
	s.launcher.edited <- struct{}{}
	p = s.next("", false)
	assert.Equal(t, []string{"archer"}, keysOf(p.begin.Data))
}

// A real game starts although a data file is broken, and its types come across.
func TestARealGameWithData(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Setenv(protocol.WindowlessEnv, "1")
	dir, edit := copyExample(t, "defense")
	edit("data/cards.toml", "tower = \"archer\"", "tower = ")
	v := &viewer{}
	session := Start(dir, v.output())
	defer session.Close()
	wait := func(what string, done func(View) bool) {
		t.Helper()
		v.waitAtMost(t, 30*time.Second, what, done)
	}
	wait("running", func(v View) bool { return v.Phase == Running && strings.Contains(v.Problem, "cards.toml") })
	edit("data/cards.toml", "tower = \n", "tower = \"nobody\"\n")
	wait("no such tower", func(v View) bool { return v.Problem == `cards archer, Tower: there is no "nobody" in towers` })
	edit("data/cards.toml", "tower = \"nobody\"", "tower = \"archer\"")
	wait("all fits", func(v View) bool { return v.Problem == "" })
}
