package scripts

import (
	"fmt"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Bag{Slots: 8} })
}

// Bag is the window with what the hero has. Its buttons are named 1, 2 and so on.
type Bag struct {
	Slots int // how many there are

	state bagState
}

type bagState struct {
	Tale Tale
	Slot string // the button that is selected
}

func (b *Bag) ScriptName() string { return "Bag" }

func (b *Bag) Update(ctx script.Context, dt float64) {}

func (b *Bag) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Open), script.On(b.Follow), script.On(b.Select), script.On(b.Press), script.On(b.Type)}
}

func (b *Bag) Open(ctx script.Context, asked BagAsked) { open(ctx) }

func (b *Bag) Follow(ctx script.Context, changed StoryChanged) {
	tale := changed.Tale
	b.state.Tale = tale
	for i := range b.Slots {
		text := ""
		if i < len(tale.Bag) {
			text = tale.Bag[i].Item
			if count := tale.Bag[i].Count; count > 1 {
				text = fmt.Sprintf("%s x%d", text, count)
			}
		}
		offer(ctx, strconv.Itoa(i+1), text)
	}
	write(ctx, "Stats", fmt.Sprintf(
		"Level %d\nHealth %d of %d\nSpirit %d of %d\nExperience %d of %d\nCoins %d\n\n%s",
		tale.Level, tale.Health, tale.MostHealth(), tale.Spirit, tale.MostSpirit(),
		tale.Experience, tale.Needed(), tale.Coins, tale.Weapon().Name))
	write(ctx, "Goal", "Goal: "+tale.Goal())
	b.describe(ctx) // there may be something else in the slot now
}

func (b *Bag) Select(ctx script.Context, selected script.Selected) {
	b.state.Slot = selected.Button
	b.describe(ctx)
}

func (b *Bag) describe(ctx script.Context) {
	about := ""
	if held, ok := b.at(b.state.Slot); ok {
		about = itemNamed(held.Item).About
	}
	write(ctx, "About", about)
}

func (b *Bag) Type(ctx script.Context, pressed script.KeyPressed) {
	if goesBack(ctx, pressed.Key) {
		shut(ctx)
	}
}

func (b *Bag) Press(ctx script.Context, pressed script.Pressed) {
	if pressed.Button == next {
		shut(ctx)
		return
	}
	held, ok := b.at(pressed.Button)
	if !ok {
		return
	}
	chosen, tale := itemNamed(held.Item), b.state.Tale
	switch {
	case chosen.Heals > 0 && tale.Health == tale.MostHealth():
		write(ctx, "About", "You are not hurt.")
	case chosen.Heals > 0:
		ctx.Play("assets/heal.wav")
		ctx.Announce(Happened{Take: []string{chosen.Name}, Health: chosen.Heals})
	case chosen.Hurts > 0:
		write(ctx, "About", "Keep that for a fight.")
	case chosen.Power > 0:
		write(ctx, "About", "You always hold your best weapon.")
	default:
		write(ctx, "About", "It will be of use in the right place.")
	}
}

// at returns what is on a button.
func (b *Bag) at(button string) (Held, bool) {
	number, err := strconv.Atoi(button)
	if err != nil || number < 1 || number > len(b.state.Tale.Bag) {
		return Held{}, false
	}
	return b.state.Tale.Bag[number-1], true
}

func (b *Bag) SaveState() ([]byte, error) { return script.Encode(b.state) }

func (b *Bag) LoadState(data []byte) error { return script.Decode(data, &b.state) }
