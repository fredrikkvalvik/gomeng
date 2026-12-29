package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestAGroupWithoutFramesGoes(t *testing.T) {
	assert.Empty(t, regroup(&api.Sheet{Groups: []api.FrameGroup{{Name: "wall", Frames: []int{4}}}}, 4, " , "))
}
