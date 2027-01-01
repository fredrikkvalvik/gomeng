# Physics

`packages/physics2d` calculates with `box2d-go`, a port of Box2D to Go. None of its types are in the API, and numbers from scripts are checked first, because it panics if they are not finite.

- **The components are the truth.** `World.AfterScripts` runs `sync`, which tells Box2D what scripts have changed in positions and bodies. After the step, `writeBack` changes positions and bodies to where things are now. So a scene and a reload need nothing from Box2D.
- **A `thing` is a body in Box2D:** an entity with a `Body`, or one with only a `Collider` or `Tiles`. A `part` is a shape of it. `frame.go` turns places under moved, turned and scaled parents into those in the world. A circle stays one, also if it is stretched.
- **A steered body** travels to where scripts have put it, so it pushes what is in the way. Further than a meter in one update, or turned by more than 90 degrees, it jumps there.
- **Two fixed or steered things** never touch in Box2D. So steered bodies have a second shape, a sensor, that finds those.
- **`contact.go`** makes meetings of entities from the touching shapes, and compares them with those of the last update for `Touched` and `Parted`. These have an `EntityRef`, like the messages of the engine, because the other can be gone when they arrive. Things and meetings are known by a `who`, which is an entity and the `Run` of its scene: when a scene starts over, its entities have touched nothing yet.
- **`Walk`** casts the shapes of the body itself, first sideways and then up or down. It rides along on what is steered, because that has moved since its script asked.
- **`Through`** is a number, and what has the same one does not meet. It is the negative `GroupIndex` in the filter of Box2D. `passes` says the same where the package looks for itself.
- **Tile maps** become outlines of the solid areas, so nothing gets stuck between two tiles. They are made again when `Map.Version` changes.
- **`SaveState`** has only what the components do not: changed gravity, what touched, and what stood on something. The gravity has the one of the `Settings` with it: if that is another one after a reload, it counts. Entities are in there with their IDs and runs.
- 500 bodies take 0.5 ms for an update at rest, and 0.8 ms while they tumble (`BenchmarkUpdate`).

Previous: [The 3D world](11-3d.md) | Next: [Sound](13-sound.md)
