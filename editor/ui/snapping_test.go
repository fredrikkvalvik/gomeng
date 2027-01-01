package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestTheStepGoesByTheUnit(t *testing.T) {
	s := newSnapping()
	s.load(settings.Snapping{On: true})
	assert.Equal(t, 16., s.in(false))
	assert.Equal(t, 0.5, s.in(true))
	s.measure(1)
	assert.Equal(t, 16., s.in(false), "the game counts in pixels")

	s.load(settings.Snapping{On: true})
	s.measure(24)
	assert.Equal(t, 1., s.in(false))
	assert.Equal(t, 24., s.of(&protocol.Placement{Fixed: true}), "as long on the screen")
	assert.Equal(t, 0.5, s.of(&protocol.Placement{Outline: &scene.Outline{}}))

	s.load(settings.Snapping{On: true, Step: 4})
	s.measure(24)
	assert.Equal(t, 4., s.in(false), "the user has chosen it")
}

func TestTypeAStep(t *testing.T) {
	s := newSnapping()
	var kept []settings.Snapping
	s.keep = func(now settings.Snapping) { kept = append(kept, now) }
	s.load(settings.Snapping{Step: 16, Step3D: 0.5})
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
	assert.Equal(t, []settings.Snapping{{On: true, Step: was, Step3D: 0.5}}, kept)
}
