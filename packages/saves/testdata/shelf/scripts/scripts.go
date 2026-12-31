// Package scripts has a script that keeps things.
package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/saves"
)

// Host is how the engine gets at the scripts.
func Host() *script.Host { return script.NewHost() }

func init() {
	script.RegisterData("cards", func() Card { return Card{} })
	script.Register(func() script.Script { return &Keeper{} })
}

// Card is data of the game.
type Card struct{ Cost int }

// Unlocked is what a Keeper stores.
type Unlocked struct {
	Levels map[string]int
	Best   float64
	Copies []Card
	Card   script.Ref[Card]
	Tune   script.SoundRef
}

// Keeper does what Do says, once, and then forgets it.
type Keeper struct {
	Do   string
	Card script.Ref[Card]
	Tune script.SoundRef `optional:"true"`

	Heard string
}

func (k *Keeper) ScriptName() string { return "Keeper" }

func (k *Keeper) Update(ctx script.Context, dt float64) {
	do := k.Do
	k.Do = ""
	switch do {
	case "store":
		k.Heard = fmt.Sprint(
			saves.Store(ctx, "unlocked", Unlocked{Levels: map[string]int{"cave": 2}, Best: 1.5, Copies: []Card{{Cost: 3}}, Card: k.Card, Tune: k.Tune}),
			saves.Store(ctx.Game(), "wins", 0))
	case "recall":
		got := Unlocked{Best: 7}
		found := saves.Recall(ctx, "unlocked", &got)
		card, _ := got.Card.Get()
		k.Heard = fmt.Sprint(found, got.Levels["cave"], got.Best, got.Copies, card.Cost, got.Card == k.Card, got.Tune == k.Tune)
	case "count":
		wins := 5
		k.Heard = fmt.Sprint(saves.Recall(ctx, "wins", &wins), wins)
	case "delete":
		saves.Delete(ctx, "unlocked")
	case "store wrong":
		saves.Store(ctx, "unlocked", func() {})
	case "store under a wrong name":
		saves.Store(ctx, "my wins", 0)
	case "recall a wrong name":
		wins := 0
		saves.Recall(ctx, "my wins", &wins)
	case "delete a wrong name":
		saves.Delete(ctx, "my wins")
	case "recall into nothing":
		saves.Recall(ctx, "never stored", 5)
	}
}
