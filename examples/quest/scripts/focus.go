package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Focus{} })
}

// Focus stops the time of the game while any window is open. While none is, it
// turns keys into what the hero can do.
type Focus struct{ state focusState }

type focusState struct{ Windows []string } // IDs of the open ones

func (f *Focus) ScriptName() string { return "Focus" }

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
