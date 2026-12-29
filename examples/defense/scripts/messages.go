package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// How a run goes. All of these are announced.

// RunStarted is the first message of a run. Everything random in it comes from
// the seed.
type RunStarted struct{ Seed int }

// RoundStarted means that the player gets cards and can build.
type RoundStarted struct{ Wave int } // the one that comes next, counted from 1

// WaveAsked means that the player has built enough.
type WaveAsked struct{}

// WaveStarted means that the enemies come.
type WaveStarted struct{ Wave int }

// WaveBeaten means that no enemy is left.
type WaveBeaten struct{}

// CardOffered means that the player may choose a new card.
type CardOffered struct{ Wave int } // the one that was beaten

// CardChosen means that the player has done so.
type CardChosen struct{ Kind script.Ref[CardKind] }

// RunEnded means that the player has won or lost.
type RunEnded struct {
	Won  bool
	Wave int // the last one that came
}

// StatusChanged tells how the player is doing.
type StatusChanged struct {
	Lives        int
	Energy, Most int
	Wave, Waves  int
	Building     bool // cards can be played now
}

// StatusAsked is announced by who wants to get StatusChanged.
type StatusAsked struct{ Who string } // an ID

// PauseAsked is announced when the player wants the pause menu.
type PauseAsked struct{}

// LeaveAsked is announced when the player wants to go to the main menu.
type LeaveAsked struct{}

// HelpAsked is announced when the player wants to know how to play.
type HelpAsked struct{}

// Cards.

// Dealt tells a new card what it is.
type Dealt struct{ Kind script.Ref[CardKind] }

// Placed tells a card where it belongs in the hand.
type Placed struct{ At script.Vec2 }

// PilesChanged is announced by the deck.
type PilesChanged struct{ Draw, Discard int }

// CardHeld is announced when the player takes a card, and when they let go of it.
type CardHeld struct{ Held bool }

// Aiming is announced while a card is held over the map.
type Aiming struct {
	Kind script.Ref[CardKind]
	At   script.Vec2 // on the map
}

// AimingOver is announced when it no longer is. Unmarked follows.
type AimingOver struct{}

// Marked tells the marker what to show.
type Marked struct {
	Kind script.Ref[CardKind]
	At   script.Vec2 // on the map
	Fits bool
}

// Unmarked tells it to show nothing.
type Unmarked struct{}

// PlayAsked is announced by a card that was dropped on the map.
type PlayAsked struct {
	Card string // an ID
	Kind script.Ref[CardKind]
	At   script.Vec2 // on the map
}

// PlaceAsked is announced when a card can be paid for, to ask if there is room.
type PlaceAsked struct{ Card PlayAsked }

// Played is announced when a card has done what it does.
type Played struct{ Card PlayAsked }

// DrawAsked is announced when the player gets more cards.
type DrawAsked struct{ Count int }

// EnergyGained is announced when the player gets energy.
type EnergyGained struct{ Amount int }

// Refused is announced when a card cannot be played.
type Refused struct{ Why string }

// Hinted is announced by what the player looks at. It is empty when that is over.
type Hinted struct{ Words string }

// Fighting.

// Forecast is announced when it is known who comes next.
type Forecast struct{ Words string }

// EnemiesLeft is announced during a wave.
type EnemiesLeft struct{ Count int }

// WayAsked is announced to know how enemies walk to the castle.
type WayAsked struct{}

// WayFound is the answer: the places to go to, one after the other.
type WayFound struct{ Way []script.Vec2 }

// BeEnemy tells a new enemy what it is.
type BeEnemy struct {
	Kind   script.Ref[EnemyKind]
	Number int // its place in the horde
	Way    []script.Vec2
}

// Walked is announced by an enemy on every update.
type Walked struct {
	Number int
	At     script.Vec2
	Left   float64 // units to the castle
}

// EnemyGone is announced by an enemy that is beaten or has got to the castle.
type EnemyGone struct {
	Number int
	Hurts  int // lives; 0 if it is beaten
}

// BeTower tells a new tower or trap what it is.
type BeTower struct{ Kind script.Ref[TowerKind] }

// AimAsked is announced by a tower that can shoot.
type AimAsked struct {
	Who   string // an ID
	From  script.Vec2
	Range float64
}

// Aimed is the answer, if somebody is in range.
type Aimed struct{ Enemy string } // an ID

// Fly tells a new shot where it goes.
type Fly struct {
	Kind  script.Ref[TowerKind] // of the tower that shoots
	Enemy string                // an ID
}

// Hit hurts the enemy it is sent to.
type Hit struct {
	Damage int
	Slow   float64 // seconds
}

// Blast is announced to hurt everything in an area.
type Blast struct {
	At     script.Vec2
	Radius float64
	Effect script.TemplateName // what it looks like
	Hit    Hit
}

// Grow tells a new burst how large it gets.
type Grow struct {
	Radius float64
	Cold   bool
}

// Rehearsal tells the firing range who comes.
type Rehearsal struct {
	Enemy script.Ref[EnemyKind]
	At    script.Vec2
	Walks bool // to the middle, where the trap is
}

// The rest are for a script itself, when something it waits for is due.

// EnemyDue is when the next enemy comes.
type EnemyDue struct{}

// SaveDue is when the game is to be saved.
type SaveDue struct{}

// HintOver is when a refusal has been read.
type HintOver struct{}

// BurstOver is when a burst has been seen.
type BurstOver struct{}
