package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Score{} })
}

// Score counts the gaps in the Text of its entity.
type Score struct {
	Sound script.SoundRef // what passing a gap sounds like

	Gaps int // how many the bird has passed
}

func (s *Score) ScriptName() string { return "Score" }

func (s *Score) Handlers() []script.Handler { return []script.Handler{script.On(s.count)} }

func (s *Score) count(ctx script.Context, _ Passed) {
	s.Gaps++
	ctx.SetText(strconv.Itoa(s.Gaps))
	sound.Play(ctx, s.Sound)
}
