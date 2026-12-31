# Time

Things in a game take time: a card glides to its place, a tower reloads, a window fades in.

## Waiting

`After` sends a message to the script itself when some seconds have passed. This is how a tower reloads after a shot:

```go
t.loading = true
ctx.After(t.Pause, Loaded{})
```

`Loaded` is a type of the game's own, and it arrives like any other message:

```go
func (t *Tower) Load(ctx script.Context, loaded Loaded) { t.loading = false }
```

The method must be in the script's `Handlers`.

`ctx.Cancel(Loaded{})` forgets all messages of that type that the script is waiting for. That is useful when something starts over. In `examples/defense`, a line of text says for a few seconds why a card cannot be played. If another reason comes in the meantime, that one should stay for its full time:

```go
ctx.Cancel(HintOver{})
ctx.After(h.Seconds, HintOver{})
```

## Changing something bit by bit

`Animate` calls a function on every update for as long as you say. This moves a card to the place `to`:

```go
from := ctx.Position()
ctx.Animate("glide", seconds, script.EaseOut, func(ctx script.Context, t float64) {
	ctx.SetPosition(from.Mix(to, t))
})
```

- **`t`** says how far the animation is. It goes from 0 to 1, and with the curves below the last call always gets exactly 1.
- **`from.Mix(to, t)`** returns the position that is a part `t` of the way. Colours have a `Mix` too, and for numbers there is `script.Mix(from, to, t)`.
- **`EaseOut`** is a curve: it makes the card slow down before it arrives. The others are `Linear`, `EaseIn`, `EaseInOut` and `Overshoot`. A curve is a function from a number to a number, so you can write your own, or [draw one](#drawing-a-change).
- **`"glide"`** is the name of the animation. Starting another one with the same name on the same script stops the first, so a card that is on its way up can turn around at any moment. `ctx.StopAnimation("glide")` stops it where it is.

The function can change anything a script can change, and several things at once.

## Fading and colouring

Every entity has a `Tint`, a colour that everything it shows is multiplied with, and its children too. White changes nothing. A red one makes things red, for example an enemy that has just been hit. The last part of a colour says how much there is to see, so changing that from 0 to 1 fades something in:

```go
clear := script.Color{R: 1, G: 1, B: 1, A: 0}
ctx.Animate("fade", 0.2, script.Linear, func(ctx script.Context, t float64) {
	ctx.SetTint(clear.Mix(script.White(), t))
})
```

You can set a tint in the editor as well. There it is written like other colours, such as `#ff8080`, or `#ffffff80` for half see-through.

## Picking a color

In the inspector, a color is a small box, and its code next to it. A line across the box says that no color is set.

- **Click the box** to pick another color. In the square, a color gets stronger to the right and darker towards the bottom. The strips below it are for the hue, and for how solid the color is. The scene shows the color while you drag.
- **Below that** are the code and four numbers. The menu chooses what the numbers are. `RGBA` is how much red, green and blue there is, up to 255. `HSLA` is the hue in degrees, and in percent how strong and how light the color is. The last number is always how solid it is, in percent. The editor remembers your choice for each game.
- **None** takes the color away.
- **Escape** closes the picker, and so does a click next to it. During a drag, Escape gives you the old color back.
- **In a table,** double-click the cell with the color.

The settings of your own scripts and [data](19-data.md) can have colors too. Their type is `script.HexColor`, and `Color()` makes a `script.Color` out of one, for functions such as `SetTint`:

```go
type Lamp struct{ Glow script.HexColor }

func (l *Lamp) ScriptName() string { return "Lamp" }

func (l *Lamp) Start(ctx script.Context) {
	ctx.SetTint(l.Glow.Color())
}
```

Without a color, `Color()` is white. The other way round, `script.Color{R: 1, A: 1}.Hex()` is `#ff0000`.

## Pausing, and going faster

`ctx.SetSpeed(0)` pauses the game: scripts do not update, and everything they wait for or animate stands still. Buttons and messages go on working, so a menu can call `ctx.SetSpeed(1)` to continue. `ctx.SetSpeed(2)` makes the game twice as fast. Going to another scene sets the speed back to 1.

The [menu for a break](11-menus.md#try-it-a-menu-for-a-break) fades in while the game is paused. It can do so because it has a `Realtime` component, which makes an entity and its children ignore the speed.

## Try it: a square that beats like a heart

1. Create `scripts/pulse.go` in the folder of [Coin Hunt](05-first-own-game.md):

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Pulse{Size: 1.3, Seconds: 1} })
}

