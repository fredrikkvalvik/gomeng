# 063: Overlays, and handles of one component

**Status:** signed off on 2026-12-31. It is built after step 2 of [plan 062](062-systems-that-draw.md), because it draws in the same way.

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
