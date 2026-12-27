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
// the buttons there. Space starts the wave too, and F changes the speed.
type Bar struct{ Fast float64 }

func (b *Bar) ScriptName() string { return "DefenseBar" }

func (b *Bar) Handlers() []script.Handler {
	return []script.Handler{script.On(b.Show), script.On(b.Press), script.On(b.Type)}
}

func (b *Bar) Update(ctx script.Context, dt float64) {}

func (b *Bar) Show(ctx script.Context, changed StatusChanged) {
	write(ctx, "Lives", strconv.Itoa(changed.Lives))
	write(ctx, "Energy", fmt.Sprintf("%d of %d", changed.Energy, changed.Most))
	write(ctx, "Wave", fmt.Sprintf("Wave %d of %d", changed.Wave, changed.Waves))
	if button, ok := ctx.Child("Start wave"); ok {
		button.SetDisabled(!changed.Building)
	}
}

func (b *Bar) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Start wave":
		ctx.Announce(WaveAsked{})
	case "Speed":
		b.changeSpeed(ctx)
	case "Menu":
		ctx.Announce(PauseAsked{})
	}
}

func (b *Bar) Type(ctx script.Context, pressed script.KeyPressed) {
	switch pressed.Key {
	case script.KeySpace:
		ctx.Announce(WaveAsked{})
	case "F":
		b.changeSpeed(ctx)
	}
}

func (b *Bar) changeSpeed(ctx script.Context) {
	switch ctx.Speed() {
	case 0:
		return // the game is paused
	case 1:
		ctx.SetSpeed(b.Fast)
	default:
		ctx.SetSpeed(1)
	}
	write(ctx, "Speed", fmt.Sprintf("%vx", ctx.Speed()))
}