// Pulse makes its entity grow and shrink like a beating heart.
type Pulse struct {
	Size    float64 // how large it gets
	Seconds float64 // from one beat to the next
}

// Beat is when the next beat is due.
type Beat struct{}

func (p *Pulse) ScriptName() string { return "Pulse" }

func (p *Pulse) Handlers() []script.Handler { return []script.Handler{script.On(p.Grow)} }

func (p *Pulse) Start(ctx script.Context) { p.Grow(ctx, Beat{}) }

func (p *Pulse) Grow(ctx script.Context, due Beat) {
	ctx.Animate("pulse", p.Seconds, script.EaseOut, func(ctx script.Context, t float64) {
		size := script.Mix(p.Size, 1, t)
		ctx.SetScale(script.Vec2{X: size, Y: size})
	})
	ctx.After(p.Seconds, Beat{})
}
```

2. In the editor, select **Player**, and add the script **Pulse**.
3. Press **Play**. While it beats, change `script.EaseOut` to `script.Overshoot` and save.

When you save a script, animations that are running jump to their end, while everything that waits goes on waiting. That is why the next beat comes from `After`.

## Drawing a change

A `script.Curve` is a setting that you draw in the editor. It says what a value is at each moment, from the time 0, when something begins, to the time 1, when it is over. `curve.At(t)` returns the value at a time. Take a number that shows how much a hit has hurt: it rises, and is gone after a moment. Its script has two curves:

```go
type Number struct {
	Seconds float64
	Rise    float64      // units
	Size    script.Curve // how large it is meanwhile; 1 is normal
	Fade    script.Curve // how much of it there is to see, from 0 to 1
}
```

Its animation asks both for their value on every update:

```go
from := ctx.Position()
to := from.Sub(script.Vec2{Y: n.Rise})
ctx.Animate("rise", n.Seconds, script.Linear, func(ctx script.Context, t float64) {
	ctx.SetPosition(from.Mix(to, script.EaseOut(t)))
	size := n.Size.At(t)
	ctx.SetScale(script.Vec2{X: size, Y: size})
	ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: n.Fade.At(t)})
	if t == 1 {
		ctx.Destroy(ctx.Ref())
	}
})
```

- **In the inspector,** a curve is a small picture. Click it to open it large. Drag its points, double-click to add one, and press Backspace to delete the selected one.
- **The line is smooth,** and stays between the two points that it goes between. To make a point a sharp corner, select it and click the button with the line below the picture. Two points at the same time make the value jump.
- **Values can be anything,** also below 0 or above 1. The picture always fits all points.
- **The button with the shapes** has curves to begin with, such as `EaseOut`. They go from the first value of your curve to its last.
- **A curve without points** goes straight from 0 to 1. To start with something else, list the points in the function that makes the script, in the order of their time: `script.Curve{{At: 0, Value: 1}, {At: 1, Value: 0}}`.

`Animate` takes a curve too, as `n.Size.At`. Its function then gets the values of the curve, and ends with the last one.

Data can have curves as well, see [Data](19-data.md).

## Try it: draw a heartbeat

A real heart beats twice, and then rests. This goes on from [the square above](#try-it-a-square-that-beats-like-a-heart).

1. In `pulse.go`, replace the field `Size` by a curve:

```go
	Size    script.Curve // how large it is during a beat; 1 is normal
```

2. Give it two beats to start with:

```go
	script.Register(func() script.Script {
		return &Pulse{Seconds: 1, Size: script.Curve{
			{At: 0, Value: 1}, {At: 0.1, Value: 1.3}, {At: 0.2, Value: 1},
			{At: 0.3, Value: 1.2}, {At: 0.5, Value: 1},
		}}
	})
```

3. In `Grow`, use it for the animation. Its values are the sizes, so the line with `script.Mix` goes:

```go
	ctx.Animate("pulse", p.Seconds, p.Size.At, func(ctx script.Context, size float64) {
		ctx.SetScale(script.Vec2{X: size, Y: size})
	})
```

4. Save. In the editor, select **Player** and click the picture next to **Size**. Press **Play**, and drag the points while it beats.

Previous: [Menus and windows](11-menus.md) | Next: [Sound](13-sound.md)
