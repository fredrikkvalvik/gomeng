# Explosions, fire and smoke

An explosion is made of many small pictures that fly apart and fade away. Each of them is a **particle**. The package `packages/particles` shows them, in 2D and in 3D.

What an explosion looks like is an **effect**, an entry of [data](19-data.md). It consists of **parts**: one for the sparks and one for the smoke, for example. A part says how many particles there are, where they go, and how they look at the start and at the end. You make an effect by looking at it while it plays again and again in the editor.

## Try it: an explosion

This is for [Coin Hunt](05-first-own-game.md). It needs only its player.

1. A game lists the packages with a [system](24-components-and-systems.md) that it uses in `Host`. Change `scripts/scripts.go` to this. If there are other systems in the list already, keep them, with commas between them:

```go
// Package scripts holds the game's scripts, one per file.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

// Host is how the engine gets at the scripts in this package, and at the systems that the game
// uses.
func Host() *script.Host { return script.NewHost(sound.New(), particles.New()) }
```

2. Create `scripts/bomb.go`:

```go
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

func init() {
	script.Register(func() script.Script { return &Bomb{} })
}

// Bomb goes off when the player presses Enter or Space.
type Bomb struct {
	Boom particles.EffectRef // what is seen then
}

func (b *Bomb) ScriptName() string { return "Bomb" }

func (b *Bomb) Handlers() []script.Handler { return []script.Handler{script.On(b.press)} }

func (b *Bomb) press(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Is(script.ActionConfirm) {
		particles.Play(ctx, b.Boom)
	}
}
```

