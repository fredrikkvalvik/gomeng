# Status

**Now:** milestone 7. The four proof games were built and merged, and `defense` is still there, see [plan 015](plans/015-proof-games.md). [Plan 016](plans/016-units-groups-and-packages.md) builds the first part of [what they were missing](plans/015-findings/README.md): units, input before updates, groups, tests in a game's own folder, and the package `collision`. It is built and waits for the owner's review.

[Plan 017](plans/017-menus-with-the-keyboard.md) adds windows that take the input, and menus with the keyboard. It is built too, and waits for the owner's review.

[Plan 018](plans/018-bars-cameras-and-small-gaps.md) lets scripts size panels, change the music, see what the camera shows, convert positions and cancel timers, and adds the package `camera`. It is built as well, and waits for the owner's review.

[Plan 019](plans/019-an-open-api.md) opens the API to scripts: any component, the family of an entity, and the raw mouse. It came from a [comparison with other engines](reports/engine-comparison.md), and waits for the owner's review too.

[Plan 020](plans/020-sound.md) gives scripts sounds that they can change, loop, group and fade. It waits for the owner's review as well.

[Plan 021](plans/021-data-for-games.md) lets games keep things such as cards and enemies in data files. It waits for the owner's review.

[Plan 022](plans/022-table-and-form.md) shows that data in the editor, as tables and forms. It is built and waits for the owner's review.

[Plan 023](plans/023-sprite-sheets.md) gives sprites sheets with named animations, and an editor for them. It waits for the owner's review as well.

[Plan 024](plans/024-working-with-references.md) lets the editor show, follow, copy and rename what entries refer to, and moves the tables of `swarm` into data. It waits for the owner's review too.

[Plan 025](plans/025-blocks.md) adds blocks: lists of things whose kind decides their fields, such as the effects of a card. The owner has tried it, and it works.

[Plan 026](plans/026-previews.md) adds previews: a picture of an entry next to its values, drawn by the game. The owner has tried it, and likes it.

[Plan 027](plans/027-smooth-images.md) draws detailed pictures smoothly. The owner has tried it, and wanted control over each part of a look, and better art in the example.

[Plan 028](plans/028-looks-from-separate-choices.md) replaces `PixelArt` by separate choices, and pixel art now moves smoothly. It is built and waits for the owner's review.

[Plan 029](plans/029-tile-maps-with-sheets.md) gives tile maps sheets, with animated and tall tiles, and sorts by depth. The owner has tried it, and likes it.

[Plan 030](plans/030-isometric.md) adds slanted views, such as isometric. The owner has seen the scene, and likes it.

[Plan 031](plans/031-gizmos.md) adds handles to drag in the scene. The owner tried it in `mover`, and three tags that were in the wrong place are gone. The rest of the review is still open.

[Plan 032](plans/032-gizmos-for-data.md) adds the same handles for data, in the preview. It is built and waits for the owner's review. Together with it, scenes are shown without `.toml`, and the list of entities can be searched.

[Plan 033](plans/033-releases.md) is the first part of milestone 8. It turns a game into one file for Linux and one for Windows. It is built and waits for the owner's review, above all on a real Windows computer: exported games have only been tried in a Linux container and on a Mac.

[Plan 034](plans/034-new-projects.md) is the second part: **New Project…** in the editor, `gomeng new`, and a chapter in the guide about a first game. It is built and waits for the owner's review. The engine is in the private repository `github.com/fredrikkvalvik/gomeng`, and new games get it from there. `gomeng new --example` came later: the new game is a copy of an example. It is built and waits for the owner's review too.

[Plan 035](plans/035-raylib.md) replaces Ebitengine with raylib. It is built and waits for the owner's review, above all on Windows, where it has never run. 

[Plan 036](plans/036-3d-beside-2d.md) adds 3D beside 2D, and `ferry`, a small game with both. It is built and waits for the owner's review.

After the port, on 29 December 2026, four agents clicked through everything: data, 2D scenes, 3D with new projects, and the games. What they found is fixed, or below under "Known problems and limits".

