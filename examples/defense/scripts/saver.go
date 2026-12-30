package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Saver{Pause: 0.5} })
}

// savedRun is the name of the one saved game there is.
const savedRun = "run"

// Saver saves the run between the waves. It waits until the cards have been
// dealt, because saving takes what moves to its place at once.
type Saver struct {
	Pause float64 // seconds
	Menu  script.SceneRef

	state saverState
}

type saverState struct {
	Fighting bool // a run is not saved during a wave
	Holding  bool // a card is in the air, and would be saved like that
}

func (s *Saver) ScriptName() string { return "Saver" }

func (s *Saver) Handlers() []script.Handler {
	return []script.Handler{
		script.On(s.Begin), script.On(s.Choose), script.On(s.Fight), script.On(s.End),
		script.On(s.Hold), script.On(s.Save), script.On(s.Leave),
	}
}

func (s *Saver) Update(ctx script.Context, dt float64) {}

func (s *Saver) Begin(ctx script.Context, started RoundStarted) { s.wait(ctx) }

func (s *Saver) Choose(ctx script.Context, offered CardOffered) { s.wait(ctx) }

func (s *Saver) wait(ctx script.Context) {
	s.state.Fighting = false
	ctx.After(s.Pause, SaveDue{})
}

func (s *Saver) Fight(ctx script.Context, started WaveStarted) {
	s.state = saverState{Fighting: true}
}

func (s *Saver) End(ctx script.Context, ended RunEnded) { ctx.DeleteGame(savedRun) }

func (s *Saver) Hold(ctx script.Context, card CardHeld) { s.state.Holding = card.Held }

func (s *Saver) Save(ctx script.Context, due SaveDue) {
	if s.state.Holding {
		ctx.After(s.Pause, SaveDue{})
	} else if !s.state.Fighting {
		ctx.SaveGame(savedRun)
	}
}

// Leave goes to the main menu. After a wave has begun, the last save is from
// before it.
func (s *Saver) Leave(ctx script.Context, asked LeaveAsked) {
	if !s.state.Fighting {
		ctx.SaveGame(savedRun)
	}
	ctx.SwitchScene(s.Menu)
}

func (s *Saver) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Saver) LoadState(data []byte) error { return script.Decode(data, &s.state) }
