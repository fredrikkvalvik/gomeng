# Plan 048: Editors of a game's own

**Goal:** a game, or a Go package that it imports, can make its own editor for a type of data or a script. It looks and works like the rest of Gomeng's editor, with undo, and whoever imports the package has it.

The idea is the owner's: an editor is a preview scene with some tools. A fresh agent wrote five tools in a copy of the project (scatter trees, generate a map, waves, a dialogue, a level) and used them from a package of its own in two games. They gave the same results in dev and release builds. No window was tried.

## The words

- **Editor:** all that one sees for a type: its fields, its preview and its tools.
- **Preview:** its small scene (plan 045).
- **Tool:** one way of working in it. One is active at a time.
- **Control:** a row in the panel, such as a slider.
- **Handle:** a place to drag.

## In a game or a package

```go
script.RegisterPreview(showShot) // func(p script.Preview, shot script.Ref[Shot])
script.RegisterTool("Points", movePoints)
script.RegisterTool("Plant", func(t *script.Tool, f *Forest) {
	size := t.Slider("Size", 3, 1, 20)
	if stroke, ok := t.Brush(size); ok {
		for _, at := range stroke {
			t.Spawn(f.Tree, at)
		}
	}
})
```

1. **The type ties it together.** Previews and tools are registered one by one, and the editor shows those for the same type. So a small editor is one function, and a package can add a tool to an editor that another has made.
2. **A tool is a function** that is called when something is selected and for each thing that the user does. It is called once to act and once more to say what it looks like now. It gets a copy of the value, and the editor stores what is different.
3. **A tool can change** its own value, other entries of data, and entities under the selected one: place, move and remove them. So a level or a map is a script on an entity, and what a tool places is seen at once, also while the game is paused.
4. **Controls:** `Field` (the inspector's own row), `Slider`, `Switch`, `Choice`, `Button`, `Text`, and `Group`, for the rows of a list. Two with the same name in a group are an error.
5. **In the scene and in previews:** `Handle` and `Brush`. A tool for a script works in the scene, and one for data in its preview. `Brush` works in 2D and in 3D, and the editor draws its circle.
6. **One gesture is one step to undo,** whatever it changed. Escape puts all back.

7. **A tool can also be for the type of a field,** and then comes with every entry and script that has such a field. That is how a package brings a type with its own editor, such as a trajectory.
8. **A tool can draw lines and dots** in the scene or the preview, such as the way of a shot.

## Mistakes

9. A tool that panics shows the error in its panel. An endless loop is stopped after about half a second. One that waits forever stops the game, and the editor then offers to restart it.
10. If a part of a step is refused, nothing of it is done. Today the other parts can stay, so this is solved first.
11. Two packages with a script or tool of the same name stop the game at the start, with both packages in the message.
12. Tools never run in a release. Their code stays in it, which is some kilobytes.

## Steps, each useful alone

- Steps with several edits happen whole or not at all.
- Tools with controls, for data and scripts. Test: a map from a seed.
- Handles, brush and placing entities, in the scene and in previews. Test: a tree brush in a Go module of its own, used by a 2D and a 3D game.
- The trajectory editor becomes a package, `packages/trajectory`, with its type, its maths and its tools, made with nothing but what every game can use. All that knows of trajectories goes out of the engine and the editor. `defense` imports the package.
- A chapter in the guide: make a tool, then share it.

## Not included

- **Files in packages** (images, templates): a plan of its own right after this. A shared tool that uses templates of the game works without it.
- Timelines, graphs, tools for several selected things, and turning the editors for curves, sheets and tiles into these.

## How you verify

1. Paint trees on an island in `ferry`. Undo takes one stroke.
2. Change the tool's code while the editor is open, and see it change.
3. Import the package in another game, and have the same tool there.
4. Search the engine and the editor for "trajectory", and find nothing. The one in `defense` works as before.

**Changed by the owner after sign-off:** the trajectory editor of plan 046 was built into the engine. It is a tool for some games and belongs in a package. Making it one is also the test of this plan: if it cannot be as good there, the tools are not good enough.

## Outcome

Built as planned. `git grep -i trajector` finds nothing in `engine`, `editor` and `protocol`.

**Added to the plan,** because the trajectories needed it and other tools will: `Menu`, which does something once, where a `Choice` remembers; handles on a plane, in 2D and 3D, that can be selected and deleted; a double click on a line; and `data.Short`, so that a tool does not write what a value starts with.

**Different from the plan:**

- One that waits forever is stopped after two seconds, and the game goes on. So nothing has to be restarted.
- When two packages have a script or data of the same name, the message has both. For two tools with the same name for one type, it names the type and its package, but not the package of the second tool: the engine cannot find that out in a release.
- While the game plays, the handles and the brush are hidden.
- Handles of the entity itself make room for a brush.

**The trajectory editor as a package** looks and works like before, with these differences:

- It opens with the button **Way**, where it used to be always there. It stays open when another entry is selected.
- Its icons are buttons with words, and the selected point also shows its place as numbers.
- After choosing a ready-made shape, a point can stay selected.
- The ends of the pace can be moved away from 0 and 1. The tool then says so, and the shot jumps there. A tool cannot limit what the field for a curve takes.
- The calculation is interpreted in a dev build now. It was rewritten for that: at first, 300 shots took 123 ms, and now 10.5 ms.

**Measured** on an M1 Max: one place on a bent way takes 0.4 µs compiled. For 300 shots that read their entry and ask for place and direction, an update takes 17.6 ms in a dev build. 300 straight ones ask for their place in 1.9 ms.

**Tried in the real editor:** the cannon of `defense`, with a dragged point, a ready-made shape and undo; a tool for towers, whose code was changed while it was open; and the brush of one package in `ferry`, in 3D, and in `climb`, in 2D. The last one showed that the brush and the lines were far too small in 2D games with units, which is repaired. **By tests only:** adding a point with a double click, deleting one, handles in 3D previews, a package from another Go module, and tools that fail, loop or wait. **Not tried:** a trajectory in a 3D game.