**From the owner's first try of 3D in the editor** (2026-12-29): looking around and selecting work. Placing things does not: a rock in `ferry` can only be moved by typing coordinates, and choosing a model means knowing its path. Both are the core of [plan 038](plans/038-choosing-files-and-placing-things.md), which is built: a browser for files, dragging them into the scene, handles in 3D, and snapping. Templates placed in a scene stay linked to the template since [plan 039](plans/039-linked-templates.md). Panels that can be resized and hidden are wanted too, and can wait for the overhaul of the editor's UI.

The owner has tried [plan 038](plans/038-choosing-files-and-placing-things.md) and likes it. After it, they asked for a button that opens scripts in their own code editor. It is built, and waits for their review.

**Next:** the owner asked for better camera controls in the editor. [Plan 037](plans/037-looking-around.md) adds zooming and moving, the same way in 2D, in 3D and in the sheet editor. It is built, and the owner likes it. [Plan 040](plans/040-finding-your-way.md), the first part of the overhaul of the editor, is built, and the owner likes it: the project list, panels that show any view, and going to anything with Cmd+P. [Plan 041](plans/041-testing-the-editor.md), a library for testing the editor, is built, and the tests of what a user does have moved to it. It waits for the owner's review. [Plan 039](plans/039-linked-templates.md), linked templates, is built, and the owner likes it. After 037 come, in plans still to be written, previews of 3D and lamps, and shaders and effects of a game's own. After milestone 8, the owner starts a game of their own, which decides the order of the rest. Editing data inside data is not planned; see the decisions.

[Plan 042](plans/042-maths-for-scripts.md) gives scripts vectors, angles and random numbers that can be saved. It is built and waits for the owner's review.

[Plan 043](plans/043-actions.md) lets scripts ask for actions such as "jump", with the keys for them in a table. It waits for the owner's review too.

[Plan 044](plans/044-curves.md) adds curves that are drawn in the inspector, and a picker for templates. It is built and waits for the owner's review. It is the first of three plans that lead to the owner's tool for projectiles.

[Plan 045](plans/045-previews-are-small-scenes.md) makes a preview a small scene, in which one looks around as in any other, in 2D and 3D. It is built and waits for the owner's review. [Plan 046](plans/046-trajectories.md) adds trajectories, which are drawn in the preview. The owner has tried it and likes it. Since plan 048 it is a package.

[Plan 047](plans/047-thumbnails.md) gives models and templates small pictures wherever one chooses them. It is built and waits for the owner's review.

[Plan 048](plans/048-editors-of-a-games-own.md) lets a game, or a package that it imports, add tools to the editor: panels, handles, lines and brushes. The trajectories are the first package with one. It is built and waits for the owner's review.

[Plan 049](plans/049-files-have-types.md) gives files types, such as `script.SoundFile`, in place of tags. It is built and waits for the owner's review.

[Plan 050](plans/050-workbenches.md) opens an entry of data in a window of its own, and makes the main window from the same type. It is built and waits for the owner's review. Its Outcome lists what of the main window does not fit that type, for plan 051, in which games register workbenches.

[Plan 051](plans/051-a-games-own-workbenches.md) lets a game make a workbench for its data, with a surface and panels of its own. `defense` has one in which a whole tower is designed and tried. It is built and waits for the owner's review.

[Plan 052](plans/052-working-on-the-surface.md) adds modes, actions, a selection and free drawing to workbenches, and a surface that follows its value. It is built and waits for the owner's review. Trying it by hand on Linux and Windows is still to do.

[Plan 053](plans/053-one-language.md) gives every word one meaning, lets the inspector change lists of structs in data and scripts, and starts the guide with the words. It came from two reviews of the whole project. It is built and waits for the owner's review.

[Plan 054](plans/054-the-command-gomeng.md) makes `gomeng` one installed program, with the editor in it, for everything one does with a game. It also gives the settings one set of rules, and each user a file for all games. The engine and the editor are one Go module now. It is built and waits for the owner's review. It has not run on Windows.

After it, the owner asked for a quick way to begin a script. `gomeng generate script` makes the file, also in a package of its own below `scripts`. In the editor, Add component has New Script…, which also adds the script to the entity and opens the file. It has no plan of its own, and waits for the owner's review.

