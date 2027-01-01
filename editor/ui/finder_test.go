package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestBestMatches(t *testing.T) {
	var all []found
	for _, name := range []string{"old boss", "boss", "boss room", "embossed", "BigBoss", "b-o-s-s", "cave"} {
		all = append(all, found{id: name, name: name, detail: "scene", at: session.Place{Scene: paths.InGame(name)}})
	}
	all = append(all, found{id: "rat", name: "rat", detail: "bosses"}, found{id: "mice", name: "mice", detail: "assets/bosses"})
	names := func(search string, past ...session.Place) (names []string) {
		for _, one := range bestMatches(all, search, past) {
			names = append(names, one.name)
		}
		return names
	}
	assert.Equal(t, []string{"boss", "boss room", "old boss", "BigBoss", "embossed", "rat", "mice"}, names("boss"))
	assert.Equal(t, []string{"boss", "boss room", "BigBoss", "old boss"}, names("BOSS", session.Place{Scene: "old boss"}, session.Place{Scene: "BigBoss", Entity: "a"})[:4], "the last one first")
	assert.Equal(t, []string{"rat"}, names("rat bosses"))
	assert.Equal(t, []string{"boss room"}, names("ROOM bo"))
	assert.Equal(t, "cave", names("", session.Place{Scene: "cave"})[0])
	assert.Empty(t, names("boss xyz"))
}
