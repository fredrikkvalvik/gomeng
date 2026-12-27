package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Hint{Seconds: 2.5} })
}

// Hint is the line above the hand. It says why a card was refused, or else what
// the player looks at, or else who comes.
type Hint struct {
	Seconds float64 // how long a refusal stays

	state hintState
}

type hintState struct {
	Refusal  string
	Refusals int // how many there have been
	Looking  string
	Usual    string
}

func (h *Hint) ScriptName() string { return "DefenseHint" }

func (h *Hint) Handlers() []script.Handler {
	return []script.Handler{
		script.On(h.Refuse), script.On(h.Forgive), script.On(h.Look), script.On(h.Forecast), script.On(h.Count),
	}
}

func (h *Hint) Update(ctx script.Context, dt float64) {}

func (h *Hint) Refuse(ctx script.Context, refused Refused) {
	ctx.Play("assets/no.wav")
	h.state.Refusal = refused.Why
	h.state.Refusals++
	ctx.After(h.Seconds, HintOver{Number: h.state.Refusals})
	h.show(ctx)
}

// Forgive takes a refusal away, unless there is a newer one.
func (h *Hint) Forgive(ctx script.Context, over HintOver) {
	if over.Number == h.state.Refusals {
		h.state.Refusal = ""
		h.show(ctx)
	}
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