[Plan 055](plans/055-one-place-for-commands.md) registers everything one can do to a thing once, for menus, shortcuts, buttons and Go to Anything. There, shortcuts work on the highlighted row, and Tab lists all commands for it. Entities can be renamed in the list. It is built and waits for the owner's review. It has been tried only by tests, not by hand in a window.

[Plan 056](plans/056-systems.md) lets Go packages bring components and systems. The first is `physics2d`, and the new example `bird` shows it. It is built and waits for the owner's review.

[Plan 057](plans/057-references.md) takes all names of data out of code. It is built and waits for the owner's review. During it, nine examples were removed, among them three of the four proof games: `cards`, `climb`, `crowd`, `family`, `looks`, `quest`, `swarm`, `waves` and `worldmap`. The plans above still name them, and git has them up to commit `f3f99e5`. `mover`, `bird`, `ferry` and `defense` are left. New ones, with a better mix of 2D and 3D, come after this plan.

The owner then asked for one way to choose everything that a field refers to: entries, scenes, templates and files. Such a field is a button that opens a dialog with pictures and a search, in the inspector, in tables and in tools. No path is typed any more. **Clear**, in the menu of a right click on a field, takes its value away. It has no plan of its own, was tried in a window on macOS, and waits for the owner's review.

[Plan 059](plans/059-a-small-context.md) moves sound, input, the view and storing to packages, and makes every method of a system optional. The context of a script has 17 methods left. It is built and waits for the owner's review. Nobody has listened to it yet: the tests only look at what should be heard.

[Plan 061](plans/061-packages-bring-everything.md) lets a package with a system bring data, tools, previews and a workbench too, also in dev builds. It is built and waits for the owner's review.

[Plan 062](plans/062-systems-that-draw.md) lets a system draw, and makes particles with it, in 2D and 3D. All of it is built. The owner has tried explosions in both. The owner found the workbench for effects very hard to understand, so [plan 065](plans/065-shaping-an-effect.md) made it again. How fast particles are drawn has been measured on one fast computer, and not on one with a weak graphics card.

[Plan 063](plans/063-overlays.md) shows what players do not see, such as colliders, over the game, and gives the handles to one component at a time. The owner has tried it and is happy with it.

[Plan 064](plans/064-colors-and-choices.md) gives colors a swatch and a picker, and menus to the fields that only take some words. The owner has seen both in pictures of the editor and likes them.

[Plan 065](plans/065-shaping-an-effect.md) makes the workbench of particles easier to understand, mostly with what every workbench gets: sections that have their own gizmos, sliders, a dark background and names in words. Its first step is built, with the gizmos of the section Start in 2D and in 3D, and the owner likes it a lot. The gizmos of Look and Movement are built too, and the owner approved them. The rest is on hold: the buttons on rows, images of packages and the menu **Add**. Next, the owner builds a small game, and a workbench for a tower of a tower defense tests if what was made for particles is general. That workbench needs a plan first.

[Plan 067](plans/067-choosing-a-component.md) replaces the menu **Add component** with a dialog that has groups, icons, a search and the comments of the code. It is built and merged. Packages give their components icons with `script.WithIcon`. The workbench of a tower is on hold until the owner starts on the game that will use it. Until then the owner tests and builds, and what they find comes next.

[Plan 068](plans/068-typed-values.md) gives values types of their own, so that the compiler finds mistakes. The owner approved the trial. The ID of an entity, the name of a component, the name of a field, the path to a value, the paths of files, the tables and keys of data, what a reference points to, the names of scripts, scenes and templates, the controls and marks of tools, keys, colors, the IDs of elements in the editor's window and the names of handles, spots and rows now have their types everywhere in the engine and the editor. The checker finds literals and conversions in every file, and plain strings in all but the 200 of a list that only gets shorter. Most of what is left there is text for people, which stays a `string`, so the list does not have to become empty. The plan is done, apart from numbers and units, which get a plan of their own.

[Plan 069](plans/069-the-structure-of-the-editor.md) improves the structure of the editor: duplicates go, every search works in the same way, and `editor/session` is split into packages, if the first of them shows that this pays off. The search is the only part that the user can see.

