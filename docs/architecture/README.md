# Architecture

How the code works now. The reasons are in [decisions.md](../decisions.md).

Read this page, and then only the pages that your task needs.

## Pages

### Scripts and data

1. [Building and releasing](01-building-and-releasing.md): dev and release builds, where a game's files are, exporting, new games, and the program `gomeng`. For its commands, versions, builds and the C compiler.
2. [Running scripts](02-running-scripts.md): loading and reloading, messages, timers and animations. For how scripts run or reload.
3. [Systems and packages](03-systems-and-packages.md): what a system can do, packages that are compiled in dev builds, and what a game can replace. For `packages/` and the engine's parts for scripts.
4. [Values and data](04-values-and-data.md): `api.Value`, tables and their types, references, and `game.toml`. For fields, data files and anything that points to something.
5. [Previews, tools and thumbnails](05-previews-and-tools.md): the game's side of these, and of workbenches. For what scripts add to the editor.

### The running game

6. [Scenes and templates](06-scenes.md): entities, components, scene files, placed templates, edits, and the types of names. For a new component or a new kind of edit.
7. [Running a scene](07-running-a-scene.md): worlds, the order of a step, speed, saving and loading the state, and files that stay. For what happens in an update.
8. [Drawing](08-drawing.md): the window, the graphics card, letters, units, the camera, and the order in 2D. For how anything looks.
9. [Sheets and tile maps](09-sheets-and-tile-maps.md): frames and animations, missing and changed images, and maps. For sprites and tiles.
10. [Pictures of systems, particles and overlays](10-pictures-particles-overlays.md): what is drawn without an entity. For effects, and for lines that players do not see.
11. [The 3D world](11-3d.md): its camera, order, light, shadows and models. For anything in 3D.
12. [Physics](12-physics.md): how `packages/physics2d` uses Box2D. For bodies and collisions.
13. [Sound](13-sound.md): the mixer, the device and `packages/sound`. For sounds and music.
14. [In-game UI and input](14-ui-and-input.md): layout, buttons, the mouse, the keyboard, actions, windows and menus. For what the player clicks or presses.

### The editor

15. [The editor connection](15-editor-connection.md): the messages between the editor and a game, and the pictures that it sends. For `protocol` and `engine/editorlink`.
16. [The session of the editor](16-editor-session.md): projects, starting and replacing games, the log, and settings. For `editor/session` and `editor/settings`.
17. [Documents, undo and uses in the editor](17-editor-documents.md): open files, edits, the history, the session's workbenches, and what is used where. For everything that changes or saves a scene or data.
18. [The window of the editor](18-editor-window.md): windows, workbenches, panels, frames, commands, menus and shortcuts. The base of `editor/ui`, for any work there.
19. [The project view, files and the finder](19-editor-project-view.md): the lists of scenes and entities, new things, files, and going somewhere. For finding and making things.
20. [Scenes, previews and gizmos in the editor](20-editor-scene-and-gizmos.md): views, dragging, painting, gizmos and open tools. For what the mouse does on a picture.
21. [The inspector and tables](21-editor-inspector-and-tables.md): forms, the controls for each kind of value, tables, lists, and choosing references. For how a field is shown or edited.

### Checks

22. [Checks and tests](22-checks-and-tests.md): the checker for typed values, `gametest`, measuring the editor, and `editortest`. For writing tests.

## Packages

