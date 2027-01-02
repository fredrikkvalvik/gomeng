# Plan 073: Previews of scripts

Signed off by the owner on 2027-01-02.

## Why

A script that makes something, such as a map, shows nothing until the user presses Play. So nobody sees what they place other things on.

## What the user gets

A script can have a function that only the editor calls. It says what there is to see of the script in the open scene.

```go
func (v *MapView) Preview(p script.ScenePreview) {
	v.draw(p, random.New(p.Seed(), "map"))
}
```

- **It shows in the scene before Play.** With Play it is gone, and the real game takes over.
- **The fields of the script are the input.** It draws again when one of them, the data or the code changes. Otherwise nothing ever changes. While a required field is empty, nothing is drawn.
- **A click on something it made selects the entity with the script.** Nothing of it is saved in the scene.
- **It runs in a copy of the game,** as previews of data do, so the real game never notices. An endless loop is stopped, and the editor shows errors.
- **`p.Seed()` is always 0,** in previews of data too. A script hands it on to what it makes, if that needs luck. `math/rand` has no such seed, so the guide says to use `packages/random`.
- **`ScenePreview` is the part of `Preview` that fits a scene.** `Preview` has all of it, and adds handles, a dark background and more. Code for a `ScenePreview` works in both.

## Not in this plan

Other entities of the scene, as seen from `Preview`. Anything that moves.

## Steps

1. Find out why one change of a preview with many things takes 57 to 86 ms, and make it faster.
2. `Seed`, also for previews of data.
3. Previews of scripts in the scene, in 2D and 3D.
4. Clicks on them, and no preview while the game plays.
5. The map of the guide, the architecture and the decisions.

## How others do it

Unity runs the normal code of a script in the editor with `ExecuteAlways`, and warns that it must guard itself against changing the scene. Unreal has a seeded `RandomStream`, which gives the same numbers each time. Here the editor has a function of its own, and the copy of the game is the guard.

## Outcome

**Steps 2 to 5, 2027-01-02.** Built as planned. It waits for the owner's review.

- The map of the guide was made from the text of the guide in a copy of the project. Its preview and the played game give exactly the same picture, and a click on a place selects the entity with the script.
- Scenes with such scripts need another copy of the scripts, which takes about 0.6 s when the scene opens, and 90 MB. Others need nothing.
- Lights and cameras that a preview makes do not count in the scene.
- It was not clicked through by hand in the editor.

**Step 1, 2027-01-02.** Each change converted all data of the game again, once for the game and once for the preview. Now only the entry that is different is converted. `BenchmarkPreview` measures it, in a dev build on an M1 Max: one change of a map with 225 tiles takes 13 ms instead of 17, and 13 instead of 76 if the game has ten such maps. Messages and `Show3D` were only a small part. It was not measured in the tower defense.