[Plan 070](plans/070-settings-that-features-declare.md) lets each feature of the editor declare its own settings, with one list of them all. It is built and waits for the review of the owner.

[Plan 071](plans/071-features-that-add-themselves.md) lets each feature of the editor add its own panels, commands and listeners to a window. The log, the steps of snapping, the overlays, the export, the dialog for a new project and the way to write a color do so. The plan says which parts stay where they are, and why. It is built and waits for the review of the owner.

[Plan 072](plans/072-meshes-from-code.md) lets scripts make 3D shapes of their own, such as the ground of a map. It is built and waits for the owner's review.

[Plan 073](plans/073-previews-of-scripts.md) lets a script show in the scene what it will make, before the game is played, and makes changes in previews faster. It is built and waits for the owner's review.

[Plan 066](plans/066-a-light-editor.md) makes the editor use less of the computer, with a target for each situation. The tests that count and `mise run profile` are built, and the first leads are followed. With Wails 3.2.0, only `effect` is over its target: 45 % instead of 30 %. Next: go to Wails 3.3.0 when it is released, in `go.mod` and `mise.toml`, and run `mise run icons`. It brings the change that `effect` needs. Then run the profile and `mise run check:full`, and look at `idle`: on the nightly version of 2026-12-31, one of four runs drew 30 frames in a second. `mise run profile` has not measured the editor on Linux, and does not work on Windows.

While a game loads, the middle of the scene shows what the editor is doing and for how long, and what went wrong if that fails. The project lists the scenes meanwhile, and a click on one leads back from a table. It has no plan of its own. It is built and waits for the owner's review.

Resting the mouse on the name of a field shows what it means, from its comment in the Go code. It has no plan of its own. It is built, has only been tried in tests without a window, and waits for the owner's review.

Milestone 6, genre features, had five parts with a plan each:

1. Scripts control the scene: create and remove entities, talk to each other, switch scenes. Done, see [plan 010](plans/010-scripts-control-the-scene.md).
2. See and touch: text, a camera, draw order, and clicking, hovering and dragging in the game. Done, see [plan 011](plans/011-see-and-touch.md).
3. Pixel art and in-game UI: buttons, panels and menus. Done, see [plan 012](plans/012-pixel-art-and-ui.md).
4. Time and sound: timers, animations, game speed and pause, sound effects and music. Done, see [plan 013](plans/013-time-and-sound.md).
5. Maps and saving: a grid, pathfinding, animated sprites and save games. Done, see [plan 014](plans/014-maps-and-saving.md).

**Known limits of slanted views** (plan 030):

- Nothing has a height. Hills, stairs and floors above each other could come as a third step of a `Projection`.
- With uneven steps, some places are sorted slightly wrong.
- The arrow keys of the editor move by a pixel on the picture, which gives uneven positions on the grid.
- A camera can see past the corners of the map.

**Known limits of 3D** (plan 036):

- While the game plays, the editor's window can get so narrow that the three numbers of a place cannot be read.
- There is one sun, and no lamps. Shadows reach as far as the `Reach` of the `Light`.
- Planes that can be seen through and cut each other may be drawn in the wrong order where they cross.
- Models do not blend between shapes (morph targets), and an `Animation` is typed, not chosen from a menu.
- There is no 3D physics. `ferry` calculates with circles on the ground.
- A `View3D` in the world of another `View3D` stays empty.
- The 3D world takes light and shadow for each pixel, which has only been measured on an M1 Max.

**Known limits of tools** (plan 048):

- 300 shots in the air that each read their trajectory take 17.6 ms in a dev build, which is a whole update. In a release it is well under 1 ms.
- A tool cannot limit what the editor's own field for a curve takes. So the one for trajectories says when a pace does not end with 1, and cannot prevent it.
- What a tool moves below its entity during the drag of a handle shows only when the handle is let go.
- A package cannot bring its own images and templates.
- The plain workbench of an entry, and the middle of one without a preview, show the inspector without its title.

**Wanted later in the scene panel:** an axis widget to look from the side or above, and views in 3D without perspective. For gizmos: paths and directions, once a game has such a field, and gizmos that a game draws itself. For tile maps: filling an area, and borders that choose their tiles.

