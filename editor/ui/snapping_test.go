package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// chosen returns the settings of a new game in which the user has chosen something.
func chosen(t *testing.T, what ...settings.Choice) settings.Settings {
	t.Helper()
	s := settings.Of(paths.Nowhere, paths.OnDisk(t.TempDir()))
	s.Keep(what...)
	return s
}

func TestTheStepGoesByTheUnit(t *testing.T) {
	s := newSnapping()
	s.load(chosen(t, snapOn.To(true)))
	assert.Equal(t, 16., s.in(false))
	assert.Equal(t, 0.5, s.in(true))
	s.measure(1)
	assert.Equal(t, 16., s.in(false), "the game counts in pixels")

	s.load(chosen(t, snapOn.To(true)))
	s.measure(24)
	assert.Equal(t, 1., s.in(false))
	assert.Equal(t, 24., s.of(&protocol.Placement{Fixed: true}), "as long on the screen")
	assert.Equal(t, 0.5, s.of(&protocol.Placement{Outline: &scene.Outline{}}))

	for _, step := range []float64{4, 16} {
		s.load(chosen(t, snapOn.To(true), chosenStep.To(step)))
		s.measure(24)
		assert.Equal(t, step, s.in(false), "the user has chosen it, even if it is the start value")
	}
}

func TestTypeAStep(t *testing.T) {
	s := newSnapping()
	kept := chosen(t, chosenStep.To(16))
	s.load(kept)
	assert.Zero(t, s.in(false), "it is off")
	s.on.Set(true)
	for text, want := range map[string]float64{" 8 ": 8, "0,25": 0.25} {
		s.step.text.Set(text)
		s.step.typed()
		assert.Equal(t, want, s.in(false))
	}
	was := s.in(false)
	for _, text := range []string{"", "x", "0", "-3", "Inf", "NaN", "0.001", "5000"} {
		s.step.text.Set(text)
		s.step.typed()
		assert.Equal(t, was, s.in(false), text)
		assert.Equal(t, formatFloat(was), s.step.text.Get(), "the field shows what counts")
	}
	s.save()
	assert.True(t, snapOn.Get(kept))
	assert.Equal(t, was, chosenStep.Get(kept))
}
