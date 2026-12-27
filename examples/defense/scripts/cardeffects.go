package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterBlock("draw", func() DrawCards { return DrawCards{Count: 1} })
	script.RegisterBlock("energy", func() GetEnergy { return GetEnergy{Amount: 1} })
}

// CardEffect is something that a card does when it is played, after it has been paid
// for. The scripts that own the hand, the energy and so on do what it asks for.
type CardEffect interface{ Play(ctx script.Context) }

// DrawCards gives the player more cards.
type DrawCards struct{ Count int }

func (d DrawCards) Play(ctx script.Context) { ctx.Announce(DrawAsked{Count: d.Count}) }

// GetEnergy gives the player energy for this round.
type GetEnergy struct{ Amount int }

func (g GetEnergy) Play(ctx script.Context) { ctx.Announce(EnergyGained{Amount: g.Amount}) }
