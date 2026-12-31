# 062: Systems that draw, and particles

Signed off on 2026-12-31. Comes after plan 061. All steps are built. The owner has tried the explosions of steps 1 and 2, and not yet the workbench.

## Goal

A system can draw, in 2D and 3D. The first package is `packages/particles`: an effect is data that a person makes in a workbench. The engine and the editor know nothing about particles.

## The rules

- An entity is something a person made and can see in the editor. What a system draws belongs to the system: it is no entity, and cannot be clicked, found or saved.
- It works like sound: the system lists what is seen now, and the engine draws it.
- A picture is seen as a Sprite on a new child of `Under` would be. An empty `Under` is the scene.

## In the engine

Two more optional methods of a system: `Pictures() []script.Picture` and `Pictures3D() []script.Picture3D`.

```go
type Picture struct {
	Under    EntityRef // what it moves with; empty for the scene. If that is gone, it is not seen
	Position Vec2      // as a child of Under has it
	Offset   Vec2      // moves only what is seen: Position says what it is in front of
	Rotation float64
	Size     Vec2      // in units; zero for that of the image
	Sprite   Sprite    // empty for a plain rectangle
	Tint     Color
	Glow     bool      // it adds light instead of covering what is behind it
	Layer    int       // added to that of Under
}
```

`Picture3D` has a `Vec3` for `Position`, is turned to the camera, and has `Along Vec3`: its right side points this way, as the camera sees it. It is hidden by what is in front of it, takes no light and throws no shadow.

- Order: after all entities of their layer; under a `DepthSort` sorted with its children. The mouse does not know pictures.
- The engine asks at the end of every step and keeps the list for a pause. Loading a state clears it.
- A missing image is logged once and not read again.
- Previews count pictures as something to see. Thumbnails run no systems, so they show none.
- `view.Convert` takes an empty reference for the scene in 2D too. `Running.Run` of an empty one is the run of the current scene. `script.ParseColor` reads a color.

For everybody who makes a workbench:

- `Preview.Around(size Vec3)`: how much there is to see at least. An explosion begins as a point, and the view would be far too close.
- `Tool.Row(name, label) (selected bool)`: a row in a panel that selects, as `Spot` does on the surface.

## The package

```go
type Effect struct {
	Parts []Part // the later ones are in front
	In3D  bool
	Layer int
}

type Part struct {
	Name            string
	Look            script.Sprite // an image, or an animation
	Burst           int           // how many at the start
	Rate            float64       // how many per second
	Delay, Time     float64       // when Rate begins and how long it goes on; 0 for as long as its Emitter
	Life            float64       // seconds
	Area            script.Vec3   // where they begin
	Way             script.Vec3   // where they go, turned as the entity is; zero for every way
	Spread          float64       // degrees around Way
	Speed, Drag     float64
	Gravity         float64
	Turned          string        // upright, any or flight
	Spin            float64       // degrees per second
	Size            script.Vec2
	Scale           script.Curve  // of Size over the life; empty for always 1
	Color, EndColor string
	Glow            bool
	Vary            float64       // from 0 to 1: how different they are
}

type EffectRef struct{ script.Ref[Effect] }

type Emitter struct{ Effect EffectRef } // hidden, it makes nothing new

func Play(on script.Subject, effect EffectRef)
func PlayAt(on script.Subject, effect EffectRef, at script.Vec2, turn float64)
func PlayAt3D(on script.Subject, effect EffectRef, at, way script.Vec3)
```

- An explosion is `particles.Play(ctx, b.Boom)`. A torch is an `Emitter`.
- Particles stay behind when what made them moves, live on when it is gone, and end with their scene. They follow the time of what made them. A reload drops them.
- `Play` leaves out a part that would never end, and logs it once. So is an effect in the wrong world.
- Above a highest number for the game, no new ones are made.
- A new effect begins with one part that can be seen.

## The workbench

Made with `script.RegisterWorkbench`: the effect plays again and again in the middle, beside it a row for each part and the fields of the selected one. A change shows at once.

## Steps

1. Pictures in 2D and 3D, with tests in both modes.
2. Particles in both, with a preview. The owner makes an explosion in 2D and one in 3D, and changes them while they play.
3. Measure in a window: many particles, large ones that glow, and many things that can be seen through.
4. The workbench. The owner tries it.
5. Guide: particles, and a package that draws a health bar. Architecture, decisions.