**Wanted later: data types and custom tools in the editor.** The owner's idea. Plans 021 to 026 build levels 1 and 2. Level 3 is not signed off. Most games have sets of things to design, such as cards, enemies, weapons and items. The owner wants to edit them in the editor, structured in one way, without building a tool for each game. A game goes only as far as it needs:

1. **Data type.** The game defines a Go struct, such as `Enemy`. The editor lists all of them and makes a form, with undo and saving. Scripts ask for one by name, such as "ogre".
2. **Preview, optional.** The game says which template shows the data. It renders that off screen, with the same code as when playing, and the editor shows the picture next to the form.
3. **A tool of the game's own.** When the game attaches to the editor, it describes some UI and the logic behind it. The editor draws the UI, and the logic runs in the game, interpreted. Release builds leave all of this out.

Levels 1 and 2 are planned together. Level 3 waits until a game needs it, but the first two must not block it.

- The game describes UI and never uses FluidUI directly. The controls stay few: lists, numbers, text, pictures, buttons, preview.
- Undo and saving belong to the editor. Tools ask for changes and do not write files.
- The editor must still work when the game does not compile.

What the code said about it, at plan 019. Plan 021 has built the files and moved the tables of `defense`, and plan 022 has built the tables, the form and undo:

- *The form.* The fields of the inspector (`editor/ui/inspector.go`) can be reused for numbers, text, switches, vectors and lists of words. Since plan 053 that includes structs inside structs and lists of structs, at any depth.
- *The preview.* Plan 026 runs a second game inside the running one.
- *Without a game,* the editor does not know the struct. It has only what is in the files.
- *The need is real.* Three of the first examples kept about ten such tables in Go.

**Wanted later: ideas from a side discussion.** The owner's ideas, not signed off. Each part needs a plan of its own, reviewed by a new agent, before any code. Gizmos, new projects and release builds have a place in the order above; the others wait until a game needs them. Plan 031 has built the gizmos for scenes.

*Release builds (milestone 8).* The owner prefers one binary with all assets and data in it, with Go's `embed`. The engine then reads the files of a game through `fs.FS`: the folder in dev builds and in the editor, the embedded files in release builds. Saved games stay outside of the binary.

*Gizmos in the scene panel.*

- The editor has a small, fixed set: handles to rotate and scale, a radius, a point or path, a box, and a direction. Those to rotate and scale work on any entity.
- A field asks for one with a tag, so its type stays plain: `Range float64` with the tag `gizmo:"radius"`.
- The rule: a type when it changes what a value is or can do, such as `Ref`, `Choices` or a curve. A tag when it only changes how the editor shows it.
- The engine warns about unknown tags, and about tags on the wrong kind of field.
- A drag is one edit, so one undo takes it back.
- Tried already: struct tags come through Yaegi, on the fields of scripts, of data, and of structs inside data.
- To solve in the plan: many ranges are in data, such as those of the towers in `defense`. An entry of data has no place in the scene, so its gizmo can only be in the preview.

*Curves, then particles.* After the gizmos, in this order.

- A type for curves that is data, with an editor in the form and a preview that loops. Scripts can use a curve where they use `EaseOut` now.
- Particles whose effects are entries of data, designed with the form, curves and previews.

*Editor plugins.* This is level 3 of the custom tools above.

- A plugin is Go code in the game and runs there. It describes its UI and asks for changes over the socket. The editor draws the UI and makes the changes, so undo and saving work.
- Custom actions come first: functions that a game registers, shown as buttons or in a menu. Panels come when a game needs them.

*Graph view.*

- A third view of data next to the table and the form, with entries as boxes and references as arrows. It is for dialogue, the steps of quests, trees of upgrades and the behaviour of enemies.
- It edits plain data. No Go code is made from graphs.
- The first step is to have the talks of a game as data, and to see if tables and forms are enough.

**Wanted later: ideas from a second side discussion** (2026-12-28). The owner's ideas, not signed off. Each part needs its own research, plan and review before any code. "Today" is what the code had when this was written.

*Worth adding early,* because it is harder later or saves time every day:

