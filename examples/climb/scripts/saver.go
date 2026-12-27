package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Saver{Pause: 0.6} })
}

// savedRun is the name of the one saved game there is.
const savedRun = "run"

// Saver saves the game at the start of a level, at a checkpoint, and when the
// hero comes back, or one could get lives back by going to the menu. It waits a
// little, because saving takes what moves to its place at once, also the curtain.
type Saver struct {
	Pause float64 // seconds
}

func (s *Saver) ScriptName() string { return "ClimbSaver" }

func (s *Saver) Handlers() []script.Handler {
	return []script.Handler{script.On(s.SaveStart), script.On(s.SaveCheckpoint), script.On(s.SaveReturn), script.On(s.Save)}
}

func (s *Saver) Update(ctx script.Context, dt float64) {}

func (s *Saver) SaveStart(ctx script.Context, begun LevelBegun) { ctx.After(s.Pause, SaveDue{}) }

func (s *Saver) SaveCheckpoint(ctx script.Context, reached CheckpointReached) {
	ctx.After(s.Pause, SaveDue{})
}

func (s *Saver) SaveReturn(ctx script.Context, returned HeroReturned) {
	ctx.After(s.Pause, SaveDue{})
}

func (s *Saver) Save(ctx script.Context, due SaveDue) { ctx.SaveGame(savedRun) }