## Not now

3D models as particles, soft edges where smoke cuts a floor, ribbons, shaders, simulation on the graphics card, effects that have been going on for a while when a scene begins.

## How to try it

Steps 1 and 2, in a new game that uses the engine of this folder:

1. `gomeng new boom`, and in its folder `go mod edit -replace github.com/fredrikkvalvik/gomeng=/path/to/gomeng`, then `go mod tidy`.
2. In `scripts/scripts.go`, import `github.com/fredrikkvalvik/gomeng/packages/particles` and change the last line to `return script.NewHost(sound.New(), particles.New())`.
3. Make `scripts/bomb.go`:

   ```go
   package scripts

   import (
   	"github.com/fredrikkvalvik/gomeng/engine/script"
   	"github.com/fredrikkvalvik/gomeng/packages/particles"
   )

   func init() { script.Register(func() script.Script { return &Bomb{} }) }

   // Bomb goes off when the player presses the key of an action.
   type Bomb struct {
   	Boom   particles.EffectRef // what is seen then
   	Action script.ActionRef    // of the player
   }

   func (b *Bomb) ScriptName() string { return "Bomb" }

   func (b *Bomb) Handlers() []script.Handler { return []script.Handler{script.On(b.press)} }

   func (b *Bomb) press(ctx script.Context, pressed script.KeyPressed) {
   	if pressed.Is(b.Action) {
   		particles.Play(ctx, b.Boom)
   	}
   }
   ```

4. Open it with `gomeng edit`.

**In 2D**

1. Click the arrow above the list, then **effects** under **Data**, and add an entry `boom`. The preview shows sparks, again and again.
2. While they play, change **Speed**, **Drag**, **Color** and **Size** of the part. Those in the air change too.
3. Give the entity `Player` the script `Bomb`, with `boom` as its **Boom** and `confirm` as its **Action**. Play, press Space, and walk away: the sparks stay behind.
4. Stop. Give `Player` the component `particles.Emitter` with an effect whose part has a **Rate** of 60, a **Burst** of 0 and a **Life** of 0.5. Play and walk: that is a torch.

**In 3D**

1. Add an entry `boom3d`, and turn on **In3D**. A unit is a metre there, so set **Speed** to 8 and **Size** to 0.3 and 0.3. The preview can be turned by dragging.
2. In the scene, add an entity with a `Transform3D` at 0, 2, 0 and a `Shape`, and give it `Bomb` with `boom3d`. Add another with a `Transform3D` at 0, 2, 10 and a `Camera3D` that has **Screen** on.
3. Play and press Space. What is in front of the sparks hides them.
4. Give the `Bomb` of `Player` the effect `boom3d` as well, play and press Space. The log says once that it is for the 3D world.

**The workbench**, step 4, in the same game:

1. Click **effects** under **Data**, then the row of `boom`, and the button with the small window on the right of the line **effects** in the inspector. The effect plays in the middle. **Parts** is on the left, and **Part** on the right.
2. Click **Add**. New sparks fly at once, the new row is marked, and its fields are on the right.
3. Change its **Name**, **Color** and **Speed**. The row gets the name, and those in the air change.
4. Rest the mouse on **Drag**. It says what that means.
5. Click the row of the first part. The fields on the right are those of that part.
6. Choose **Effect > Move Down** in the menu bar. The part goes down in the list, and in 2D it is now in front.
7. Press Cmd+D: there is a copy. Click a row and press Backspace: it is gone, and the one after it is marked. Press Cmd+Z twice.
8. Delete all parts, and click **Add**.
9. Open `boom3d`, or turn on **In3D**. Click **Add**: the sparks have the size of the 3D world. Drag in the middle to turn the view.
10. Take `particles.New()` out of `Host`, and the import and `Bomb` with it. The workbench and the component are gone from the editor, which says that `data/effects.toml` belongs to nothing. Put them back, and all is as before.

## Outcome

Steps 1 and 2 are built. What differs from the plan, or was open in it:

- **In 3D, what is closer is in front,** whatever part it is from. Only in 2D are the later parts always in front.
- **`Play` plays where its entity is at that moment.** What still comes from a `Rate` comes at the same place, also when the entity has moved or is gone. An `Emitter` goes along.
- **Particles in 2D are in the scene, with three exceptions.** Made by something `Fixed`, below a `DepthSort` or on the plane of a 3D entity, they move with that, and go with it. Otherwise they would not stay on the screen, be sorted or lie on the plane.
- **Under a `DepthSort`, a whole explosion is sorted as one place:** where it began.
- **`Vary` only makes less:** with 0.3, each particle has between 70 and 100 percent of its `Speed`, `Life`, `Size` and `Spin`. So the numbers of a part are the most there can be.
- **`Turned` is a type with choices,** so that the editor has a menu. Empty counts as upright.
- **`Size` is needed for an image too.** A package cannot ask how large an image is.
- **In a preview, a part that would never end plays for two seconds,** and then the effect starts again without a gap.
- **The highest number is 5000 particles.** Step 3 confirmed it.

Not tried: the editor and the games in a real window, and how fast it draws. Pictures of both games were made without a window. A flash that is larger than its height above a floor is cut off along a hard line, which is under "Not now".

**Found when the owner tried it:** with Space pressed again and again in 3D, the game got slow. Nearly all of the time was on the graphics card: 1450 particles took 0.2 ms to move, and 17 ms more to draw at 1920 by 1080. Every image made smaller was read 16 times for each pixel, and every particle was drawn twice, the second time for a depth that nobody needs. Without these two it is about 5.5 ms.

**Step 3, measured** on an Apple M1 Max, in a release build without a window: the time of a picture less that of an empty scene, in ms. Images are 256x256. The size of a particle is in pixels at 1920x1080, and grows with the screen. Particles that glow and those that can be seen through cost the same.

| Particles | 2D 1080p | 2D 1440p | 2D 4K | 3D 1080p | 3D 1440p | 3D 4K |
|---|---|---|---|---|---|---|
| 1000 of 8 | 1.2 | 1.5 | 1.3 | 2.8 | 3.2 | 2.8 |
| 5000 of 8 | 4.0 | 4.0 | 4.3 | 10.6 | 11.5 | 9.8 |
| 1000 of 64 | 3.9 | 2.6 | 2.7 | 3.6 | 4.9 | 4.5 |
| 5000 of 64 | 18.3 | 10.5 | 10.5 | 18.8 | 28.2 | 18.0 |
| 5000 of 128 | 11.4 | 18.6 | 14.6 | 25.1 | 41.4 | 24.1 |
| 50 of 512 | 1.3 | 1.3 | 1.5 | 2.3 | 5.9 | 2.3 |
| 500 of 512 | 4.9 | 8.0 | 17.5 | 23.4 | 46.4 | 23.2 |

- Moving them is cheap: 0.08 ms for 1000, and 0.4 ms for 5000.
- What costs is how much of the screen they cover, more than how many there are. An image that is much larger than it is shown costs most in 2D.
- The 3D world is drawn at twice the size up to 2560x1600, so 1440p is the slowest, and 1080p costs as much as 4K.
- **5000 stays.** It guards against an effect that never stops growing, and is no promise of a frame rate: 5000 small ones fit in a frame here, 5000 of 64 pixels do not always.
- A weak graphics card has not been measured. Ideas for one, not built: smaller copies of images, a setting for the size that the 3D world or its particles are drawn at, a setting for fewer particles, and cutting off the empty edges of images.

**Step 4, the workbench.** Nothing in the engine or the editor knows about particles. What was open in the plan:

- **There is always a part selected,** if there is one: the first, until the user clicks another.
- **The menu Effect** has Duplicate, Delete, Move Up and Move Down, because the order says what is in front in 2D.
- **A new part is sparks,** as in a new effect, and with the numbers of metres when `In3D` is on. If it is added while the effect plays, its `Burst` comes at once, not in the next round.
- **In every list of the inspector,** the first row of an empty list is now what a new entry has there. Before, it had only zeros. Later rows are copies of the last one, as before.
- **A row that is clicked takes the focus to the surface,** so that the key Delete is for what it selects. Only in a workbench: beside a scene, that key deletes entities.

**Step 5, the guide.** The code of both exercises was run in a game, with scripts built in and with scripts that reload. The clicks of the first one were tried in tests without a window, up to the finished effect.

Not tried: the workbench in a real window, and on Windows and Linux.

**Review of the workbench, 2026-12-31:** "The hardest part was just parsing and understanding what i was looking at. i could not make out what values did what." Plan 065 comes from that.
