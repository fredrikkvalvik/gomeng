package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// These tests are about what is only painted: which cells are marked, and the frames of an
// animation that plays.

func TestCellsWithProblems(t *testing.T) {
	g := &entryGrid{columns: []fluidui.DataGridColumn{{ID: string(keyColumn)}, {ID: "Levels"}}, shown: session.Table{Problems: []data.Problem{
		{Table: "towers", Key: "archer", Path: api.PathTo("Levels").At(0).Into("Cost")},
		{Table: "towers", Key: "wall", Text: "there is no field Color"},
	}}}
	assert.True(t, g.hasProblem("archer", "Levels"))
	assert.False(t, g.hasProblem("archer", keyColumn))
	assert.True(t, g.hasProblem("wall", keyColumn), "no cell has it")
	assert.False(t, g.hasProblem("wall", "Levels"))
}

func TestProblemsOfAnimations(t *testing.T) {
	sheets := session.Table{
		Name: api.SheetTable, Entries: []api.DataEntry{{Key: "hero"}, {Key: "foe"}},
		Problems: []data.Problem{
			{Table: api.SheetTable, Key: "hero", Path: api.PathTo("Animations").At(1).Into("Rate")},
			{Table: api.SheetTable, Key: "foe", Path: api.PathTo("Animations").At(0).Into("First")},
		},
	}
	assert.Equal(t, []data.Problem{{Key: "2", Path: api.PathTo("Rate")}}, sheetIn(sheets, "hero").animations.Problems)
}

func TestAnAnimationPlaysInTheEditor(t *testing.T) {
	s := &sheetEditor{}
	a := api.Animation{Frames: 3, Rate: 10, Once: true}
	var frames []int
	for range 14 {
		s.play(a, 0.1)
		frames = append(frames, s.playing.Frame)
	}
	assert.Equal(t, []int{1, 2, 2}, frames[:3])
	assert.Contains(t, frames[3:], 0, "it begins again after a while")
}
