package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Hint{Seconds: 2.5} })
}

// Hint is the line above the hand. It says why a card was refused, or else what
// the player looks at, or else who comes.
type Hint struct {
	Seconds float64         // how long the text stays that says why a card cannot be played
	No      script.SoundRef // the sound for that

	state hintState
}

type hintState struct{ Refusal, Looking, Usual string }

func (h *Hint) ScriptName() string { return "Hint" }

func (h *Hint) Handlers() []script.Handler {
	return []script.Handler{
		script.On(h.Refuse), script.On(h.Forgive), script.On(h.Look), script.On(h.Forecast), script.On(h.Count),
	}
}

func (h *Hint) Refuse(ctx script.Context, refused Refused) {
	sound.Play(ctx, h.No)
	h.state.Refusal = refused.Why
	ctx.Cancel(HintOver{})
	ctx.After(h.Seconds, HintOver{})
	h.show(ctx)
}

func (h *Hint) Forgive(ctx script.Context, over HintOver) {
	h.state.Refusal = ""
	h.show(ctx)
}

func (h *Hint) Look(ctx script.Context, hinted Hinted) {
	h.state.Looking = hinted.Words
	h.show(ctx)
}

func (h *Hint) Forecast(ctx script.Context, forecast Forecast) {
	h.state.Usual = forecast.Words
	h.show(ctx)
}

func (h *Hint) Count(ctx script.Context, left EnemiesLeft) {
	h.state.Usual, h.state.Looking = leftWords(left.Count), ""
	h.show(ctx)
}

func (h *Hint) show(ctx script.Context) {
	words, tint := h.state.Usual, script.White()
	if h.state.Refusal != "" {
		words, tint = h.state.Refusal, red
	} else if h.state.Looking != "" {
		words = h.state.Looking
	}
	ctx.SetText(words)
	ctx.SetTint(tint)
}

func (h *Hint) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Hint) LoadState(data []byte) error { return script.Decode(data, &h.state) }
