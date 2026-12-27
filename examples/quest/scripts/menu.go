package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Menu{} })
}

// The buttons that a Menu presses by itself, whether or not they are there.
const (
	next = "Next" // if there is nothing to choose
	back = "Back" // for Escape
)

// Menu lets the player choose a button of its window with the keyboard. The
// window then gets script.Pressed, just like after a click, so it needs to know
// nothing about keys.
type Menu struct {
	Options []string // the names of the buttons, in order

	state menuState
}

type menuState struct{ Selected string } // a name

func (m *Menu) ScriptName() string { return "QuestMenu" }

func (m *Menu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Refresh), script.On(m.Type), script.On(m.Point)}
}

func (m *Menu) Update(ctx script.Context, dt float64) {}

func (m *Menu) Refresh(ctx script.Context, refreshed Refreshed) {
	free := m.free(ctx)
	for _, option := range free {
		if option.Name() == m.state.Selected {
			m.choose(ctx, free, option.Name())
			return
		}
	}
	if len(free) > 0 {
		m.choose(ctx, free, free[0].Name())
	} else {
		m.state.Selected = ""
	}
}

func (m *Menu) Type(ctx script.Context, typed Typed) {
	free := m.free(ctx)
	at := 0
	for i, option := range free {
		if option.Name() == m.state.Selected {
			at = i
		}
	}
	switch typed.Key {
	case script.KeyUp, script.KeyLeft, "W", "A":
		if len(free) > 0 {
			m.choose(ctx, free, free[(at+len(free)-1)%len(free)].Name())
		}
	case script.KeyDown, script.KeyRight, "S", "D":
		if len(free) > 0 {
			m.choose(ctx, free, free[(at+1)%len(free)].Name())
		}
	case script.KeyEnter, script.KeySpace, "E":
		if len(free) > 0 {
			m.press(ctx, free[at].Name(), free[at].ID())
		} else {
			m.press(ctx, next, ctx.ID())
		}
	case script.KeyEscape, script.KeyBackspace:
		m.press(ctx, back, ctx.ID())
	}
}

// Point selects what the mouse is on, so that there are never two of them.
func (m *Menu) Point(ctx script.Context, pointed OptionPointed) {
	free := m.free(ctx)
	for _, option := range free {
		if option.ID() == pointed.Option {
			m.choose(ctx, free, option.Name())
		}
	}
}

func (m *Menu) press(ctx script.Context, button, entity string) {
	ctx.Play("assets/click.wav")
	ctx.Send(ctx.ID(), script.Pressed{Button: button, Entity: entity})
}

// free returns the options that can be chosen now.
func (m *Menu) free(ctx script.Context) []script.Entity {
	var free []script.Entity
	for _, name := range m.Options {
		if option, ok := ctx.Child(name); ok && !option.Hidden() && !option.Disabled() {
			free = append(free, option)
		}
	}
	return free
}

// choose makes one option stand out by dimming the others.
func (m *Menu) choose(ctx script.Context, free []script.Entity, name string) {
	m.state.Selected = name
	for _, option := range free {
		if option.Name() == name {
			option.SetTint(script.White())
		} else {
			option.SetTint(script.Color{R: 0.6, G: 0.6, B: 0.7, A: 1})
		}
	}
	ctx.Announce(OptionSelected{Window: ctx.ID(), Button: name})
}

func (m *Menu) SaveState() ([]byte, error) { return script.Encode(m.state) }

func (m *Menu) LoadState(data []byte) error { return script.Decode(data, &m.state) }
