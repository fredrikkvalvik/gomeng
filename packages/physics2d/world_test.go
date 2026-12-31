package physics2d

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Box2D has room for 128 worlds, and a program that has shown many previews must not run out.
func TestWorldsOfGamesThatAreOver(t *testing.T) {
	for range 200 {
		newWorld(Settings{Gravity: 900, Meter: 32})
	}
}

func TestGravityAfterAReload(t *testing.T) {
	for name, test := range map[string]struct{ setting, set, next, want float64 }{
		"nothing changed":         {900, 900, 900, 900},
		"a script has changed it": {900, 300, 900, 300},
		"Host has changed it":     {900, 900, 0, 0},
		"both have changed it":    {900, 300, 500, 500},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(Settings{Gravity: test.setting, Meter: 32})
			w.setGravity(test.set)
			saved, err := w.SaveState()
			require.NoError(t, err)
			w = newWorld(Settings{Gravity: test.next, Meter: 32})
			require.NoError(t, w.LoadState(saved))
			assert.Equal(t, test.want, w.gravity)
			assert.InDelta(t, test.want, w.units(w.space.GetGravity()).Y, 1e-3)
		})
	}
}

func TestOutlines(t *testing.T) {
	for name, test := range map[string]struct {
		tiles string
		want  [][]script.Cell
	}{
		"row":     {"##", [][]script.Cell{{{X: 2}, {X: 2, Y: 1}, {Y: 1}, {}}}},
		"corners": {"#.\n.#", [][]script.Cell{{{X: 1}, {X: 1, Y: 1}, {Y: 1}, {}}, {{X: 2, Y: 1}, {X: 2, Y: 2}, {X: 1, Y: 2}, {X: 1, Y: 1}}}},
		"hole": {"###\n#.#\n###", [][]script.Cell{
			{{X: 3}, {X: 3, Y: 3}, {Y: 3}, {}},
			{{X: 2, Y: 2}, {X: 2, Y: 1}, {X: 1, Y: 1}, {X: 1, Y: 2}},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			rows := strings.Split(test.tiles, "\n")
			solid := func(at script.Cell) bool {
				return at.X >= 0 && at.Y >= 0 && at.Y < len(rows) && at.X < len(rows[0]) && rows[at.Y][at.X] == '#'
			}
			loops := outlines(len(rows[0]), len(rows), solid)
			if assert.Len(t, loops, len(test.want)) {
				for i := range loops {
					assert.ElementsMatch(t, test.want[i], loops[i])
				}
			}
		})
	}
}