- **Controllers and keys that players can change.** Today: scripts and the component `Menu` ask for actions, and a table has the keys for each, see [plan 043](plans/043-actions.md). It also says how the rest fits in. There are no controllers, and only the table can change keys.
- **Saved games that survive updates.** A way to convert old saves. Today: a game stores values of its own types with `packages/saves`. New fields keep the value they had, and fields that are gone are left out. Nothing converts a value whose meaning has changed.
- **A debug view in the running game:** the time of a frame, the number of entities, and the shapes of collisions. The owner would rather have this, as UI of the engine inside the game, than a dev mode that game builds have by default. Today: nothing. Colliders are in the package `physics2d`, so the engine does not know their shapes.

*Working with AI tools,* in or right after milestone 8:

- No MCP server.
- Possible instead: plain commands that draw a scene to a PNG, send input to a game, read its state and log, and check a project for mistakes. Today: `engine/gametest` does the first three, but only from a Go test in the game's folder. The checks of data, tags and components exist, but only as warnings while a game or the editor runs.
- A short guide for AI tools in each new project.

*Plugins wait.* Systems of a game can already be shared as Go packages. Panels and tools of a game's own in the editor wait until the owner's game shows what is missing. The likely way is the one under "Editor plugins" above: the scripts describe the tool, and the editor shows it.

*Clearer what is running* (small, can come soon). It should be obvious when a build of the game is running, and when we are in dev mode.

- Ideas: a coloured border and a label while playing, and the kind of build in the title of the game's window.
- Today: the line at the bottom of the editor says "Playing" or "Paused". The title of the game's window is only the name of the game, in both kinds of builds.
- The owner's answer: game builds may not need a dev mode by default. See the debug view above. Whether playing in the editor still needs a border or a label is open.

*Overhaul of the editor's UI* (large, suggested after milestone 8). The owner finds it janky, and it does not scale to many entities and templates.

- Ideas: search and filters in the list of entities, and a way to tell entities with the same name apart; a project panel with folders for scenes, templates, data and images; "go to anything"; a shorter inspector.
- Today: the list can fold, and groups what scripts have made. There is no search anywhere. Scenes and templates are in one menu, and images are typed as paths.
- Panels that can be resized, hidden and shown.
- The owner's ideas (2026-12-29), not decided: scenes in a hierarchy, such as encounters below the overworld, at least in the editor; scenes, templates and data that are easy to tell apart; clearer ways to make a scene or a template; data as a main part of the editor; a left sidebar with tabs, or scenes that one enters to see their entities. Research and mocks come before the plan. It must feel like a tool for people who build things.
- What the owner finds janky: the panels are hard-coded, it is hard to find the way around, big lists cannot be searched, and a scene is called by its file, such as `main.toml`, and not by a name. So it is about layout and navigation. Some of it may be limits of FluidUI, which we do not change. Those that we know are below.

## Milestones

- [x] 1. Script spike
- [x] 2. Scene core
- [x] 3. Editor spike
- [x] 4. Full change loop
- [x] 5. Usable editor
- [x] 6. Genre features
- [ ] 7. Proof games
- [ ] 8. Release builds

## Known problems and limits

- Exporting is experimental, and an exported game has no licenses with it: that of Gomeng, with where its code is, and those of raylib and the other libraries. `gomeng export` has to add them before the first release.

