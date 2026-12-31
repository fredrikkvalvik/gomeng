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

## Outcome

**All three steps, 2026-12-31.** Built as planned. It waits for the owner's review.

- A component or a script without fields said nothing about its type in Go, so its comment could not be found. `api.ComponentType` and `api.ScriptType` have a field `In` for that, as a `FieldShape` has. The protocol is version 51.
- What a search finds has no headings, or the best could not come first. The group is on the card instead. After names come components whose first sentence has the words, because that sentence says what they are for.
- The arrow keys work while the focus is in the search. Without a search nothing is highlighted at first, so Enter adds nothing by accident.
- The name over the transform has a tooltip too.
- The dialog is 512 wide, as those for files and pictures are. They all ask for 640, but FluidUI has that limit. So four components fit next to each other, and the bottom shows only the first sentence of a comment, on up to two lines. The tooltip shows all of it.

**Icons for packages, 2026-12-31.** Asked for by the owner after the first version. All components of packages had the same icon, and a game could not choose one.

- `script.RegisterComponent` takes options, and `script.WithIcon` is the first. The icons are variables of the new package `engine/icon`, so a name that does not exist does not compile.
- The icons of the engine's components have moved from the editor to the catalogue, where the components are added.
- The protocol is version 52.

**Groups in the inspector, 2026-12-31.** Asked for by the owner: a name such as `DepthSort` says little without `2D`. The inspector shows `2D.DepthSort`, in the form that components of packages have. Files and code keep the short name.
