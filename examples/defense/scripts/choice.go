package scripts

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Choice{} })
}

// Choice lets the player choose one of some cards after each wave.
type Choice struct {
	Title script.EntityRef
	Cards []script.EntityRef // the buttons, one for each card
	Faces []Face             // the entities that show what is on each card
	Words []script.EntityRef // the texts that say what each card does

	Pause script.ActionRef // what the player does to open the pause menu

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

func (c *Choice) Begin(ctx script.Context, started RunStarted) {
	c.state = choiceState{Dice: random.New(started.Seed, "choice")}
}

func (c *Choice) Open(ctx script.Context, offer CardOffered) {
	c.state.Offers = c.state.Dice.Shuffle(script.AllData[CardKind]())[:len(c.Cards)]
	for i, kind := range c.state.Offers {
		label(ctx, c.Faces[i], cardOf(kind))
		write(ctx, c.Words[i], cardOf(kind).Words)
	}
	write(ctx, c.Title, fmt.Sprintf("Wave %d is beaten! Choose a card", offer.Wave))
	open(ctx)
}

func (c *Choice) Press(ctx script.Context, pressed script.Pressed) {
	number := slices.Index(c.Cards, pressed.Entity)
	if number < 0 || number >= len(c.state.Offers) {
		return // it is not a card
	}
	chosen := c.state.Offers[number]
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
