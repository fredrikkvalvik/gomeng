package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Dialogue{} })
}

// answers is how many choices the window has buttons for, named 1, 2 and 3.
const answers = 3

// Dialogue is the window that shows talks, one line at a time.
type Dialogue struct{ state dialogueState }

type dialogueState struct {
	Tale Tale
	Talk talk
	Line int // the one that shows
}

func (d *Dialogue) ScriptName() string { return "QuestDialogue" }

func (d *Dialogue) Update(ctx script.Context, dt float64) {}

func (d *Dialogue) Handlers() []script.Handler {
	return []script.Handler{script.On(d.Follow), script.On(d.Begin), script.On(d.Say), script.On(d.Press)}
}

func (d *Dialogue) Follow(ctx script.Context, changed StoryChanged) { d.state.Tale = changed.Tale }

// Begin does nothing if there is nothing to say, as at most entrances.
func (d *Dialogue) Begin(ctx script.Context, asked TalkAsked) {
	if found, ok := talkOf(asked.Who, d.state.Tale); ok {
		open(ctx)
		d.show(ctx, found)
	}
}

func (d *Dialogue) Say(ctx script.Context, asked SayAsked) {
	open(ctx)
	d.show(ctx, talk{Told: true, Lines: asked.Lines})
}

func (d *Dialogue) Press(ctx script.Context, pressed script.Pressed) {
	last := d.state.Line == len(d.state.Talk.Lines)-1
	switch pressed.Button {
	case next:
		if !last {
			d.state.Line++
			d.refresh(ctx)
		} else if len(d.state.Talk.Choices) == 0 {
			d.end(ctx)
		}
	case back: // a question needs an answer
	default:
		if number, err := strconv.Atoi(pressed.Button); err == nil && last && number <= len(d.state.Talk.Choices) {
			d.answer(ctx, d.state.Talk.Choices[number-1])
		}
	}
}

func (d *Dialogue) answer(ctx script.Context, chosen choice) {
	id := chosen.Next
	if chosen.Price > d.state.Tale.Coins {
		id = chosen.Poor
	} else if chosen.Price > 0 {
		ctx.Announce(Happened{Coins: -chosen.Price})
	}
	if following, ok := talkWith(id); ok {
		d.show(ctx, following)
	} else {
		shut(ctx)
	}
}

func (d *Dialogue) end(ctx script.Context) {
	ended := d.state.Talk
	shut(ctx)
	if ended.Do.changes() {
		ctx.Announce(ended.Do)
		if ended.Do.Rest {
			ctx.Play("assets/heal.wav")
		} else if len(ended.Do.Give) > 0 {
			ctx.Play("assets/found.wav")
		}
	}
	if ended.Scene != "" {
		ctx.Announce(TravelAsked{Scene: ended.Scene})
	}
}

func (d *Dialogue) show(ctx script.Context, t talk) {
	d.state.Talk, d.state.Line = t, 0
	d.refresh(ctx)
}

func (d *Dialogue) refresh(ctx script.Context) {
	t := d.state.Talk
	who := t.Who
	if t.Told {
		who = ""
	}
	write(ctx, "Who", who)
	write(ctx, "Words", t.Lines[d.state.Line])
	last := d.state.Line == len(t.Lines)-1
	for i := range answers {
		text := ""
		if last && i < len(t.Choices) {
			text = t.Choices[i].Text
		}
		offer(ctx, strconv.Itoa(i+1), text)
	}
	if choices, ok := ctx.Child("Choices"); ok {
		choices.SetHidden(!last || len(t.Choices) == 0)
	}
	if more, ok := ctx.Child("More"); ok {
		more.SetHidden(last && len(t.Choices) > 0)
	}
	ctx.Send(ctx.ID(), Refreshed{})
}

func (d *Dialogue) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Dialogue) LoadState(data []byte) error { return script.Decode(data, &d.state) }
