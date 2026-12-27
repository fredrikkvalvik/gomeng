package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Focus{} })
}

// Focus decides who gets the keys: the window that was opened last, or the hero
// if there is none. It is the only script that hears KeyPressed. If all did, the
// key that closes a window would also start something behind it. The time of the
// game stands still while a window is open.
type Focus struct{ state focusState }

type focusState struct{ Windows []string } // IDs, the one on top last

func (f *Focus) ScriptName() string { return "QuestFocus" }

func (f *Focus) Handlers() []script.Handler {
	return []script.Handler{script.On(f.Open), script.On(f.Close), script.On(f.Press)}
}

func (f *Focus) Update(ctx script.Context, dt float64) {}

func (f *Focus) Open(ctx script.Context, opened Opened) {
	f.without(ctx, opened.Window)
	f.state.Windows = append(f.state.Windows, opened.Window)
	ctx.SetSpeed(0)
}

func (f *Focus) Close(ctx script.Context, closed Closed) {
	f.without(ctx, closed.Window)
	if len(f.state.Windows) == 0 {
		ctx.SetSpeed(1)
	}
}

// without forgets a window, and those that went away with their scene.
func (f *Focus) without(ctx script.Context, window string) {
	var left []string
	for _, id := range f.state.Windows {
		if _, there := ctx.Entity(id); there && id != window {
			left = append(left, id)
		}
	}
	f.state.Windows = left
}

func (f *Focus) Press(ctx script.Context, pressed script.KeyPressed) {
	f.without(ctx, "")
	if open := len(f.state.Windows); open > 0 {
		ctx.Send(f.state.Windows[open-1], Typed{Key: pressed.Key})
		return
	}
	if _, there := ctx.Find(heroName); !there {
		return
	}
	switch pressed.Key {
	case script.KeyEscape, "P":
		ctx.Announce(PauseAsked{})
	case script.KeyTab, "I", "B":
		ctx.Announce(BagAsked{})
	case script.KeySpace, script.KeyEnter, "E":
		ctx.Announce(ActAsked{})
	}
}

func (f *Focus) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Focus) LoadState(data []byte) error { return script.Decode(data, &f.state) }
