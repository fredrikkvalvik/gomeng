package scripts

import (
	"fmt"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Choice{} })
}

// offered is how many cards there are to choose from.
const offered = 3

// Choice lets the player choose one of three cards after each wave. Its buttons
// are named 1, 2 and 3.
type Choice struct {
	Pause script.ActionRef

	state choiceState
}

type choiceState struct {
	Dice   random.Source
	Offers []script.Ref[CardKind]
}

func (c *Choice) ScriptName() string { return "Choice" }

func (c *Choice) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Begin), script.On(c.Open), script.On(c.Press), script.On(c.Type)}
}

func (c *Choice) Update(ctx script.Context, dt float64) {}

func (c *Choice) Begin(ctx script.Context, started RunStarted) {
	c.state = choiceState{Dice: random.New(started.Seed, "choice")}
}

func (c *Choice) Open(ctx script.Context, offer CardOffered) {
	c.state.Offers = c.state.Dice.Shuffle(script.AllData[CardKind]())[:offered]
	for i, kind := range c.state.Offers {
		number, card := strconv.Itoa(i+1), cardOf(kind)
		if button, ok := ctx.Child(number); ok {
			label(button, card)
		}
		write(ctx, "Words "+number, card.Words)
	}
	write(ctx, "Title", fmt.Sprintf("Wave %d is beaten! Choose a card", offer.Wave))
	open(ctx)
}

func (c *Choice) Press(ctx script.Context, pressed script.Pressed) {
	number, err := strconv.Atoi(pressed.Button)
	if err != nil || number > len(c.state.Offers) {
		return // it is not a card
	}
	chosen := c.state.Offers[number-1]
	c.state.Offers = nil
	ctx.SetHidden(true)
	ctx.Announce(CardChosen{Kind: chosen})
}

// Type lets the player pause here too. While the window is hidden, PauseMenu gets
// the key itself.
func (c *Choice) Type(ctx script.Context, pressed script.KeyPressed) {
	if !ctx.Hidden() && pressed.Is(c.Pause) {
		ctx.Announce(PauseAsked{})
	}
}

func (c *Choice) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Choice) LoadState(data []byte) error { return script.Decode(data, &c.state) }
