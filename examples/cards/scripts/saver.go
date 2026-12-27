package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Saver{Pause: 1} })
}

// savedRun is the name of the one saved game there is.
const savedRun = "run"

// Saver saves the game at the start of every turn. It waits until the cards have
// been dealt, because saving takes what moves to its place at once.
type Saver struct {
	Pause float64 // seconds
}

func (s *Saver) ScriptName() string { return "Saver" }

func (s *Saver) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Wait), script.On(s.Save)}
}

func (s *Saver) Start(ctx script.Context) { ctx.After(s.Pause, SaveDue{}) }

func (s *Saver) Update(ctx script.Context, dt float64) {}

func (s *Saver) Wait(ctx script.Context, chosen CardChosen) { ctx.After(s.Pause, SaveDue{}) }

func (s *Saver) Save(ctx script.Context, due SaveDue) { ctx.SaveGame(savedRun) }
