package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Hand{Cards: 5, Gap: 96} })
}

// deck is what the hand is dealt from, over and over.
var deck = []Dealt{
	{Name: "Archer", Cost: 1},
	{Name: "Wall", Cost: 1},
	{Name: "Cannon", Cost: 2},
	{Name: "Archer", Cost: 1},
	{Name: "Wizard", Cost: 3},
	{Name: "Trap", Cost: 0},
	{Name: "Cannon", Cost: 2},
}

// Hand deals a row of new cards every turn, centred on its entity.
type Hand struct {
	Cards int
	Gap   float64 // pixels from one card to the next
	Next  int     // the place in the deck
}

func (h *Hand) ScriptName() string { return "Hand" }

func (h *Hand) Handlers() []script.Handler { return []script.Handler{script.On(h.NextTurn)} }

func (h *Hand) Start(ctx script.Context) { h.deal(ctx) }

func (h *Hand) Update(ctx script.Context, dt float64) {}

func (h *Hand) NextTurn(ctx script.Context, ended TurnEnded) { h.deal(ctx) }

func (h *Hand) deal(ctx script.Context) {
	left := -h.Gap * float64(h.Cards-1) / 2
	for i := range h.Cards {
		card := ctx.SpawnUnder(ctx.ID(), "card", script.Vec2{X: left + float64(i)*h.Gap})
		ctx.Send(card, deck[h.Next%len(deck)])
		h.Next++
	}
}
