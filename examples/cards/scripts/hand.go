package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Hand{Cards: 5, Gap: 50} })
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

// Hand deals a row of cards every turn, centred on its entity. The first is the
// one that the player has just chosen.
type Hand struct {
	Cards int
	Gap   float64 // pixels from one card to the next
	Next  int     // the place in the deck
	Card  script.TemplateRef

	state handState
}

type handState struct{ Chosen []Dealt } // cards the player has added to the deck

func (h *Hand) ScriptName() string { return "Hand" }

func (h *Hand) Handlers() []script.Handler { return []script.Handler{script.On(h.Take)} }

func (h *Hand) Start(ctx script.Context) { h.deal(ctx, h.draw(h.Cards)) }

func (h *Hand) Update(ctx script.Context, dt float64) {}

func (h *Hand) Take(ctx script.Context, chosen CardChosen) {
	cards := append([]Dealt{chosen.Card}, h.draw(h.Cards-1)...)
	h.state.Chosen = append(h.state.Chosen, chosen.Card)
	h.deal(ctx, cards)
}

// draw takes the next cards of the deck.
func (h *Hand) draw(count int) []Dealt {
	all := append(append([]Dealt{}, deck...), h.state.Chosen...)
	var cards []Dealt
	for range count {
		cards = append(cards, all[h.Next%len(all)])
		h.Next++
	}
	return cards
}

func (h *Hand) deal(ctx script.Context, cards []Dealt) {
	left := -h.Gap * float64(len(cards)-1) / 2
	for i, dealt := range cards {
		card := ctx.SpawnUnder(ctx.ID(), h.Card, script.Vec2{X: left + float64(i)*h.Gap})
		ctx.Send(card, dealt)
	}
}

func (h *Hand) SaveState() ([]byte, error) { return script.Encode(h.state) }

func (h *Hand) LoadState(data []byte) error { return script.Decode(data, &h.state) }
