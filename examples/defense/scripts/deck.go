package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Deck{Cards: 5, Gap: 50, Width: 200} })
}

// Deck has all cards of the run: the draw pile, the hand and the discard pile.
// The cards of the hand are in a row that is centred on its entity.
type Deck struct {
	Cards int     // how many cards are dealt at the start of a round
	Gap   float64 // how far it is from one card to the next, in pixels
	Width float64 // how far it is from the first card to the last at most, in pixels; many cards overlap

	state deckState
}

type deckState struct {
	Dice    random.Source
	Draw    []script.Ref[CardKind] // the last is on top
	Hand    []held
	Discard []script.Ref[CardKind]
}

// held is a card in the hand.
type held struct {
	Card script.EntityRef
	Kind script.Ref[CardKind]
}

func (d *Deck) ScriptName() string { return "Deck" }

func (d *Deck) Handlers() []script.Handler {
	return []script.Handler{
		script.On(d.Begin), script.On(d.Deal), script.On(d.Use), script.On(d.Discard), script.On(d.Add),
		script.On(d.DrawMore),
	}
}

func (d *Deck) Begin(ctx script.Context, started RunStarted) {
	d.state = deckState{Dice: random.New(started.Seed, "deck")}
	var cards []script.Ref[CardKind]
	for _, kind := range script.AllData[CardKind]() {
		for range cardOf(kind).Copies {
			cards = append(cards, kind)
		}
	}
	d.state.Draw = d.state.Dice.Shuffle(cards)
}

func (d *Deck) Deal(ctx script.Context, started RoundStarted) { d.draw(ctx, d.Cards) }

// Use puts a card that was played on the discard pile.
func (d *Deck) Use(ctx script.Context, played Played) {
	var left []held
	for _, h := range d.state.Hand {
		if h.Card == played.Card.Card {
			d.state.Discard = append(d.state.Discard, h.Kind)
		} else {
			left = append(left, h)
		}
	}
	d.state.Hand = left
	d.tell(ctx)
}

// DrawMore is for what lets the player draw during a round.
func (d *Deck) DrawMore(ctx script.Context, asked DrawAsked) { d.draw(ctx, asked.Count) }

// Discard gets rid of the hand. The cards themselves go away on their own.
func (d *Deck) Discard(ctx script.Context, started WaveStarted) {
	for _, h := range d.state.Hand {
		d.state.Discard = append(d.state.Discard, h.Kind)
	}
	d.state.Hand = nil
	d.tell(ctx)
}

// Add puts a new card on top of the draw pile, so that the player gets to use it
// at once.
func (d *Deck) Add(ctx script.Context, chosen CardChosen) {
	d.state.Draw = append(d.state.Draw, chosen.Kind)
}

// draw takes cards from the draw pile. When that is empty, the discard pile is
// shuffled and becomes the new one.
func (d *Deck) draw(ctx script.Context, count int) {
	for range count {
		if len(d.state.Draw) == 0 {
			d.state.Draw = d.state.Dice.Shuffle(d.state.Discard)
			d.state.Discard = nil
		}
		last := len(d.state.Draw) - 1
		if last < 0 {
			break // all cards are in the hand
		}
		kind := d.state.Draw[last]
		d.state.Draw = d.state.Draw[:last]
		card := ctx.SpawnUnder(ctx.Ref(), cardOf(kind).Template, script.Vec2{X: -180})
		ctx.Send(card, Dealt{Kind: kind})
		d.state.Hand = append(d.state.Hand, held{Card: card, Kind: kind})
	}
	d.tell(ctx)
}

// tell says where every card of the hand belongs, and how large the piles are.
func (d *Deck) tell(ctx script.Context) {
	gap := d.Gap
	if between := float64(len(d.state.Hand) - 1); between*gap > d.Width {
		gap = d.Width / between
	}
	left := -gap * float64(len(d.state.Hand)-1) / 2
	for i, h := range d.state.Hand {
		ctx.Send(h.Card, Placed{At: script.Vec2{X: left + float64(i)*gap}})
	}
	ctx.Announce(PilesChanged{Draw: len(d.state.Draw), Discard: len(d.state.Discard)})
}

func (d *Deck) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Deck) LoadState(data []byte) error { return script.Decode(data, &d.state) }
