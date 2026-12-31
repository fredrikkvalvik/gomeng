# Moving, aiming and luck

A place and a direction are both a `script.Vec2`, with an `X` and a `Y`. These methods calculate with them, so that a script says what it wants:

| You want | Write |
|---|---|
| The way from one place to another | `to.Sub(at)` |
| How far that is | `at.Distance(to)` |
| Only its direction, with a length of 1 | `to.Sub(at).Unit()` |
| To go on in a direction | `at.Add(way.Mul(speed * dt))` |
| To go a step towards a place, and stop there | `at.Toward(to, speed*dt)` |
| To slow down as you come closer | `at.Mix(to, script.Closer(5, dt))` |
| To be no faster than something | `speed.Limit(most)` |

`Toward` returns exactly the place it goes to once it is there, so `at == to` tells you that something has arrived. The 5 in `Closer` is its haste: with a higher one, it is there sooner.

In 3D, a place is a `script.Vec3`, which has these methods as well.

## Angles

Angles are in degrees, clockwise, and 0 is to the right. That is how the `Rotation` of an entity works, so this turns something towards a target:

```go
ctx.SetRotation(target.Sub(ctx.Position()).Angle())
```

- **`script.FromAngle(30)`** is the other way around: the direction of an angle.
- **`way.Rotated(15)`** turns a direction a little, such as for shots that fan out.
- **`script.RotateToward(angle, to, step)`** turns by a step, and takes the short way: from 350 to 10 is 20 degrees, not 340.
- **`script.ShortestTurn(from, to)`** says how far that is, and is below 0 to the left.

In 3D, `Front()` of a `Transform3D` is the way a model looks. A camera looks the other way.

## Numbers

`script.Clamp(health, 0, 100)` keeps a number between two others. `script.Wrap(choice+1, 0, 4)` begins again at 0 when it gets to 4, as in a menu. `script.Toward` goes to a number in steps, and `script.Part(20, 80, x)` says how far `x` is on the way from 20 to 80, from 0 to 1.

## Luck

Go's `math/rand` makes random numbers, and is all you need for a coin that jumps somewhere else. In a card game you want more: the same start should deal the same cards, and the deck should go on with the same luck after a change to a script. The package `random`, in `packages/random`, does that:

```go
func (d *Deck) Start(ctx script.Context) {
	d.state.Luck = random.New(d.Seed, "deck")
	d.state.Cards = d.state.Luck.Shuffle(d.state.Cards)
}
```

- A **seed** is a number that decides all luck to come: the same one gives the same game. `random.NewSeed()` returns another one every time. Take one at the start of a game, and use it everywhere.
- **`"deck"`** is what this luck is for. Give the rewards another name, and drawing one more card does not change them.
- Keep what `New` returns in what your script [saves](27-saving.md), here `d.state`. To hand it to a function, pass a pointer: a copy would give the same numbers again.

| Method | What it returns |
|---|---|
| `Int(6)` | A whole number from 0 to 5 |
| `Between(2, 5)` | Any number from 2 to 5 |
| `Chance(0.2)` | `true` one time out of five |
| `Pick(list)` | One thing of a list |
| `PickWeighted(list, weight)` | One thing of a list, where a function says how likely each is |
| `Shuffle(list)` | The same things in another order |

## Try it: a moth

1. Create `examples/mover/scripts/moth.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Moth{Speed: 150, Turn: 240, Seed: 1} })
}

// Moth flies from one place to another, and cannot turn at once.
type Moth struct {
	Speed float64 // units per second
	Turn  float64 // degrees per second
	Seed  int

	state mothState
}

type mothState struct {
	Luck  random.Source
	To    script.Vec2
	Angle float64
}

func (m *Moth) ScriptName() string { return "Moth" }

func (m *Moth) Start(ctx script.Context) {
	m.state.Luck = random.New(m.Seed, "moth")
	m.choose()
}

// choose picks the next place.
func (m *Moth) choose() {
	m.state.To = script.Vec2{X: m.state.Luck.Between(40, 600), Y: m.state.Luck.Between(40, 440)}
}

func (m *Moth) Update(ctx script.Context, dt float64) {
	at := ctx.Position()
	if at.Distance(m.state.To) < 50 {
		m.choose()
	}
	want := m.state.To.Sub(at).Angle()
	m.state.Angle = script.RotateToward(m.state.Angle, want, m.Turn*dt)
	ctx.SetPosition(at.Add(script.FromAngle(m.state.Angle).Mul(m.Speed * dt)))
	ctx.SetRotation(m.state.Angle)
}

func (m *Moth) SaveState() ([]byte, error) { return script.Encode(m.state) }

func (m *Moth) LoadState(data []byte) error { return script.Decode(data, &m.state) }
```

2. Run `mise run editor`, and add an entity called `Moth` in the middle, with the `Scale` 0.4 and 0.2. Add a **Sprite** with the `Image` `square.png`, and **Script: Moth**.
3. Press **Play**. The moth flies around in curves. Press **Stop** and then **Play**, and it flies the same way again.
4. Stop, change its `Seed`, and play again: now it flies another way.
5. While it plays, set `Turn` to 90. It needs much wider curves, and can miss a place and circle around it.

Previous: [Text, the camera and the mouse](08-text-camera-and-input.md) | Next: [Choosing a look](10-look.md)
