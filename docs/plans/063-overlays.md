# 063: Overlays

**Status:** signed off on 2026-12-31. It is built after step 2 of [plan 062](062-systems-that-draw.md), because it draws in the same way.

## Goal

While making and testing a game, one can see what players do not: colliders, areas that react to the mouse, what is hidden. Any package can offer such an *overlay*, and the engine and the editor know no package by name.

## The rules

- **Play stays in the game's own window, and the game gets all input.** There is no shortcut in that window: it would take a key from the game.
- **The game draws the overlays itself,** over its picture. So they are the same in its window and in the panel of the editor.
- **They are only in dev builds.** An exported game has none, and pays nothing for them.
- What is switched off costs nothing: nobody asks for its lines.

## In the engine

- A system can list overlays, as it can list sounds and pictures. Each has a name, the components that it is about, and what gives its lines: open or closed paths and circles, in 2D and 3D, with a color.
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
- **What is selected shows its collider in any case,** and one drags it to change its size. That is a gizmo, so a tag on the field asks for it, as for the others.

## Steps

1. Overlays of systems and of the engine, in 2D and 3D, with tests in both modes. `physics2d` offers its colliders.
2. The switches in the editor, and the size of a collider as a gizmo. The owner tries it.
3. Guide: seeing what players do not see, and an overlay in a package of one's own. Architecture, decisions.

## Not now

- Playing inside of the editor's panel.
- Overlays of scripts. A script can ask for them later in the same way.
