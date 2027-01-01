package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// What a script has made can come in any order, and has a number of them.
func TestGroupsOfRunningEntities(t *testing.T) {
	made := func(id api.EntityID, name string, parent api.EntityID) session.Entity {
		return session.Entity{ID: id, Name: name, Parent: parent, Running: true, Scene: "scenes/main.toml", Made: true}
	}
	var lines []string
	for _, n := range treeNodes([]session.Entity{
		{ID: "a", Name: "Tower"}, {ID: "b", Name: "Bank", Running: true, Scene: "scenes/global.toml"},
		made("c1", "Coin", ""), made("e1", "Enemy", ""), made("h1", "Hat", "e1"), made("c2", "Coin", ""),
	}) {
		lines = append(lines, strings.TrimSpace(n.Parent+" > "+n.Text+" "+n.Detail))
	}
	assert.Equal(t, []string{
		"> Tower", "> global", "scene/scenes/global.toml > Bank",
		"> Made by scripts", "made/ > Coin 2", "made/Coin > Coin", "made/ > Enemy 1", "made/Enemy > Enemy", "e1 > Hat", "made/Coin > Coin",
	}, lines)
}
