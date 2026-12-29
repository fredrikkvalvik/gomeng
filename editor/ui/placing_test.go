package ui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestDropCloseToTheHorizon(t *testing.T) {
	// 10 pixels are a metre, seen from straight above.
	fromAbove := scene.Matrix3D{{10, 0, 0, 200}, {0, 0, 10, 100}, {0, 0, 0, 0}, {0, 0, 0, 1}}
	s := newStage(t, nil)
	s.m.panel.take(protocol.Picture{Size: image.Pt(200, 100), Screen: image.Pt(400, 200), Scale: 0.5, Eye: true, World: &fromAbove})
	s.frame()
	s.m.panel.drop(fileCard{file: someFiles[0]}, api.Vec2{X: 1e6, Y: 80})
	require.Len(t, s.r.added, 1)
	assert.Equal(t, session.InWorld{}, s.r.added[0].Place, "not out of sight")
}

func TestAddWithoutAPicture(t *testing.T) {
	s := newStage(t, nil)
	s.m.panel.clear()
	s.m.addEntity()
	assert.Equal(t, session.New{}, s.r.added[0], "there is no middle")
}