- There is no gamepad or touch input. An `Area` hears only of the left mouse button.
- Scripts cannot add or remove components while a game runs, or change an entity's parent. See plan 019 for why.
- Scripts cannot read typed text, only keys.
- An `Area` is a rectangle. `touched` in `visual.go` is the place for other shapes.
- Something that moves away from under the pointer when it is pointed at comes back at once, again and again. A card in a hand should rise only until its lower edge is at the edge of the screen.
- Numbers in the cells of a table cannot be dragged, only those in the inspector. Near 0 a drag is slow, because its speed goes by the size of the number when it begins.
- The keys of an action are typed, with commas between them. The inspector has no menu for them. A wrong one is refused.
- While a color in a table is dragged, its cell shows it in the small box only. The code in the cell follows after the drag.
- A camera's rotation does not count.
- The editor's scene does not know what the layout does. An entity that is moved out of a `Stack` in the list goes to its stored position, which may be somewhere else.
- An animation jumps to its end when scripts reload or the game is rebuilt. Something that should go on for ever is best started by a timer.
- Fading an entity whose children lie on top of it lets the entity show through them, because each is faded by itself.
- A map has one size of tiles, that of its sheet. Tiles of another size need another map.
- Below a `DepthSort`, what is in a plain folder is sorted as one thing, at the place of the folder. Give the folder a `DepthSort` too.
- Groups can be renamed only tile by tile, or in `data/sheets.toml`.
- A game that runs in the editor saves to the same place as outside of it.
- There are no effects for sounds, such as echo, and no message when one ends.
- In a dev build, asking for keys takes about 3 µs for each question. A thousand scripts that ask all the time are too many.
- Sound on Linux is tried only with a silent PulseAudio server in a container, and on Windows not at all.
- Once a sound device has failed, the game stays silent until it is started again.
- When `gomeng` comes from a commit that is not on GitHub, new games get the newest engine from there. If the two do not understand each other, `gomeng edit` and `gomeng export` say so.
- `gomeng` needs the libraries of the editor's window for every command, also for `check` and `export` on a Linux server.
- While the editor is open, it does not notice changes to the panels and steps in the files with settings.
- Scripts cannot use the keys F13 to F24, nor the key next to the left Shift on European keyboards, because raylib does not tell them apart from others.
- On Linux, a key or a button that goes down and up within a 60th of a second can be missed.
- Emojis in a text are not shown, unless the font has them as plain shapes.
- A player on Linux needs OpenGL 3.3 and EGL. Every desktop has them, but a bare server does not.
- An exported game has no icon, is not signed, and is no app on a Mac.
- Smooth pictures do not blend across the border between two tiles.
- Two separate sprites that touch can show a faint line between them. Use a tile map or one image.
- Images on panels and buttons always have the `Filter` of the game.
- A thousand sprites that take turns between eight images of more than 512 pixels take about 15 ms to draw, against 4 ms with smaller images. Large images do not share a texture.
- `mise run dev` does not notice changes in packages outside of the game's folder, such as `packages`. The editor does, and builds the game anew.
- A `Theme` in the global scene has nothing to show it while that scene is open, because it then runs alone.
- While the global scene is open in the editor, it runs alone.
- While no `Window` is open, the scripts of hidden windows get key presses too. They have to look at `ctx.Hidden()`.
- `script.Find` and `script.All` look through all entities, so scripts should not call them hundreds of times in one update.
- `mise run check:full` takes about 50 s, because each game's tests are a program of their own and run side by side.
- Nothing stops a template from getting a second entity at the top. Then `Spawn` fails, and the log says why.
- When a template gets or loses components, undo cannot go back to before that in scenes that have it.
- Renaming the file of a template breaks the links to it. They keep their values, and work again when the name is back.
- An endless loop in a script hangs a release build. Only the interpreter can stop one.
- New defaults for exported fields do not show after a reload, because live values are kept.
- Yaegi v2.0.1 loses changes made in place to a slice inside a compiled struct (`sort.Slice(v.Fields, ...)` on an `api.Value`). Scripts' own types are fine. Keep slices out of the structs scripts get from `engine/api`, or check this first.
- A reload takes about 0.5 s, mostly loading and type-checking.
- `mise run release` and `mise run dev` must run from the game's own directory, because only an exported game has its files inside.
- Changes a script makes to its own fields are not in the editor's scene. That is on purpose: only edits are.
- Edits made while the game is stopped are checked only when it runs again. If one is bad, the game does not start, and the editor says why.
- After compiled code changes, it takes about 3 s until the new game runs: noticing the save, building, linking and loading the scripts. The old game runs meanwhile.
- When a new game takes over, the old one goes on for a moment after its state was saved, so things can jump back a few frames.
- An entity whose parent is both rotated and stretched can be skewed, which a `Transform` cannot store. Moving it to another parent then changes its shape a little.
- What the game writes to its error output counts as a warning in the log. That includes the built-in `println` and remarks by macOS.
- With unsaved edits, ending the editor with a signal (`kill`) also asks first, so it does not stop until someone answers.
- Undoing an edit to a table that cannot be read is refused, and so are all older steps until the file is repaired.
- What a game has stored keeps the old key of an entry after a rename.
- In a list of references, undo leaves nothing selected if it takes the selected row away.
- After a change to a sheet's animations, sprites that name one that is gone show nothing, with a warning in the log.
- Undoing the removal of an entity is refused if it lacked an image or a sheet.
- A warning about something that is not there comes once for each run of the game.
- A text that starts with something cannot be made empty in the form: emptying the field takes the value out of the file. A word with a comma in a list can only be written in the file.
- The title says "(unsaved)" next to the name of the scene, also when only data is unsaved.
- In the menu of a cell, the first Escape closes the menu and the second leaves the cell.
- Undoing the removal of an entity or script starts its script over, because its state is gone.
- With Wails 3.2.0 on a Mac, a window does not hear that a key is up while Command is held, so Space went on moving the view and arrows could repeat for ever ([issue 6795](https://github.com/wailsapp/wails/issues/6795)). `editor/ui/releases_darwin.go` tells it. Wails 3.3.0 does that itself: remove `releases_darwin.go` and `releases_other.go` then.
- Held keys repeat after 400 ms and then 30 times a second, whatever the OS is set to. That is set in FluidUI (`internal/fluidui/stage/timing.go`, also in the 3.3.0 nightly of 2026-12-26).
- Wails 3.2.0 shows only a piece of the caret in our text fields, and a held Backspace removes a character every 450 ms. `go.work` replaces it with the tag `v3.2.1-gomeng.1` of [a fork](https://github.com/fredrikkvalvik/wails), which is 3.2.0 with a fix for each. Who installs with `go install` still has both faults. The fixes are on the branches `fix/fluidui-held-backspace` and `fix/fluidui-small-input-caret`, for pull requests. Remove `go.work` and `go.work.sum` with the first release that has them.
- A double click in a text field selects all of it; in a native field it selects a word. That is FluidUI too. The keyboard shortcuts for moving, selecting, deleting and undoing work like native ones.
- Showing and hiding the game's window, the scene panel, and that this and the previews stand still without the focus are tried on macOS only.
- Undo in one window waits when its newest step also changed something that another window has. Close that window first.
- Which windows were open is not remembered, and neither are the panels in the window of an entry whose type has no workbench.
- The picker for a `Sprite` shows frames and animations of sheets, not images without a sheet, and at most 400 at once. The search finds the others.
- Beside the panels of a workbench, one tool of a field can be open. Opening another closes it.
- `t.Field` cannot show a whole struct that is remembered, only its fields.
- Each window with a preview takes about 90 MB of memory in the game.
- Several windows are tried on macOS only.
- Once, a place on a map in a workbench ended far away after a drag. The window had probably got another size meanwhile. It did not happen again, and the reason was not found.
- With 100 entities with a script on a surface, a drag shows about 10 pictures a second in a dev build.
- A tool or a preview of a package that calls `script.Compile` is not stopped if it never ends, like its system.
- A game cannot add its own kind of block to a list in the data of such a package.
- A new panel in the code of a workbench that is open does not show by itself: choose it from the name of another panel, or open the window again.
- Until the user moves the view of a surface, new code fits the view to what is there. With one small thing on it, that is very close.
- While the list of entities has the focus, F and the arrow keys are for the list, not for the picture.
- Adding a component that needs a place in 3D to something 2D takes two undos.
- When another program deletes the file of the open scene, the editor does not say so, and saves it again only after an edit.
- A sheet whose frames are single pixels makes the sheet editor slow, because it looks through all of them for the one under the pointer.
- Emptying one of the numbers of a vector in a form takes the whole vector out of the file.
- A new entity is at 0, 0, which can be out of sight, and shows nothing until it gets a component.
- The menu for adding a component has those for 3D in games that are only 2D.
- Not tried, only read in the code: undoing an edit to a stored value that did not fit its type loses that value, and undoing paint in a map with rows of different lengths leaves zeros at their ends.
- On a Mac, a file is also found by a name with other capitals. On Linux it is not.
- On a Mac, a game does not start if it has no folder for caches, which is where the library for its window goes.
- FluidUI has no font to measure without a window, so tests of `editor/ui` use the keyboard, not the mouse.
