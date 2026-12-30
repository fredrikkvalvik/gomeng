package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestWhatASceneLacksIsLoggedOnce(t *testing.T) {
	g := newSmall(t, "")
	setFirst(t, g, "Whom", entityValue("gone11"))
	add(t, g, part(t, "bare", "", &scene.Tilemap{CellSize: api.Vec2{X: 16, Y: 16}}))
	state, err := g.Save()
	require.NoError(t, err)

	logs := logged(t)
	for range 2 {
		require.NoError(t, g.Load(state))
	}
	said := func() (lines []string) {
		for line := range strings.Lines(logs.String()) {
			if _, detail, ok := strings.Cut(line, `msg="something in a scene is missing" detail=`); ok {
				lines = append(lines, strings.Trim(detail, "\"\n"))
			}
		}
		return lines
	}
	assert.Equal(t, []string{
		"scenes/main.toml: First, Doer, Whom: the entity is not there",
		"scenes/main.toml: bare, Tilemap, Sheet: it is empty",
	}, said())

	logs.Reset()
	setFirst(t, g, "Do", textValue("spawn"))
	setFirst(t, g, "Made", textValue("bare"))
	g.step(2)
	require.NotNil(t, named(g, "Bare"))
	assert.Equal(t, []string{"templates/bare.toml: Bare, Tilemap, Sheet: it is empty"}, said())
}
