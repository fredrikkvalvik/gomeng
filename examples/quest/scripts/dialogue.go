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

func (d *Dialogue) ScriptName() string { return "Dialogue" }

func (d *Dialogue) Update(ctx script.Context, dt float64) {}

func (d *Dialogue) Handlers() []script.Handler {
	return []script.Handler{script.On(d.Follow), script.On(d.Begin), script.On(d.Say), script.On(d.Press), script.On(d.Type)}
}

func (d *Dialogue) Follow(ctx script.Context, changed StoryChanged) { d.state.Tale = changed.Tale }

// Begin does nothing if there is nothing to say, as at most entrances.
func (d *Dialogue) Begin(ctx script.Context, asked TalkAsked) {
	if found, ok := talkOf(asked.Who, d.state.Tale); ok {
		d.appear(ctx)
		d.show(ctx, found)
	}
}

func (d *Dialogue) Say(ctx script.Context, asked SayAsked) {
	d.appear(ctx)
	d.show(ctx, talk{Told: true, Lines: asked.Lines})
}

// Type also goes on with the key that starts a talk. A question needs an answer,
// so nothing closes the window.
func (d *Dialogue) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key == "E" && !ctx.Hidden() && !d.asks() {
		d.goOn(ctx)
	}
}

func (d *Dialogue) Press(ctx script.Context, pressed script.Pressed) {
	if number, err := strconv.Atoi(pressed.Button); err != nil {
		d.goOn(ctx)
	} else if d.asks() && number <= len(d.state.Talk.Choices) {
		d.answer(ctx, d.state.Talk.Choices[number-1])
	}
}

func (d *Dialogue) isLast() bool { return d.state.Line == len(d.state.Talk.Lines)-1 }

// asks says if the player has to choose something now.
func (d *Dialogue) asks() bool { return d.isLast() && len(d.state.Talk.Choices) > 0 }

func (d *Dialogue) goOn(ctx script.Context) {
	if d.isLast() {
		d.end(ctx)
		return
	}
	d.state.Line++
	d.refresh(ctx)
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

// appear opens the window, and makes the music quieter so that the talk stands out.
func (d *Dialogue) appear(ctx script.Context) {
	open(ctx)
	ctx.SetGroupVolume("music", 0.4, 0.3)
}

func (d *Dialogue) end(ctx script.Context) {
	ended := d.state.Talk
	shut(ctx)
	ctx.SetGroupVolume("music", 1, 0.6)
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
	for i := range answers {
		text := ""
		if d.asks() && i < len(t.Choices) {
			text = t.Choices[i].Text
		}
		offer(ctx, strconv.Itoa(i+1), text)
	}
	if choices, ok := ctx.Child("Choices"); ok {
		choices.SetHidden(!d.asks())
	}
	if more, ok := ctx.Child("More"); ok {
		more.SetHidden(d.asks())
	}
	if button, ok := ctx.Child(next); ok {
		button.SetDisabled(d.asks())
	}
}

func (d *Dialogue) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Dialogue) LoadState(data []byte) error { return script.Decode(data, &d.state) }
