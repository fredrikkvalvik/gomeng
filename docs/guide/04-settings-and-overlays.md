# Settings and overlays

A script can show its settings in the scene of the editor, and draw what players do not see.

## Show a setting in the scene

Some settings are easier to see than to read. A distance is one: is 60 far? A *gizmo* draws such a setting around the selected entity in the editor, and you can drag it to change it. Players never see it.

To ask for one, write a tag after the field:

```go
Reach float64 `gizmo:"radius"`
```

| Tag | For | What you see |
|---|---|---|
| `gizmo:"radius"` | a `float64` | A circle around the entity. Drag it anywhere to make it larger or smaller. |
| `gizmo:"box"` | a `script.Vec2` | A rectangle that reaches this far to each side. Drag a side or a corner. |
| `gizmo:"point"` | a `script.Vec2` | A place next to the entity, counted from the entity. Drag the dot. |
| `gizmo:"size"` | a `script.Vec2` | A rectangle that is this wide and high, and that grows and turns with the entity. Drag a side or a corner. |

The rectangle of a size is around the entity. For one around another place, name the setting that has the place:

```go
Door script.Vec2
Hole script.Vec2 `gizmo:"size" around:"Door"`
```

You see the gizmos of everything on the entity, and those of one component have handles to drag. A click on the header of a component, or on one of its fields, chooses it, and its header is then a little bluer. The arrow on a header only folds or unfolds what is below it. The button with two arrows at the top of the panel does that for all of them. Until you choose one, it is the first, with the place and size of the entity itself.

A setting can also refer to something else in the game, such as a sound: `Hit script.SoundRef`. Such a setting is a **reference**, and its type says to what:

