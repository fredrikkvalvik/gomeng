package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// About the story

// Happened is announced when something changes the story. Only Story carries it
// out, and StoryChanged follows.
type Happened struct {
	Learn []string // facts
	Give  []string // names of items
	Take  []string // names of items

	Coins, Health, Spirit, Experience int // how much more, or less

	Rest bool // the hero gets all health and spirit back

	Quietly bool // without a sound, because a fight ends with its own
}

// changes says if anything has happened at all.
func (h Happened) changes() bool {
	return len(h.Learn)+len(h.Give)+len(h.Take) > 0 || h.Coins != 0 || h.Health != 0 || h.Spirit != 0 || h.Experience != 0 || h.Rest
}

// StoryAsked is announced by who needs to know the story when it starts.
type StoryAsked struct{ From string } // an ID

// StoryChanged has the story as it is now: announced after every change, and
// sent to who asked.
type StoryChanged struct{ Tale Tale }

// StoryBegan is announced for a new game.
type StoryBegan struct{}

// About windows

// Opened is announced by a window that stops the time.
type Opened struct{ Window string } // an ID

// Closed is announced by a window that has gone away.
type Closed struct{ Window string } // an ID

// PauseAsked is announced when the player wants the pause menu.
type PauseAsked struct{}

// BagAsked is announced when the player wants to see what the hero has.
type BagAsked struct{}

// HelpAsked is announced when the player wants to know how to play.
type HelpAsked struct{}

// Notice is a line to show at the bottom of the screen for a while.
type Notice struct{ Text string }

// About places

// TravelAsked is announced when the hero is to go to another scene.
type TravelAsked struct {
	Scene    script.SceneRef
	Entrance string // the name of an entity there; empty if the scene has no hero
}

// PlaceStarted is announced by a place that needs to know where the hero comes in.
type PlaceStarted struct{}

// CameIn is the answer.
type CameIn struct{ Entrance string }

// Arrived is announced when the hero is there.
type Arrived struct{}

// ActAsked is announced when the hero is to use what is in front.
type ActAsked struct{}

// Used is sent to what the hero uses.
type Used struct{}

// About talking

// TalkAsked is announced to begin one of the talks in talks.go.
type TalkAsked struct{ Who string }

// SayAsked is announced to show some lines that nobody says.
type SayAsked struct{ Lines []string }

// About fights

// FightAsked is announced by a foe that has caught the hero.
type FightAsked struct {
	Foe  string // an ID
	Kind string // in foes.go
}

// Escaped is sent to a foe when the hero has fled from it.
type Escaped struct{}

// FightEnded is announced when the hero can walk again.
type FightEnded struct{}

// About sound and saving

// TuneAsked is announced to play other music. Without a tune, that of the place
// comes back.
type TuneAsked struct {
	Tune    script.Ref[Tune]
	Briefly bool // it does not become the tune of the place
}

// SaveAsked is announced when the player wants to save.
type SaveAsked struct{}

// The rest are for a script itself, when something it waits for is due.

// SaveDue is when the game is to be saved.
type SaveDue struct{}

// SavedDue is when the player is told that the game is saved.
type SavedDue struct{}

// NoticeOver is when a notice has been shown for long enough.
type NoticeOver struct{}

// FoeDue is when the foe has its turn.
type FoeDue struct{}

// TurnDue is when the hero has a turn again.
type TurnDue struct{}

// Awake is when a foe gets over that the hero has fled.
type Awake struct{}
