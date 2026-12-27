package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Saver{Pause: 1} })
}

// savedGame is the name of the one saved game there is.
const savedGame = "game"

// saving is the name of a stored value: if the player waits to hear that the game
// is saved.
const saving = "saving"

// Saver saves the game when the player asks for it, and by itself when the hero
// has come to a place or out of a fight.
type Saver struct {
	Pause float64 // seconds to wait before it saves by itself
}

func (s *Saver) ScriptName() string { return "QuestSaver" }

func (s *Saver) Handlers() []script.Handler {
	return []script.Handler{
		script.On(s.Arrive), script.On(s.Recover), script.On(s.SaveNow),
		script.On(s.Save), script.On(s.Confirm),
	}
}

func (s *Saver) Update(ctx script.Context, dt float64) {}

func (s *Saver) Arrive(ctx script.Context, arrived Arrived) { ctx.After(s.Pause, SaveDue{}) }

func (s *Saver) Recover(ctx script.Context, ended FightEnded) { ctx.After(s.Pause, SaveDue{}) }

// Save leaves out scenes without a hero: the game may have ended meanwhile.
func (s *Saver) Save(ctx script.Context, due SaveDue) {
	if _, there := ctx.Find(heroName); there {
		ctx.SaveGame(savedGame)
	}
}

func (s *Saver) SaveNow(ctx script.Context, asked SaveAsked) {
	ctx.SaveGame(savedGame)
	ctx.Store(saving, true)
	ctx.After(0.1, SavedDue{})
}

// Confirm tells the player. This timer is in the saved game too, and is due again
// when that is loaded. The stored value is not, so it tells the two apart.
func (s *Saver) Confirm(ctx script.Context, due SavedDue) {
	waits := false
	if ctx.Recall(saving, &waits); waits {
		ctx.Store(saving, false)
		ctx.Announce(Notice{Text: "The game is saved"})
	}
}
