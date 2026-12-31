# Plan 067: Choosing a component

Signed off by the owner on 2026-12-31.

## Why

**Add component** opens a long list of names in the order of the alphabet. It mixes 2D, 3D and the interface, and says nothing about what a component is for. Only who knows them all can use it.

## What the user gets

- **A dialog.** **Add component** opens one like that for files: a search, a filter, and icons with names. The components are in groups with headings. Enter adds the first that was found, or the highlighted one.
- **Groups.** A component of a package is in the group with the name of the package, such as `physics2d`. Those of the engine are in 2D, 3D, Interface and General. The scripts of the game are in Scripts, with **New Script…**.
- **What each is for.** The doc comment of a component or a script is its tooltip, in the dialog and over its name in the inspector. The dialog also shows the comment of the highlighted one in a line at the bottom, for who uses the keys.
- **Search** looks in names, groups and comments, so "mouse" finds `Area`. What matches by its name comes first.
- **It follows the game.** A new script, component or package appears when the game has loaded it, also while the dialog is open. A filter whose group is gone shows everything.

## How

- The lists that a game already sends, `api.Types.Components` and the names of the scripts, stay the only source. The editor names no component of a package, and no package.
- The group of a component of the engine is said where `scene.EngineTypes` adds it. That of a component of a package comes from its name. Both are asked in one place, so that it can change later.
- `project.ReadComments` also reads the comments of types. It has to find those of the engine, of packages and of scripts.
- The dialog shares what it can with `assetPicker` and `fileBrowser`, and looks the same.
- Each component of the engine has an icon in the editor. Those of packages share one, and so do scripts. A package cannot bring icons yet.

## Steps

1. Comments of types, and tooltips over the names of components in the inspector. All comments of components are read, and those that do not say what it is for are written again.
2. Groups, and the dialog in place of the menu.
3. The guide, architecture and decisions.

## Not in this plan

Icons from packages, favorites, and what was used last.

## Try it

1. Select an entity and click **Add component**. Search for "mouse", and press Enter: it has an `Area`.
2. Choose the group 3D in the filter. Go through it with the arrow keys, and read the line at the bottom.
3. Hold the pointer over the name of a component in the inspector.
4. Add a script while the game runs in the editor, and find it in the dialog.
5. Open a game that uses `physics2d`. Its components are in a group of their own.