| Type | What it refers to | What takes it |
|---|---|---|
| `script.SoundRef` | A sound in `assets/` | [`sound.Play`](13-sound.md) |
| `script.ImageRef`, `script.ModelRef`, `script.FontRef` | An image, a [model](17-3d.md#models) or a font in `assets/` | Components such as `Sprite` and `Text` |
| `script.TemplateRef` | A [template](06-scripts-that-work-together.md#making-and-removing-entities) | `ctx.Spawn` |
| `script.SceneRef` | A [scene](06-scripts-that-work-together.md#going-to-another-scene) | `ctx.SwitchScene` |
| `script.EntityRef` | Another [entity](06-scripts-that-work-together.md#finding-entities) in the same scene or template | `ctx.Entity` |
| `script.ActionRef` | An [action](08-text-camera-and-input.md#reacting-to-the-keyboard) of the player, such as a jump | `input.Held` |
| `script.SheetRef`, `script.AnimationRef` | A [sheet](14-images-that-move.md) of frames, or an animation in one | `Sprite` |
| `script.ModelAnimationRef` | An animation in the file of a [model](17-3d.md#models) | `Model` |
| `script.TileGroupRef` | A [kind of tiles](15-maps.md#kinds-of-tiles), such as walls | `tiles.InGroup` |
| `script.Ref[T]` | An entry of your own [data](19-data.md), whose type is `T` | Its method `Get` |

In the editor, such a field is a button with the name of what it refers to. Click it to see what the game has of that kind, and [choose something else](30-editor-scene-and-values.md#choosing-what-a-field-refers-to). New files in `assets/` show up there by themselves.

Your script never has the name of a thing in it. It passes the field on, as in `sound.Play(ctx, l.Hit)`. So you can give an entity, an entry or an animation of a sheet another name in the editor, and everything that refers to it follows.

An empty field has a mark in the editor, and so has one whose file or entity is gone. The log says so too when the game plays. If the script can do without, say that with a tag, and ask `IsSet` where it matters:

```go
Miss script.SoundRef `optional:"true"` // for a hit that does nothing
```

Only settings can have a gizmo, so the name of the field must start with a capital letter. If a tag is misspelled, or does not fit its field, the log says so. The values of data can have gizmos as well, see [See and drag a value in the preview](21-previews.md#see-and-drag-a-value-in-the-preview).

Try it with a lamp that lights up while the square is near. Create `examples/mover/scripts/lamp.go`:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Lamp{Reach: 90} })
}

// Lamp lights up while something is near.
type Lamp struct {
	For   script.EntityRef
	Reach float64 `gizmo:"radius"`
}

func (l *Lamp) ScriptName() string { return "Lamp" }

func (l *Lamp) Update(ctx script.Context, dt float64) {
	guest, ok := ctx.Entity(l.For)
	if !ok {
		return
	}
	light := script.Color{R: 0.3, G: 0.3, B: 0.3, A: 1}
	if ctx.Position().Distance(guest.Position()) < l.Reach {
		light = script.White()
	}
	ctx.SetTint(light)
}
```

1. Add an entity called `Lamp`, with the `Position` 320 and 60, and the `Scale` 0.5 and 0.5.
2. Add a **Sprite** with the `Image` `square.png`, and **Script: Lamp**. A circle appears around the lamp.
3. The field `For` is still empty, and has a mark. Drag **Square** from the list on the left onto it.
4. Click **Play**. The lamp lights up whenever the square passes through the circle.
5. Click the header **Lamp** on the right. The circle is brighter now.
6. Drag it while the game plays. The larger it is, the longer the lamp stays on.
7. Press Cmd+Z to undo that.

## Try it: a moon that goes around

A gizmo is always around its own entity, and moves along with it. So put a setting on the entity that is in the middle of it. For something that flies in a circle, that is not the thing that flies: it is the place it flies around. Make that place an entity too, and the parent of what moves.

Create `examples/mover/scripts/orbit.go`:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Orbit{Speed: 2, Radius: 60} })
}

// Orbit moves the children of its entity in a circle around it.
type Orbit struct {
	Speed  float64 // radians per second
	Radius float64 `gizmo:"radius"`

	state orbitState
}

type orbitState struct{ Angle float64 }

func (o *Orbit) ScriptName() string { return "Orbit" }

func (o *Orbit) Update(ctx script.Context, dt float64) {
	o.state.Angle += o.Speed * dt
	for _, child := range ctx.Children() {
		child.SetPosition(script.Vec2{
			X: math.Cos(o.state.Angle) * o.Radius,
			Y: math.Sin(o.state.Angle) * o.Radius,
		})
	}
}

func (o *Orbit) SaveState() ([]byte, error) { return script.Encode(o.state) }

func (o *Orbit) LoadState(data []byte) error { return script.Decode(data, &o.state) }
```

The position of a child counts from its parent, so the script does not need to know where the middle is.

1. Add an entity called `Planet`, with the `Position` 500 and 120, and **Script: Orbit**. It has no image, so the scene shows a small diamond in the middle of the circle.
2. Add another entity called `Moon`, with the `Scale` 0.3 and 0.3, and a **Sprite** with the `Image` `square.png`.
3. In the list on the left, drag **Moon** onto **Planet**.
4. Click **Play**, and then **Planet** in the editor's list. The moon follows the circle.
5. Click the header **Orbit** on the right, and drag the circle while the game plays. The moon flies closer or further away.

The same works for an area that enemies guard: the area is an entity with a radius, and the enemies are its children. You can then move an enemy without moving the area, and move the area with all its enemies.

## Seeing what players do not see

Why does the hero stop here, and what is it that catches my click? The answer is often something that has no image. An *overlay* draws such a thing with lines, over the picture of the game, for you alone. You see it in the editor and in the window of the game that you play from there, and an exported game has none.

Every game has these two:

| Overlay | What it shows |
|---|---|
| **Areas** | Where things react to the mouse, such as buttons |
| **Hidden** | Where things are that are hidden now |

Packages bring more, such as [the colliders](18-physics.md#seeing-what-things-touch) of `physics2d`, and so can your scripts.

- **View > Overlays** lists them all. Choose the ones you want to see. You can choose as many as you like.
- The button **Overlays**, next to **Play**, **Pause** and **Stop**, shows and hides all that you have chosen. Use it while you play, too.
- A component with an overlay has a button in its header that chooses the same one.
- **View > Overlays > Hide Pictures** leaves out the game's own pictures, so that only the lines are left.
- An entity that you have selected shows the overlays of its own components in the editor, even if they are off.

The editor remembers all this for each game, on this computer.

A script has an overlay if it has the method `Overlay`. The engine calls it for each entity with the script, and the overlay has the name of the script. This one is for [the lamp](#show-a-setting-in-the-scene), and shows whom it waits for. Add it to `lamp.go`:

```go
// Overlay shows whom the lamp waits for.
func (l *Lamp) Overlay(ctx script.Context, lines script.Lines) {
	guest, ok := ctx.Entity(l.For)
	if !ok {
		return
	}
	if ctx.Position().Distance(guest.Position()) < l.Reach {
		lines.Color(script.Color{R: 0.3, G: 0.9, B: 0.4, A: 1})
	}
	lines.Path(ctx.Position(), guest.Position())
}
```

1. Save the file, choose **View > Overlays > Lamp**, and click **Play**. A line goes from the lamp to the square.
2. Watch it turn green whenever the square is near enough.
3. Click the button **Overlays**, and the line is gone from the game's window. The editor keeps it as long as the lamp is selected.

These draw, and all places count from where the `Position` of the entity does:

| Method | What it draws |
|---|---|
| `lines.Color(color)` | Nothing. It is the color of all that comes after it. |
| `lines.Path(a, b, c)` | A line through places, as many as you like |
| `lines.Loop(a, b, c)` | The same, and back to the first |
| `lines.Circle(middle, radius)` | A circle |
| `lines.Path3D`, `lines.Loop3D` | The same in the [3D world](17-3d.md), with places that are a `script.Vec3` |
| `lines.Circle3D(middle, axis, radius)` | A circle there. `axis` is the direction from which it looks round: with `script.Vec3{Y: 1}`, it lies on the ground. |

An overlay only draws. It is also called while the game is paused or has not started, so it cannot rely on `Start`. If it tries to change an entity, the log says so, and it stays off until you save a script.

Previous: [Add something of your own](03-first-script.md) | Next: [Your first own game](05-first-own-game.md)
