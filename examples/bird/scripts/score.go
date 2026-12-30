package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Score{} })
}

// Score counts the gaps in the Text of its entity.
type Score struct {
	Sound script.SoundFile

	Gaps int
}

func (s *Score) ScriptName() string { return "Score" }

func (s *Score) Handlers() []script.Handler { return []script.Handler{script.On(s.count)} }

func (s *Score) Update(ctx script.Context, dt float64) {}

func (s *Score) count(ctx script.Context, _ Passed) {
	s.Gaps++
	ctx.SetText(strconv.Itoa(s.Gaps))
	ctx.Play(s.Sound)
}
