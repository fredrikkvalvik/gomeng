package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func (s *screen) snapTo(step, step3D float64) {
	s.m.snapping.load("/game", session.Snapping{On: true, Step: step, Step3D: step3D})
}

func TestSnapIn2D(t *testing.T) {
	at := square()
	s := newStage(t, at)
	s.snapTo(16, 1)
	start := at.Transform.Position
	to := at.Seen(api.Vec2{})
	s.mouse("down", to.X, to.Y)
	s.answer(at)
	s.mouse("move", to.X+21, to.Y)
	s.mouse("up", to.X+21, to.Y)
	require.Len(t, s.r.edits, 1)
	want := api.Vec2{X: start.X, Y: -128} // its parent is turned, and -121 is closest to that
	assert.Equal(t, moveTo(at.Entity, want), s.r.edits[0], "only what changes snaps")
}

func TestSnapIn3D(t *testing.T) {
	s := newHandles(t)
	s.snapTo(16, 2)
	s.dragTo(200, 100, 224, 100) // 2.4 metres along X, from 7
	assert.Equal(t, set3D("Position", place3D(10, 1, 0)), s.r.edits[0], "Y and Z stay off the steps")

	s.m.panel.key(fluidui.KeyRight, fluidui.Modifiers{})
	assert.Equal(t, set3D("Position", place3D(10, 1, 0)), s.r.edits[1], "9 goes to the next step")
	s.m.snapping.on.Set(false)
	s.m.panel.key(fluidui.KeyRight, fluidui.Modifiers{})
	assert.Equal(t, set3D("Position", place3D(7.1, 1, 0)), s.r.edits[2])
}

func TestTheStepGoesByTheUnit(t *testing.T) {
	s := newSnapping()
	s.load("/game", session.Snapping{On: true})
	assert.Equal(t, 16., s.in(false))
	assert.Equal(t, 0.5, s.in(true))
	s.measure(1)
	assert.Equal(t, 16., s.in(false), "the game counts in pixels")

	s.load("/other", session.Snapping{On: true})
	s.measure(24)
	assert.Equal(t, 1., s.in(false))
	assert.Equal(t, 24., s.of(&protocol.Placement{Fixed: true}), "as long on the screen")
	assert.Equal(t, 0.5, s.of(&protocol.Placement{Outline: &scene.Outline{}}))

	s.load("/last", session.Snapping{On: true, Step: 4})
	s.measure(24)
	assert.Equal(t, 4., s.in(false), "the user has chosen it")
}

func TestTypeAStep(t *testing.T) {
	s := newSnapping()
	var kept []session.Snapping
	s.keep = func(dir string, now session.Snapping) {
		assert.Equal(t, "/game", dir)
		kept = append(kept, now)
	}
	s.load("/game", session.Snapping{Step: 16, Step3D: 0.5})
	assert.Zero(t, s.in(false), "it is off")
	s.on.Set(true)
	for text, want := range map[string]float64{" 8 ": 8, "0,25": 0.25} {
		s.step.text.Set(text)
		s.step.typed()
		assert.Equal(t, want, s.in(false))
	}
	was := s.in(false)
	for _, text := range []string{"", "x", "0", "-3", "Inf", "NaN"} {
		s.step.text.Set(text)
		s.step.typed()
		assert.Equal(t, was, s.in(false), text)
		assert.Equal(t, formatFloat(was), s.step.text.Get(), "the field shows what counts")
	}
	s.save()
	assert.Equal(t, []session.Snapping{{On: true, Step: was, Step3D: 0.5}}, kept)
}
