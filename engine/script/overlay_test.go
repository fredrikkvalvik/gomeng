package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type radar struct{}

func (r *radar) ScriptName() string { return "Radar" }

func (r *radar) Overlay(lines Lines) {}

// Nothing would call it, and it is not a mistake for the compiler.
func TestAnOverlayThatDoesNotFit(t *testing.T) {
	assert.PanicsWithValue(t, "script: Overlay of Radar must be Overlay(ctx script.Context, lines script.Lines)", func() {
		Register(func() Script { return &radar{} })
	})
}
