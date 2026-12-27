package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("cards", func() CardKind { return CardKind{Cost: 1} })
}

// CardKind is everything there is to know about a card. They are in
// data/cards.toml: each is offered after a wave.
type CardKind struct {
	Name  string
	Words string // what it does, for the player
	Look  int    // the frame in assets/things.png
	Cost  int    // energy

	Tower  script.Ref[TowerKind] // what it becomes on the map; without one, it can be dropped anywhere
	Draw   int                   // cards to draw
	Energy int                   // energy to get

	Copies int // how many are in the deck at the start of a run
}

// cardOf returns the card with a key. Messages and saved games have only the key,
// so that a changed number counts for old ones too.
func cardOf(key script.Ref[CardKind]) CardKind {
	card, _ := key.Get()
	return card
}
