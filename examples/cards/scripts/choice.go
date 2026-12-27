package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Choice{} })
}

// offered is how many cards there are to choose from.
const offered = 3

// rewards are the cards that the player can add to the deck, over and over.
var rewards = []Dealt{
	{Name: "Catapult", Cost: 3},
	{Name: "Moat", Cost: 1},
	{Name: "Spikes", Cost: 0},
	{Name: "Dragon", Cost: 3},
	{Name: "Oil", Cost: 1},
}

// Choice lets the player choose one of three cards after each turn. Its
// buttons are named 1, 2 and 3.
type Choice struct{ Next int } // the place in rewards

func (c *Choice) ScriptName() string { return "Choice" }

func (c *Choice) Update(ctx script.Context, dt float64) {}

func (c *Choice) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Open), script.On(c.Press)}
}

func (c *Choice) Open(ctx script.Context, ended TurnEnded) {
	for i := range offered {
		if button, ok := ctx.Child(strconv.Itoa(i + 1)); ok {
			label(button, c.offer(i))
		}
	}
	ctx.SetHidden(false)
}

func (c *Choice) Press(ctx script.Context, pressed script.Pressed) {
	number, err := strconv.Atoi(pressed.Button)
	if err != nil {
		return // it is not a card
	}
	chosen := c.offer(number - 1)
	c.Next += offered
	ctx.SetHidden(true)
	ctx.Announce(CardChosen{Card: chosen})
}

// offer returns what is on a button, counted from 0.
func (c *Choice) offer(i int) Dealt { return rewards[(c.Next+i)%len(rewards)] }
