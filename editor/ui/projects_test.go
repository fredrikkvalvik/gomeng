package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

func TestTitle(t *testing.T) {
	assert.Equal(t, "mover – Gomeng", titleOf(session.View{Project: "mover"}))
	assert.Equal(t, "main (unsaved) – mover – Gomeng", titleOf(session.View{Project: "mover", SceneFile: "scenes/main.toml", Unsaved: true}))
}
