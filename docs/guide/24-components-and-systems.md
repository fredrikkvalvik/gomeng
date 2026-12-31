# Components and systems of a package

A script is about one thing: this hero, that door. Some things are about everything at once, such as [physics](18-physics.md), or a wind that carries whatever is light. A package can bring those, in two parts:

- A **component** holds facts about an entity, such as how heavy it is. It does nothing by itself. You add it in the editor like the [components of the engine](31-components.md), and scripts [read and change it](06-scripts-that-work-together.md#reading-and-changing-components) in the same way. Comments on its fields [show in the editor](03-first-script.md#say-what-a-setting-means), so whoever uses the package can read there what they mean.
- A **system** gives the components a meaning. There is one for the whole game. It keeps what has to be remembered, and most run after the scripts in every update.

## Try it: a wind

This is a package in [Coin Hunt](05-first-own-game.md). `coin-hunt` is the name of the game's module, which is in `go.mod`.

1. Create `wind/wind.go`, in a folder next to `scripts`:

```go
// Package wind has a wind that moves light things.
package wind

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterComponent(func() Sail { return Sail{Weight: 1} })
	script.Compile(New, Turn, Settings{}, Sail{})
}

// Sail lets the wind move an entity.
type Sail struct {
	Weight float64 `above:"0"`
}

// Settings say how the wind begins.
type Settings struct {
	Way script.Vec2 // units per second
}

// Weather is the wind of one game.
type Weather struct {
	way    script.Vec2
	turned bool // it blows the other way
}

// New makes the system.
func New(settings Settings) script.Loader {
	return script.NewLoader(func() *Weather { return &Weather{way: settings.Way} })
}

// Turn makes the wind blow the other way.
func Turn(in script.InGame) {
	w := script.Loaded[*Weather](in)
	w.turned = !w.turned
}

// blows returns the way that the wind blows now.
func (w *Weather) blows() script.Vec2 {
	if w.turned {
		return w.way.Mul(-1)
	}
	return w.way
}

// AfterScripts moves everything that has a sail.
func (w *Weather) AfterScripts(game script.Game, dt float64) {
	way := w.blows()
	for e, sail := range script.All[Sail](game) {
		e.SetPosition(e.Position().Add(way.Mul(dt / sail.Weight)))
	}
}

// SaveState keeps whether the wind has turned.
func (w *Weather) SaveState() ([]byte, error) { return script.Encode(w.turned) }

// LoadState goes on with it.
func (w *Weather) LoadState(data []byte) error { return script.Decode(data, &w.turned) }
```

2. A game lists its systems in `Host`. Change `scripts/scripts.go` to this. If there are other systems in the list already, keep them, with commas between them:

```go
// Package scripts holds the game's scripts, one per file.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"

	"coin-hunt/wind"
)

// Host is how the engine gets at the scripts in this package.
func Host() *script.Host {
	return script.NewHost(wind.New(wind.Settings{Way: script.Vec2{X: 40}}), sound.New())
}
```

3. Scripts call the functions of the package. Create `scripts/leaf.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"

	"coin-hunt/wind"
)

func init() {
	script.Register(func() script.Script { return &Leaf{} })
}

// Leaf turns the wind when the player presses Enter.
type Leaf struct{}

func (l *Leaf) ScriptName() string { return "Leaf" }

func (l *Leaf) Handlers() []script.Handler { return []script.Handler{script.On(l.press)} }

func (l *Leaf) press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionConfirm) {
		wind.Turn(ctx)
	}
}
```

4. In the editor, go to the scene `main`. Add an entity called `Leaf` at 100, 60. Give it a **Sprite** with the `Image` `player.png`, the component **wind.Sail** and the **Script: Leaf**.
5. Press **Play**. The leaf drifts to the right. Press Enter, and it comes back. With a **Weight** of 2, it is half as fast.

What the parts of the package do:

- **`RegisterComponent`** adds a component, and says what a new one begins with. Its fields are numbers, texts, `true` or `false`, `Vec2`, `Vec3`, and references such as `script.SoundRef`. After a field, you can say which numbers fit: `least:"0"`, `above:"0"`, `most:"100"` and `whole:"true"`. The fields of scripts and of data can have these too. A number with both a `least` and a `most` gets a slider in the editor. To give the component an icon of its own in the editor, import `github.com/fredrikkvalvik/gomeng/engine/icon` and add one at the end: `script.RegisterComponent(func() Sail { return Sail{Weight: 1} }, script.WithIcon(icon.Wind))`. [Lucide](https://lucide.dev/icons) shows all icons.
- **`Compile`** lists the functions and types that scripts use. The package is then compiled also while you develop, which makes it fast. When you change it, the editor builds the game again and goes on where it was.
- **`NewLoader`** wraps the function that makes the system. Each running game gets one of its own, and so does each preview.
- **`InGame`** is what a function takes that is about the whole game, like `Turn`. You can pass it `ctx`, an entity, or the `game` that a system gets.
- **`Subject`** is what a function takes that is about one entity, such as one that says how strongly the wind pulls at it. You can pass it `ctx`, or another entity.
- **`Loaded`** finds the system. If the game does not have it in `Host`, the script stops and says so.
- **`All`** goes through all entities with a component. What you change in one of the package's own counts at once.
- **`SaveState`** and **`LoadState`** keep what the system has to remember when scripts reload. Leave them out if there is nothing. Settings do not belong in there: when you change `Way` in `Host`, the wind should follow.

What a system does depends on which of these methods it has. All of them are optional:

| Method | When the engine calls it |
|---|---|
| `AfterScripts(game script.Game, dt float64)` | After every update of the scripts. In a pause it is not called. |
| `AfterUpdate(game script.Game, dt float64)` | At the end of every update, also in a pause. `dt` is the player's time, whatever the speed of the game is. |
| `Hear(game script.Game, on script.EntityRef, message any)` | When something happens that the engine tells scripts, such as `Pressed`. `on` is the entity that it is about. |
| `Sounds() []script.Voice` | After every update, to ask what is to be heard now |
| `Pictures() []script.Picture` | At the end of every update, to ask what is to be seen now, besides the entities |
| `Pictures3D() []script.Picture3D` | The same for the 3D world |
| `Overlays() []script.Overlay` | When it is played from the editor, to ask which [overlays](04-settings-and-overlays.md#seeing-what-players-do-not-see) there are |

A system can also use parts of the engine. `Loaded` finds them, as in `script.Loaded[script.Disk](game)`:

| Part | What it does |
|---|---|
| `script.Input` | Says what the player holds down, and where the mouse is |
| `script.Screen` | Says what the camera shows, and what is where |
| `script.Running` | Says how fast time goes for an entity, and tells one run of a scene from the next |
| `script.Disk` | Keeps bytes until the next time the game is started |
| `script.Audio` | Says how long the file of a sound is |

To take a package out of a game, remove its system from the list in `Host`, and everything in your scripts that uses it. The editor builds the game again, and what the package added is gone. Your files stay as they are: its components are still in the scenes, and the inspector says that the game does not have them. In the same way, the editor says if a file in `data` belongs to nothing.

## Try it: see the wind

Nobody can see a wind. An [overlay](04-settings-and-overlays.md#seeing-what-players-do-not-see) of the package can show it to whoever makes the game. Here, everything with a **Sail** gets a line to where it will be in a second.

1. Add this to `wind/wind.go`:

```go
// Overlays shows in the editor where the wind takes everything.
func (w *Weather) Overlays() []script.Overlay {
	return []script.Overlay{{Name: "Wind", For: []any{Sail{}}, Draw: w.draw}}
}

func (w *Weather) draw(game script.Game, lines script.Lines) {
	lines.Color(script.Color{R: 0.4, G: 0.8, B: 1, A: 1})
	for e, sail := range script.All[Sail](game) {
		if !lines.About(e) {
			continue
		}
		end := e.Position().Add(w.blows().Mul(1 / sail.Weight))
		lines.Path(e.Position(), end)
		lines.Circle(end, 3)
	}
}
```

2. Save. When the editor has built the game again, select **Leaf**. A blue line points to the right.
3. Choose **View > Overlays > Wind**, and press **Play**. The line goes along with the leaf, and turns when you press Enter.
4. Press **Stop**, and set the **Weight** to 2. The line is half as long.

- **`Name`** is what the menu calls it.
- **`For`** lists the components that it is about, each as an empty value. They get the button in their header, and show the overlay when they are selected. An overlay about the whole game leaves it out.
- **`Draw`** draws it for the whole game, whenever somebody looks. It cannot change anything.
- **`lines.About`** says which entity the next lines are about. Their places then count from where its `Position` does. It returns `false` if only another entity is looked at now, so there is nothing to draw for this one. Lines before the first `About` have their places in the scene.

## Try it: a package that draws health bars

A system can draw. It returns a list of pictures, and the engine shows them until the next update. A picture is not an entity: you cannot click it or find it in the list of the scene. That is good for what follows from something else, such as a bar above everything that has health.

1. In the folder of [Coin Hunt](05-first-own-game.md), create `lifebar/lifebar.go`:

```go
// Package lifebar draws a bar above everything that has health.
package lifebar

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterComponent(func() Health { return Health{Now: 10, Most: 10, Above: 24} })
	script.Compile(New, Hurt, Health{})
}

// Health is how much an entity can take.
type Health struct {
	Now   float64 `least:"0"` // how much is left
	Most  float64 `above:"0"` // how much there is when nothing is missing
	Above float64 // how far the bar is above the middle of the entity, in units
}

// Bars draws the bars of one game.
type Bars struct {
	pictures []script.Picture
}

// New makes the system.
func New() script.Loader { return script.NewLoader(func() *Bars { return &Bars{} }) }

// Hurt takes some health away.
func Hurt(who script.Subject, by float64) {
	e, ok := who.Game().Entity(who.Ref())
	if !ok {
		return
	}
	if health, ok := script.Get[Health](e); ok {
		health.Now = max(health.Now-by, 0)
		script.Set(e, health)
	}
}

const width, height = 32, 4 // of a bar, in units

// AfterUpdate makes the list of what there is to see.
func (b *Bars) AfterUpdate(game script.Game, dt float64) {
	b.pictures = nil
	for e, health := range script.All[Health](game) {
		full := width * script.Clamp(health.Now/health.Most, 0, 1)
		b.pictures = append(b.pictures,
			script.Picture{
				Under:    e.Ref(),
				Position: script.Vec2{Y: -health.Above},
				Size:     script.Vec2{X: width + 2, Y: height + 2},
				Tint:     script.Color{R: 0.1, G: 0.1, B: 0.15, A: 1},
				Layer:    1,
			},
			script.Picture{
				Under:    e.Ref(),
				Position: script.Vec2{X: (full - width) / 2, Y: -health.Above},
				Size:     script.Vec2{X: full, Y: height},
				Tint:     script.Color{R: 0.9, G: 0.25, B: 0.3, A: 1},
				Layer:    1,
			})
	}
}

// Pictures is what the engine asks for after every update.
func (b *Bars) Pictures() []script.Picture { return b.pictures }
```

2. In `scripts/scripts.go`, import `"coin-hunt/lifebar"`, and add `lifebar.New()` to the list in `Host`, after a comma.
3. Something has to hurt the player. Create `scripts/thorn.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"

	"coin-hunt/lifebar"
)

func init() {
	script.Register(func() script.Script { return &Thorn{} })
}

// Thorn hurts its entity when the player clicks it.
type Thorn struct{}

func (h *Thorn) ScriptName() string { return "Thorn" }

func (h *Thorn) Handlers() []script.Handler { return []script.Handler{script.On(h.click)} }

func (h *Thorn) click(ctx script.Context, clicked script.Clicked) {
	lifebar.Hurt(ctx, 3)
}
```

4. In the scene `main`, select the player. Add the component **lifebar.Health**, the component **Area** with a `Size` of 32 and 32, and the **Script: Thorn**.
5. Press **Play**. There is a bar above the player, which comes along when it walks. Click the player, and the bar gets shorter.

What a picture has:

- **`Under`** is the entity that it moves with, is turned with and is hidden with. `Position` counts from there. Without an `Under`, it counts from the scene.
- **`Size`** is in units, and **`Tint`** is a color. A picture with a **`Sprite`** shows an image, and one without is a rectangle. One without a `Tint` cannot be seen, so use `script.White()` for an image as it is.
- **`Layer`** is added to that of the entity. In the same layer, pictures are in front of entities, and later ones in front of earlier ones.

For the 3D world, a system has a method `Pictures3D`, which returns `script.Picture3D`. These always face the camera.

Previous: [Making your own tools](23-tools.md) | Next: [Making a workbench](25-workbenches.md)
