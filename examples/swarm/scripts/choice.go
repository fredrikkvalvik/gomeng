package scripts

import (
	"fmt"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Choice{} })
}

// Choice stops the time at every new level, until the player has chosen one of
// three upgrades. Its buttons are named 1, 2 and 3, like the keys.
type Choice struct {
	Sound script.SoundRef // of a new level

	state choiceState
}

type choiceState struct{ Offers []Offer }

func (c *Choice) ScriptName() string { return "Choice" }

func (c *Choice) Update(ctx script.Context, dt float64) {}

func (c *Choice) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Open), script.On(c.Press), script.On(c.Type)}
}

func (c *Choice) Open(ctx script.Context, gained LevelGained) {
	c.state.Offers = gained.Offers
	write(ctx, "Title", fmt.Sprintf("Level %d! Choose one", gained.Level))
	for i, offer := range gained.Offers {
		if button, ok := ctx.Child(strconv.Itoa(i + 1)); ok {
			label(button, offer)
		}
	}
	ctx.SetSpeed(0)
	ctx.Play(c.Sound)
	open(ctx)
}

// label writes on a button what it offers.
func label(button script.Entity, offer Offer) {
	if icon, ok := button.Child("Icon"); ok {
		sprite, _ := script.Get[script.Sprite](icon)
		sprite.Frame = offer.Icon
		script.Set(icon, sprite)
	}
	write(button, "Name", offer.Name)
	write(button, "Words", offer.Words)
	level := ""
	switch {
	case offer.Level == 1:
		level = "New"
	case offer.Level > 1:
		level = fmt.Sprintf("Level %d", offer.Level)
	}
	write(button, "Level", level)
}

func (c *Choice) Press(ctx script.Context, pressed script.Pressed) { c.choose(ctx, pressed.Button) }

func (c *Choice) Type(ctx script.Context, pressed script.KeyPressed) {
	switch pressed.Key {
	case "Digit1":
		c.choose(ctx, "1")
	case "Digit2":
		c.choose(ctx, "2")
	case "Digit3":
		c.choose(ctx, "3")
	}
}

func (c *Choice) choose(ctx script.Context, button string) {
	number, err := strconv.Atoi(button)
	if err != nil || number < 1 || number > len(c.state.Offers) || ctx.Hidden() {
		return
	}
	ctx.SetHidden(true)
	ctx.SetSpeed(1)
	ctx.Announce(Chosen{Offer: c.state.Offers[number-1]})
}

func (c *Choice) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Choice) LoadState(data []byte) error { return script.Decode(data, &c.state) }
