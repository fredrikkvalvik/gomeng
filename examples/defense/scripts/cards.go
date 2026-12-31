package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("cards", func() CardKind { return CardKind{Cost: 1} })
	script.RegisterPreview(func(p script.Preview, card script.Ref[CardKind]) {
		p.Show("card", cardOf(card).Template, script.Vec2{}, Dealt{Kind: card})
	})
}

// CardKind is everything there is to know about a card. They are in
// data/cards.toml: each is offered after a wave.
type CardKind struct {
	Name     string
	Words    string // what it does, for the player
	Look     script.Sprite
	Template script.TemplateRef // what it is in the hand, with the script Card
	Cost     int                // how much energy it takes to play it

	Tower   script.Ref[TowerKind] `optional:"true"` // what it becomes on the map; without one, it can be dropped anywhere
	Effects []CardEffect          // what else it does, one after the other

	Copies int // how many are in the deck at the start of a run
}

// cardOf returns the card with a key. Messages and states have only the key,
// so that a changed number counts for old ones too.
func cardOf(key script.Ref[CardKind]) CardKind {
	card, _ := key.Get()
	return card
}
