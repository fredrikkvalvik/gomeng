package scripts

import (
	"fmt"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Choice{} })
}

// offered is how many cards there are to choose from.
const offered = 3

// Choice lets the player choose one of three cards after each wave. Its buttons
// are named 1, 2 and 3.
type Choice struct{ state choiceState }

type choiceState struct {
	Dice   dice
	Offers []string // names of cards
}

func (c *Choice) ScriptName() string { return "Choice" }

func (c *Choice) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Begin), script.On(c.Open), script.On(c.Press), script.On(c.Type)}
}

func (c *Choice) Update(ctx script.Context, dt float64) {}

func (c *Choice) Begin(ctx script.Context, started RunStarted) {
	c.state = choiceState{Dice: newDice(started.Seed, "choice")}
}

func (c *Choice) Open(ctx script.Context, offer CardOffered) {
	var names []string
	for _, card := range cardKinds {
		names = append(names, card.Name)
	}
	c.state.Offers = c.state.Dice.shuffle(names)[:offered]
	for i, name := range c.state.Offers {
		number, card := strconv.Itoa(i+1), cardNamed(name)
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
	ctx.Announce(CardChosen{Name: chosen})
}

// Type lets the player pause here too. While the window is hidden, PauseMenu gets
// the key itself.
func (c *Choice) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key == script.KeyEscape && !ctx.Hidden() {
		ctx.Announce(PauseAsked{})
	}
}

func (c *Choice) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Choice) LoadState(data []byte) error { return script.Decode(data, &c.state) }
