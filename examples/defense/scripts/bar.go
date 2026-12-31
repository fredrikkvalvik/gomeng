package scripts

import (
	"fmt"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Bar{Fast: 2} })
}

// Bar is at the top of the screen. It shows how the player is doing, and handles
// the buttons there. Actions do the same as two of them.
type Bar struct {
	Fast        float64          // how many times as fast the game goes after a click on SpeedButton
	Wave, Speed script.ActionRef // what the player does instead of clicking the button for it

	Lives, Energy, Waves          script.EntityRef // a text that shows how many there are
	WaveButton, SpeedButton, Menu script.EntityRef // a button
}

func (b *Bar) ScriptName() string { return "Bar" }

func (b *Bar) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Show), script.On(b.Press), script.On(b.Type)}
}

func (b *Bar) Show(ctx script.Context, changed StatusChanged) {
	write(ctx, b.Lives, strconv.Itoa(changed.Lives))
	write(ctx, b.Energy, fmt.Sprintf("%d of %d", changed.Energy, changed.Most))
	write(ctx, b.Waves, fmt.Sprintf("Wave %d of %d", changed.Wave, changed.Waves))
	if button, ok := ctx.Entity(b.WaveButton); ok {
		button.SetDisabled(!changed.Building)
	}
}

func (b *Bar) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case b.WaveButton:
		ctx.Announce(WaveAsked{})
	case b.SpeedButton:
		b.changeSpeed(ctx)
	case b.Menu:
		ctx.Announce(PauseAsked{})
	}
}

func (b *Bar) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case pressed.Is(b.Wave):
		ctx.Announce(WaveAsked{})
	case pressed.Is(b.Speed):
		b.changeSpeed(ctx)
	}
}

func (b *Bar) changeSpeed(ctx script.Context) {
	switch ctx.Speed() {
	case 1:
		ctx.SetSpeed(b.Fast)
	default:
		ctx.SetSpeed(1)
	}
	write(ctx, b.SpeedButton, fmt.Sprintf("%vx", ctx.Speed()))
}
