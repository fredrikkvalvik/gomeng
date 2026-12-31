# 063: Overlays, and handles of one component

**Status:** signed off on 2026-12-31. All four steps are built, after step 2 of [plan 062](062-systems-that-draw.md). It waits for the owner's review.

## Goal

While making and testing a game, one can see what players do not: colliders, areas that react to the mouse, what is hidden. Any package can offer such an *overlay*, and the engine and the editor know no package by name.

## The rules

- **Play stays in the game's own window, and the game gets all input.** There is no shortcut in that window: it would take a key from the game.
- **The game draws the overlays itself,** over its picture. So they are the same in its window and in the panel of the editor.
- **They are only in dev builds.** An exported game has none, and pays nothing for them.
- What is switched off costs nothing: nobody asks for its lines.

## In the engine

- A system can have a method that lists overlays, as it can list sounds and pictures. Each has a name, the components that it is for, and a function that draws it once for the whole game. An overlay for no component, such as the grid of a path finder, is only in the menu.
- A script can have a method that draws its overlay, once for each entity that has the script. The name of the script is the name of the overlay, and it is for that script.
- Both are optional, as `Update` is, and draw with the same type: open and closed paths and circles, in 2D and 3D, with a color. Places are in the coordinates of the game, and the engine does the rest.
- An overlay only draws. It cannot change the game, so a game does the same with and without it.
- If one fails, the log says so once, it stays off until the code changes, and the game goes on.
- Lines are as thin on any zoom, and lie over everything.
- The engine has two of its own: **Areas**, for what reacts to the mouse, and **Hidden**, for the outlines of entities that are hidden.
- `physics2d` offers **Colliders**: what physics really has, so also tiles, and colliders on children. One can tell a sensor from what is solid.
- They also show while the game does not play, for the scene as it is edited.

## In the editor

- **One switch next to Play, Pause and Stop** turns all chosen overlays on or off.
- **Which ones are chosen** is in the menu **View > Overlays**, with a check mark at each that the game has. **Hide Pictures** is there too: it leaves only the overlays.
- **The header of a component that has an overlay** gets a small switch beside the buttons that are there. It is the same choice as in the menu, so it counts for all of that kind. Choosing one there also turns the switch next to Play on.
- All of them are commands in the registry, so the finder has them too.
- The choices are kept for one person, in `editor.local.toml`.
- **What is selected shows its collider in any case.**

## Handles of one component

An overlay only shows something, and many can be on. A gizmo changes something, and two in one place are in each other's way. So one component of the selected entity has its gizmos at a time.

- When an entity is selected, that is its transform: move, turn and scale, as now.
- A click on the header of another component, or on one of its fields, gives them to that one. A click on the transform, or Esc, gives them back.
- It is the same for components of the engine, of packages, and scripts. What they have comes from the tags on their fields.
- A size is changed with the same handles everywhere, so the size of a collider looks and works like that of a sprite. The rule that now picks one of several sizes goes away.
- The other components still show the outlines of their gizmos, faintly, and those cannot be dragged.
- The header of the component is marked so that one sees it when looking for it, and not otherwise: a quiet tint, in the colors that the editor has.
- Undo, and changing the scene or the scripts, keep the component if it is still there.

## Steps

1. Overlays of systems, of scripts and of the engine, in 2D and 3D, with tests in both modes. `physics2d` offers its colliders.
2. The switches in the editor.
3. Handles of one component, and the size of a collider. The owner tries steps 2 and 3.
4. Guide: seeing what players do not see, an overlay in a package of one's own, and the chapter on gizmos. Architecture, decisions.

## Not now

- Gizmos that a component draws and handles with code of its own. Tags on fields come first.
- Playing inside of the editor's panel.

## How to try it

`mise run editor bird`

**Overlays**

1. Select **Bird**. A green circle shows its collider, although no overlay is on.
2. On the right, in the header **physics2d.Collider**, click the button with the dashed square. The ground has a green line now too, and the button **Overlays**, at the top next to **Stop**, is on.
3. Click **Play** and press Space to fly. The window of the game has the lines as well: green for the pipes, and yellow for the gap between them, which is a sensor.
4. While it plays, click **Overlays** in the editor to turn the lines off and on.
5. Choose **View > Overlays > Hide Pictures**. Only the lines are left. Choose it again.
6. Click **Stop**, close the editor and open it again. What you chose is still on.

**Handles**

1. Select **Bird**. **Transform** has the quiet tint, and the image has the handles for its scale and the one to turn it.
2. Click the header **physics2d.Collider**. The tint is there now, the collider has the handles, and those of the transform are gone. Drag a corner, then the dot in the middle, which is the **Offset**.
3. Press Cmd+Z twice. The collider keeps the handles.
4. Press Escape. The transform has them again.
5. Click into a field of the collider. It has them once more.
6. Click its header again. It folds.

[The guide](../guide.md#seeing-what-players-do-not-see) has an overlay of a script and one of a package.

## Outcome

All steps are built. What differs from the plan, or was open in it:

- **Overlays of the selected entity show in the editor even when they are off,** and not only colliders: all that are for one of its components. The game's window has only what is switched on.
- **`Lines.About`** is new. An overlay says with it which entity the next lines are about. Places then count from where the `Position` of that entity does, and the engine can leave out everything but the selected entity.
- **The code is in release builds too, but nothing there can turn an overlay on.** That costs one comparison for each picture. A build without it would need a second version of the engine's drawing.
- **An overlay can still change the fields of its own script,** and what other systems keep. Changes to entities, sound and the like stop it.
- **A `View3D` and the preview of an entry have no overlays.**
- **When nothing is chosen, the button Overlays is grey.** Turning on Hide Pictures also turns it on.
- **A click that gives a component the handles does not fold it.** The next one does.
- **A `Panel`, a `Button`, an `Area` and a `Shape` first show the handles of the transform,** and those of their `Size` after a click on their header. Before, they had those of the size at once.
- **The circle of a collider has handles for both directions,** but goes by the first number alone.
- **While the game plays,** the transform and the sizes of the engine's components have no handles, as before.
- **The dot of a collider's `Offset` is now right on an entity that is turned or scaled.** It was not, because a collider turns and grows with its entity, and other gizmos do not.
- `gizmo:"size"` and `around` are tags for everybody, so scripts and data can use them too.

What it costs, on an Apple M1 Max, with 500 colliders:

| | Off | On |
|---|---|---|
| Collecting the lines, for each picture while the game goes on | 0 | 0.55 ms |
| Drawing them at 1920 by 1080 | 0.0005 ms | 0.78 ms |

One update of that game takes 0.50 ms without any overlay.

Not tried: the editor in a real window, so nobody has seen the tint, the faint gizmos and the switches yet, and Windows and Linux. The lines were judged in pictures of games, in 2D and 3D.

**Review, 2026-12-31:** the owner tried it with `bird` and is happy with it, most of all with turning an overlay on or off for a kind of component.
