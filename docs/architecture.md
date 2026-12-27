# Architecture

How the code works now. The reasons are in [decisions.md](decisions.md).

## Packages

| Package | Job | May import |
|---|---|---|
| `engine/api` | Types that cross between engine and scripts | standard library |
| `engine/value` | Converts Go data to and from `api.Value` | `api` |
| `engine/script` | What scripts import; also `Host`, which runs them | `api`, `value` |
| `engine/filewatch` | Notices changed Go files, by polling | standard library |
| `engine/scripting` | Loads, reloads and runs scripts in either mode | `api`, `value`, `script`, `filewatch`, Yaegi |
| `engine/scene` | Entities, components and scene files | `api`, `value`, the TOML library |
| `protocol` | Messages between the editor and a running game | `api`, `scene` |
| `engine/editorlink` | The game's side of the connection to the editor | `api`, `scene`, `protocol` |
| `engine` | What a game's `main` imports: window, loop, images, drawing | all of the above, Ebitengine |
| `editor/session` | The editor without its window: runs the game, holds the scene | `api`, `value`, `scene`, `filewatch`, `protocol` |
| `editor/ui` | The editor's window | `editor/session`, `api`, `value`, `scene`, `protocol`, FluidUI |
| `examples/*` | Sample games, laid out like real ones | `engine`, `engine/api`, `engine/script` |

Imports only go down these layers. `editor/` is a Go module of its own, so games do not depend on Wails; it uses the engine next to it through a `replace`. Only `editor/ui` knows FluidUI. Only `engine/scripting` knows Yaegi, only `engine/scene` knows TOML, and only `engine` knows Ebitengine. `scene` and `scripting` do not know each other; `engine` connects them.

## Two modes

| | Dev (`-tags dev`) | Release (default) |
|---|---|---|
| Scripts | Interpreted from the game's `scripts/` directory | Compiled into the binary |
| `scripting.Host` is | `Interpreted`, which forwards to a `script.Host` inside Yaegi | `*script.Host` itself |
| `source` is | `interpretedSource`, which polls the files | `compiledSource`, which never changes |
| `editorlink.Connect` | Connects if `GOMENG_EDITOR` is set | Never connects |

`engine/value`, `engine/script` and the game's scripts are the same source in both modes. `engine/api` is always compiled; interpreted code reaches it through the symbol table in `interpreted_dev.go`.

## Running a script

1. A script file calls `script.Register` from `init`. The scripts package has a `Host()` function that returns a `script.Host`.
2. `engine.Run` loads the scene and creates a `scripting.Manager`, which gets its first host from the `source`.
3. For each `Script` component, `Manager.Attach` creates a script instance by name, and sets the fields from the scene. The engine knows it only by ID.
4. Every tick, `Manager.Reload` polls the source. Unless the game is paused, `Manager.Update` then updates each script, and starts it first if it is new.

`script.Host` turns panics into errors. In dev, a step limit also stops endless loops after about half a second.

## Reloading

1. `interpretedSource` sees a changed file, waits until it has been still for 100 ms, and loads all scripts into a new interpreter in the background.
2. If that fails, the manager logs the compiler's message and keeps the old scripts.
3. Otherwise `Manager.swap` saves every script to an `api.Snapshot` and restores it in the new host. A field that is gone, or whose old value no longer fits, keeps its default, with a warning.
4. The old interpreter is closed.

## Values

`api.Value` describes itself: bool, int, float, string, list or struct. Fields of components and scripts are stored, shown and edited as `Value`, by code that does not know their Go type. `value.Of` and `value.Into` do all conversion. A `Vec2` is a list of two floats, and a map with string keys is a struct. An int fits in a float field; nothing else mixes.

## Scenes

- A `Scene` holds entities in order; they are drawn in that order. An entity has a fixed random ID, a name, a `Transform` relative to its parent, and components.
- A component is a plain struct registered with `scene.Register`. `scene.ComponentsOf[T]` finds them on an entity.
- `Scene` ⇄ `Document` ⇄ TOML. `Document` is the scene as plain data, which gob can store directly. Checks on the data (IDs, parents, format version) are in `FromDocument`, so every source gets them.
- What a file holds but this version cannot use gives a warning, stays in an `unknown` field, and is written back on save.

## Rebuilding a scene

`scene.State` is a `Document` plus an `api.Snapshot` of every script that has started. `game.Save` makes one and `game.Load` runs one. `game.setScene` adds everything the new scene needs before it removes the old scene's scripts, so a scene that cannot load changes nothing. Stop is a `Load` of the editor's scene without snapshots.

## The editor connection

1. The editor listens on `127.0.0.1` and launches the game with the address in `GOMENG_EDITOR`. The game connects, sends `Hello`, with the protocol version, and its `Scene`, and waits. `Begin` tells it to use that scene or continue from a `scene.State`. It answers `Ready` and opens its window.
2. A game with an editor starts paused: it draws and reloads scripts, but does not run them.
3. `Link.Update` runs at the start of each tick, so edits never land in the middle of a frame. Network work happens in goroutines beside the loop.
4. A `scene.Edit` names an entity, a component by index and a field. `Scene.Apply` makes it in both the editor's scene and the game's; `game.Apply` also passes it on to the running script or loads the new image. If that fails, the game sends `Refused`, and the editor undoes the edit.
5. The game sends the selected entity's `EntityState` ten times a second, with script fields read from the script itself.
6. `Scripts` says what is wrong with the scripts, each time that changes.
7. When the connection is lost, the game quits.

## The editor

- `session.Session` lives as long as the editor, and a `game` as long as one process. `Session.run` is the only goroutine that starts and replaces games: it builds, launches, and waits for changed code, the end of the game or Run.
- To replace a game, the session launches the new one, gets the old one's state with `Save`, sends it in `Begin`, and ends the old one when the new one is `Ready`. Edits made in between are sent to the new one afterwards. If any step fails, the old game stays.
- Every change calls `changed` with a complete `View`, one at a time and in order.
- The session's scene is the one the game sent, plus the user's edits. `View.Selected` is the game's live state, or comes from the session's scene when there is none.
- `ui.model` turns a `View` into FluidUI properties, and the widgets follow those. User actions go straight to the session.
- `editor/ui/editor.theme.json` sets the colours and the sizes of controls; `theme.go` has the few sizes a theme cannot set.
- The inspector is a column of `row`s, which say only what kind of control to show. The values are in a `field` with the same key, so rows are rebuilt only when the entity's shape changes. `kindOf` picks the control for an `api.Value`.
- While a text has focus, its `field` holds back live values. `model.keyPressed` sees keys before the text field does, and handles Escape, Up and Down there.