| Package | Job | May import |
|---|---|---|
| `engine/api` | Types that cross between engine and scripts | standard library |
| `engine/value` | Converts Go data to and from `api.Value` | `api` |
| `engine/icon` | The icons that components can have in the editor, by name; `cmd/icons` writes them | standard library |
| `engine/script` | What scripts import; also `Host`, which runs them | `api`, `icon`, `value` |
| `engine/pixelfont` | The font `pixel` | standard library, `x/image/font` |
| `engine/pathfind` | Finds ways through a grid | `api` |
| `engine/paths` | The types of paths: `InGame` for a file in a game, with slashes, as scenes, data and messages have it, and `OnDisk` for one on the computer, as the system writes it | standard library |
| `engine/filewatch` | Notices changed files, by polling | `paths`, `filekind` |
| `engine/toml` | Reads and writes TOML in a fixed form, for scenes and data | `api`, `value`, the TOML library |
| `engine/data` | Data files, and what in them does not fit the types | `api`, `paths`, `value`, `toml` |
| `engine/scripting` | Loads, reloads and runs scripts in either mode | `api`, `paths`, `value`, `script`, `data`, `filewatch`, `filekind`, `modelfile`, Yaegi |
| `engine/scene` | Entities, components and scene files | `api`, `paths`, `filekind`, `icon`, `value`, `toml` |
| `engine/lacks` | Finds references in scenes that are empty or point to nothing | `api`, `data`, `scene` |
| `protocol` | Messages between the editor and a running game | `api`, `paths`, `data`, `scene` |
| `engine/libffi` | Loads the library that raylib is called with, on Linux computers without it | standard library, `purego` |
| `engine/graphics` | Images, targets to draw on, triangles in 3D, and the shaders | `api`, `scene`, `libffi`, raylib |
| `engine/space` | The 3D world: its camera, what is in it, and in which order it is drawn | `api`, `scene`, `graphics` |
| `engine/filekind` | Which files are scenes, templates, images, models, sounds and fonts, by their paths, and where the file is that a field names | `api`, `paths` |
| `engine/modelfile` | Which files belong to a model, and which animations it has | `paths`, `filekind`, `qmuntal/gltf` |
| `engine/model` | Reads models, and moves them | `api`, `paths`, `scene`, `graphics`, `modelfile`, `qmuntal/gltf` |
| `engine/window` | The window, the loop, the keys and the mouse | `api`, `graphics`, raylib |
| `engine/draw` | Draws images made of pieces: crisp, smoothly or pixel by pixel | `api`, `scene`, `graphics` |
| `engine/letters` | Turns text into images of letters, each with its place | `api`, `graphics`, `pixelfont`, `go-text/typesetting`, `x/image` |
| `engine/soundfile` | Reads WAV and OGG files while they play | standard library, `oggvorbis` |
| `engine/editorlink` | The game's side of the connection to the editor | `api`, `paths`, `data`, `scene`, `protocol` |
| `engine` | What a game's `main` imports: window, loop, images, drawing, text, layout, the camera, the mouse, playing sound, what stays on disk, pictures for the editor | all of the above, `oto` |
| `engine/gametest` | Plays a game from a Go test, without a window | `engine`, `engine/paths`, `engine/script`, `engine/window` |
| `packages/camera` | Where a camera goes: following, staying in an area, whole pixels | `engine/script` |
| `packages/input` | What the user holds down, and where the mouse is | `engine/script` |
| `packages/particles` | Particles in 2D and 3D: a system, a component, and effects as data with a preview and a workbench | `engine/script` |
| `packages/physics2d` | Physics in 2D: a system and its components | `engine/script`, `box2d-go` |
| `packages/random` | Random numbers from a seed, which can be saved | nothing |
| `packages/saves` | Values that stay when the game is closed | `api`, `engine/value`, `engine/script` |
| `packages/sound` | Sounds and music: a system and its components | `engine/script` |
| `packages/trajectory` | How something gets from one place to another, and the tool to draw that | `engine/script` |
| `packages/view` | What the camera shows, what is at a place, and places from one entity to another | `engine/script` |
| `project` | Makes and finds the folder of a game, runs, tests and checks it, and makes releases of it | `api`, `paths`, `data`, `scene`, `lacks`, `filekind`, `modelfile`, `protocol` |
| `editor/settings` | What the user has chosen in the editor, for all games or for one, and what the editor remembers | `paths`, `filekind`, `toml` |
| `editor/session` | The editor without its window: runs the game, holds the scene and the data | `editor/settings`, `api`, `paths`, `filekind`, `value`, `data`, `scene`, `lacks`, `filewatch`, `protocol`, `project` |
| `editor/player` | Plays a sound file in the editor, without the game | `paths`, `soundfile`, `oto` |
| `editor/ui` | The editor's window | `editor/session`, `editor/settings`, `editor/player`, `api`, `paths`, `filekind`, `value`, `data`, `scene`, `protocol`, FluidUI, `purego` on a Mac |
| `editor/editortest` | Tests of the editor: its real window, with a fake game | `editor/ui`, `editor/session`, `editor/settings`, `api`, `paths`, `filekind`, `value`, `data`, `scene`, `script`, `protocol`, FluidUI, testify |
| `cmd/gomeng` | The program that people install: its commands and their texts | `paths`, `project`, `editor/session`, `editor/settings`, `editor/ui`, Cobra |
| `cmd/profile` | Measures how much of the processor the editor takes, for `mise run profile` | `paths`, `editor/settings`, `editor/ui` |
| `cmd/icons` | Writes `engine/icon/all.go` from the icons that FluidUI has, for `mise run icons` | Lucide in FluidUI |
| `cmd/typedvalues` | Finds text where a value should have a type of its own, for `mise run lint` | `x/tools/go/analysis` |
| `examples/*` | Sample games, laid out like real ones | `engine`, `engine/api`, `engine/script`, `packages/*`, and `engine/gametest` in tests |

Imports only go down these layers. Everything is one Go module, so the editor and the engine always have the same version. Games still get nothing of Wails, because Go gives them only what they import, and nothing below the editor may import that; a test in `project` checks both. Only `editor/ui`, and `editor/editortest` for its tests, know FluidUI, of which `cmd/icons` reads the list of icons, and only `cmd/gomeng` knows Cobra. Only `engine/scripting` knows Yaegi, only `engine/toml` knows TOML, only `engine/graphics` and `engine/window` know raylib, only `engine` knows `oto`, and only `packages/physics2d` knows Box2D. `scene` and `scripting` do not know each other; `engine` connects them.

What is in `packages/` is optional. Scripts import it, `engine` never does, and it uses nothing that a game's own package could not. In a dev build it is interpreted like the scripts, unless it calls `script.Compile`.
