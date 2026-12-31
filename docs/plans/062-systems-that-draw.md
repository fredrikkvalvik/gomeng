# 062: Systems that draw, and particles

Signed off on 2026-12-31. Comes after plan 061.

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