3. In the editor, click the arrow above the list, then **effects** under **Data**, and then the plus above the table. Change the **Key** of the new entry to `boom`, and press Enter. The preview shows sparks, again and again.
4. Click the button with the small window, on the right of the line **effects** in the inspector. The [workbench](21-previews.md#the-workbench-of-an-entry) of the effect opens. On the left are its parts, and on the right are the values of the selected one, in sections.
5. Click the title of the section **Start**. In the middle, a circle shows how far the sparks fly. Drag the point at its top further out, and the **Speed** goes up: make it about 150. Then set **Gravity**, in the section **Movement**, to 200. The sparks fall now.
6. Click **Add** on the left. There is one more part, which looks like the first one did, and it is selected. Change its **Name** to `smoke`. Set **At Once** to 12, **Lifetime** to 2, **Speed** to 60, **Gravity** to -30, and both numbers of **Size** to 40. Set **Color** to `#808080` and **End Color** to `#40404000`, and turn **Glow** off.
7. The smoke covers the sparks, because later parts are in front. Choose **Effect > Move Up** in the menu bar.
8. Close the window with Cmd+W. Go to the scene `main`, select the player, and add the **Script: Bomb**. Choose `boom` as its **Boom**.
9. Press **Play**, and then Space. Walk away: the smoke stays behind. Leave the game open, change a color of the effect, and press Space again.

## What a part can do

Rest the mouse on the name of a field to see what it means. The panel has them in five sections:

| Section | Fields | What they are for |
|---|---|---|
| **Look** | **Image** | An image, or an [animation](14-images-that-move.md). Without one, a particle is a rectangle. |
| | **Size**, **Size over Life** | How large they are, and a curve for how that changes while they are there |
| | **Color**, **End Color** | They go from one color to the other. Two more digits say how solid it is: `#ffcc0080` is half see-through, and one that ends with `00` fades away. |
| | **Glow** | They add light to what is behind them. Many on top of each other get bright, as fire does. |
| **Amount** | **At Once** | How many come together at the start, as in an explosion |
| | **Per Second** | How many more come every second, as in a flame |
| | **Lifetime** | How many seconds each one is there |
| **Start** | **Area** | How large the box is that they begin in |
| | **Direction**, **Spread** | Where they go, and how many degrees to each side of that. With a **Spread** of 180, they go everywhere. |
| | **Speed** | How fast they are at first |
| **Movement** | **Slowdown**, **Gravity** | How quickly they get slower, and how strongly they are pulled down. With a **Gravity** below 0 they rise, as smoke does. |
| | **Facing**, **Spin** | How the pictures are turned, and how fast they go on turning |
| **More** | **Randomness** | How different they are. With 0.3, each has between 70 and 100 percent of the **Speed**, **Lifetime**, **Size** and **Spin**. |
| | **Start After**, **Stop After** | When those of **Per Second** begin to come, and for how long they do |

**More** is closed at first. The small arrow in its title opens it.

You can also shape **Start** with the mouse. A box is as large as the **Area**, and a cone shows where the particles go. This is how it works in 2D, and [explosions in 3D](#explosions-in-3d) are a bit different:

- Drag a corner of the box to change the **Area**. While that is 0, all four corners are in the middle.
- Drag the point at the tip of the cone to change the **Direction** and the **Speed** together.
- Drag one of the points at its sides to change the **Spread**. At 180, the cone is a full circle. The closer you drag to the middle, the larger the steps, as when you [turn an entity](30-editor-scene-and-values.md#stopping-at-steps), and the same circles show them.

The cone ends where a particle gets to in its **Lifetime**, if there is no **Gravity**. If the tip is out of sight, zoom out.

Click the title **Look** to see two frames. One is where the particles begin, and is as large as the **Size**. Drag the arrow at its side to change how wide they are, and the arrow above it for how high. The other frame is where the middle path ends, and is as large as a particle at the end of its **Lifetime**. Drag the arrow at its corner to let the particles grow or shrink. This changes the last value of **Size over Life**.

Click the title **Movement** to see the paths that particles take, as rows of dots. One is in the middle of the cone, and the others are at its sides. The time from each dot of a path to the next is the same, so the dots are far apart where particles are fast, and close together where the **Slowdown** has made them slow.

Drag the arrow at the end of the middle path up or down to change the **Gravity**, so that the path ends there. A line goes to it from where the path would end without **Gravity**. Drag the arrow back to that place, and it stops at 0. The paths and the arrow are there when the **Lifetime** is more than 0. It works the same in 3D.

Soft round images look best for fire and smoke: white, and see-through towards the edge. **Color** gives them their color. Make them about as large as they are shown, because large images take longer to draw.

In the menu **Effect** of the workbench, **Duplicate** copies the selected part, and **Delete** removes it, as the key Delete does. After a click on a point of the box or the cone, nothing is deleted until you click the part on the left again.

## Something that burns all the time

A torch has the component **particles.Emitter**: its effect goes on as long as the entity is there and is not hidden.

1. Add an effect `flame`, and open its workbench. Set **At Once** to 0, **Per Second** to 60 and **Lifetime** to 0.5. The **Direction** is up already: its `Y` is -1, because up is less in 2D. Set **Spread** to 15, and both numbers of **Size** to 12.
2. In the scene `main`, add an entity called `Torch`, and give it the component **particles.Emitter** with the **Effect** `flame`.
3. Drag the torch to where you want it, and press **Play**. It burns there.

`Play` leaves out a part that has a **Per Second** and no **Stop After**, because it would never end. The log says so.

## Explosions in 3D

Turn on **In 3D** at the bottom of the panel with the parts. The surface shows the effect in the 3D world, and dragging turns the view. An entity with a `Transform3D` can play it, with the same script.

- A unit is a meter, so numbers are much smaller than in 2D: a **Speed** of 8 and a **Size** of 0.3 are good for sparks. **Add** begins with these when **In 3D** is on.
- **Start** shows a box and a cone in space. Drag the arrow at the end of the cone to make it longer or shorter, which changes the **Speed**. It works from a **Speed** of 0 too.
- Beside that arrow are two points, each on a short curved line. Drag one along its line to turn the cone, which changes the **Direction**. **Up** turns it up and down, and **Sideways** to its sides. They stop at steps, and the circles show where, as when you [turn an entity](30-editor-scene-and-values.md#stopping-at-steps). They are there when the **Speed** is more than 0.
- One corner of the box has an arrow for each direction, as an entity in 3D has: red for `X`, green for `Y` and blue for `Z`. Drag an arrow to change the **Area** only that way, or the square between them to change `X` and `Z` together. The square is a little outside of the corner.
- The points at the sides of the cone change the **Spread**. At 180, the cone is a ball.
- The frames of **Look** stand upright, and each is there twice, as a cross, so that you can see one of the two from every side. The arrows of both do the same. From straight above, the arrow for how high the particles are is not there.
- A point or an arrow that cannot be dragged well from where you look is not there: turn the view, and it is.
- Up is more in 3D. For a flame, the `Y` of **Direction** is 1. A part that you made before you turned on **In 3D** still has -1.
- Particles always face the camera, and what is in front of them hides them.

## More about playing effects

- `particles.PlayAt(ctx, b.Boom, at, turn)` plays an effect at another place, turned by some degrees. In 3D, that is `PlayAt3D`, which takes the direction that the front of the effect faces: away from a wall that was hit, for example.
- What plays goes on when its entity is destroyed, and ends when the scene does. It stops in a pause, unless the entity is `Realtime`.
- A game has at most 5000 particles at once. After that no new ones come until others are gone.
- Many large particles on top of each other take the longest to draw. If a game gets slow, use fewer or smaller ones, and a shorter **Lifetime**.

Previous: [Seeing an entry while you edit it](21-previews.md) | Next: [Making your own tools](23-tools.md)
