# Pictures of systems, particles and overlays

## Pictures of systems

A system lets the player see something with lists of `api.Picture` and `api.Picture3D`. A picture is no entity: `game.At`, `script.All` and a state do not know it. Everything about them is in `engine/paint.go`.

- **When.** `game.paint` asks each system at the end of `game.step`, and keeps the lists in `game.pictures` until the next one, so they stay in a pause. `game.wipe` clears them when the systems are replaced: by `Load`, and when the scripts reload.
- **Where.** A picture is where a `Sprite` on a new child of `Under` would be, with the grid of a `Projection` and what `Under` has of tint, layer and being hidden. No `Under` is the scene. `isUnder` looks for the entity each time that something is drawn, so a picture follows it in a pause too.
- **What.** `visualOfSprite` finds the image of a `Sprite` once, also one that is not there, and `lookAgain` forgets that when files or sheets change. Without an image, a picture is a white one of 3 by 3 pixels.
- **Glow.** Colors are multiplied with their A before they are drawn, so a tint with an A of 0 only adds light. `tinted` does that.
- **The order.** `game.order` takes pictures as an argument, and only `drawScene` and a `View3D` give it any. Below a `DepthSort`, each is a `clump` at its `Position`; the others come after all entities. Their layer then moves them, like an entity.
- **In 3D.** A `Picture` under a 3D entity lies on its plane, between what else is flat there. A `Picture3D` is a `space.Flat` of its own that is turned to the camera, without light and shadow. `space.Camera.Turned` makes its `Along` a rotation there.
- `game.visible` and `game.solid` count pictures, so previews do too. `gametest` has the lists as `Pictures` and `Pictures3D`.

## Particles

`packages/particles` is a system that lists pictures. `Swarm` in `swarm.go` has everything that plays now, and moves it in `AfterUpdate`.

- `playing` is one effect that plays. It has a `bunch` of particles for each `Part`, in the order of the parts, which is the order of the pictures.
- A `particle` has its place, its speed, its age, and numbers from 0 to 1 for how much it has of what the `Part` says. The rest comes from the data, which `prepare` reads once per update for each effect. So a change in the editor counts for those in the air.
- `step` has the exact movement with `Slowdown` and `Gravity` over some time, so the number of updates does not matter.
- `place.go` finds where particles begin: in the scene, or under the closest parent that is `Fixed`, has a `DepthSort` or is 3D. In 2D, `Picture.Position` is where the effect was, and `Offset` how far the particle is from there. So a `DepthSort` sorts the whole effect as one.
- What plays ends with the run of its scene, see `Running.Run`. It gets the player's time, times the speed of the game unless its entity is `Realtime`. `Swarm` has no state for a reload, so that drops all of it.
- `Play` leaves out parts that would never end, and the log says each problem once. `most` is the highest number of particles in a game.
- A `bunch` knows if its `AtOnce` has been, so that of a part which is added while the effect plays comes at once.
- The workbench in `workbench.go` selects a part by its place in the list. `selected` finds that, or the closest one that there is, and selects it, so both panels always agree. The names of handles are not numbers, so it passes over them. `showPart` has a section for each group of fields.
- `gizmos.go` draws the section Start in 2D, with the handles that change it. `step` says how far a particle gets, so the cone ends where the particles do. `gizmos3d.go` does the same in 3D: the outline of the flat cone is on two planes that cross each other in the middle, with two points for the Spread on each, so that one plane always faces the user. The Speed is a `HandleAlong` the cone. `turn` has a `Turn` on each of two planes through the Direction: an upright one, and one square to it. Their angles count from what is level, so that the steps stop at level and straight up; on the second plane of a slope they count from the cone. The plane of the handle is turned by a fixed angle, so that the handle is beside the cone and still says the angle of it. The corner of the box goes in all directions, so it is a `Handle3D`, with the arrows that the editor has for an entity.
- `movement.go` draws the section Movement, with the same code in 2D and in 3D, because a flat place is one with a Z of 0. `Part.after` says where a particle is after some seconds, with the `step` that moves the real ones, and the dots of `Part.path` are at equal times. `Part.planes` has the planes of the cone, one in 2D and two in 3D. The handle for the Gravity is a `HandleAlong` the way that `step` says gravity pulls. Its arrow points away from the start, or it would cover a path that goes straight up.
- `look.go` draws the section Look, also with one code for 2D and 3D. The frame at the end uses `Part.end` and `Part.sizeAt`, which the `Swarm` uses for the size of the particles too. The frames and arrows are on a `script.FacingPlane`, because particles face the camera too. All handles are a `HandleAlongOn` in directions of their own, so that they are apart when both frames are in one place.
- The preview in `preview.go` hands the effect to the `Swarm` of its own small game, which starts it again and again. It uses neither `Show` nor `Spawn`, so nothing starts over when a value changes. `Effect.reach` is what it gives to `Around`: a size that has the parts which cover most of the picture, so a few quick sparks may leave it.

## Overlays

An overlay draws lines over the picture for who makes the game. Everything about them in the engine is in `engine/overlay.go`, and `api.Overlay` and `api.Lines` are what systems and scripts use.

- **Which there are.** `game.listOverlays` lists the engine's own, Areas and Hidden, those of each system with `Overlays`, and one for each script type that is a `script.Overlayer`. It does so again only when the systems or the scripts are others. The editor gets them in `api.Types.Overlays`.
- **Which are wanted** is in `editorlink.Overlays`: the names that are on, and the selected entity. The editor sends the names as `protocol.ShowOverlays`, and `gametest` uses `ShowOverlays`. In a release build, the link has none, so `drawOverlays` returns at once.
- **When.** `askOverlays` collects the lines for a picture, and only if the game has gone on since. Nobody asks for one that is neither on nor for a component of the selected entity.
- **About.** `Lines.About` says what places count from, and returns false for all but the selected entity if the overlay is off. Lines without it are left out then.
- **In 3D,** places in 2D about a 3D entity are on its plane, and `Path3D` and the like are in the 3D world. `overlay.go` puts all of them on the screen itself, so nothing covers them and they are equally thin everywhere. Only the picture of the main camera has lines, not a `View3D`.
- **Nothing changes.** While one draws, `overlays.asking` is on. Everything that changes the game for a script or a system calls `game.changes`, or `Host.changes` in `engine/script`, which panics with `api.OnlyDraws`. A new way to change the game has to call it too. The fields of a script and what a system keeps cannot be guarded.
- **If one fails,** its lines are dropped, the log says so, and it is in `overlays.failed` until the scripts reload.

Previous: [Sheets and tile maps](09-sheets-and-tile-maps.md) | Next: [The 3D world](11-3d.md)
