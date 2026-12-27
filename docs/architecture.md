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
| `engine` | What a game's `main` imports: window, loop, images, drawing, pictures for the editor | all of the above, Ebitengine |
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
4. Every tick, `Manager.Reload` polls the source. Unless the game is paused, `Manager.Update` then starts the new scripts, updates every script, and delivers their messages.

### Messages

`script.Host` wraps the engine's `api.Context` in a `script.Context`, which adds `Send` and `Announce`. They put a message in a queue. When all scripts have updated, `Manager.deliver` calls `Host.Deliver` in rounds until the queue is empty: the answers to one round make up the next. After 100 rounds, the script that got the last message is stopped.

The host keeps the handlers of every message type in the order of the scripts' IDs, so the order stays the same after a reload. A message that nothing handles gives a warning, once for each type.

### Failures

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

## What can be seen

`game.visualOf` in `visual.go` returns the `visual` of a component: the area it covers and how to draw it. `drawScene`, `At` (what is at a point) and `Areas` (for outlines) all use it. To add a kind of component that can be seen, add its `visual` there; the editor needs no change.

An area is a rectangle, so a click on a transparent corner of an image counts too.

## Editing a scene

A `scene.Edit` is one change to a scene, as plain data: `SetField`, `Rename`, `AddEntities`, `RemoveEntity`, `MoveEntity`, `AddComponent` or `RemoveComponent`. `Scene.Apply` makes it and returns the edit that undoes it; if it fails, nothing has changed. `Scene.NewEntity`, `Duplicate` and `Move` work out the edits that need more than an ID.

- Removing or moving an entity includes its family: everything that moves with it. Edits store the index of each member, so an undo puts all of them back in their old places.
- An entity that gets another parent keeps its place on the screen. Its `Transform` is worked out by whoever applies the edit, because in the game the parent may have moved.
- To add a kind of edit, write its `apply`, and register the type in `protocol.go`.

## Rebuilding a scene

`scene.State` is a `Document` plus an `api.Snapshot` of every script that has started. `game.Save` makes one and `game.Load` runs one. `game.setScene` adds everything the new scene needs before it removes the old scene's scripts, so a scene that cannot load changes nothing. Stop is a `Load` of the editor's scene without snapshots.

## The editor connection

1. The editor listens on `127.0.0.1` and launches the game with the address in `GOMENG_EDITOR`. The game connects, sends `Hello`, with the protocol version, and `Scene`, with the path of its scene file, and waits. The editor reads that file itself. `Begin` has the `scene.State` to start from. The game answers `Ready` and runs.
2. A game with an editor starts paused, unless `Begin` says that the one it replaces was playing. Paused, it draws and reloads scripts, but does not run them.
3. `Link.Update` runs at the start of each tick, so edits never land in the middle of a frame. Network work happens in goroutines beside the loop.
4. `Change` has a `scene.Edit`, which the editor has made in its own scene already. `game.Apply` makes it in the running one, passes a changed field on to its script, loads new images, and starts and removes scripts so that they match the scene. If that fails, the game sends `Refused`, and the editor takes the edit back.
5. The game sends the selected entity's `EntityState` ten times a second, with script fields read from the script itself.
6. `Scripts` has the names of the scripts and says what is wrong with them, each time that changes.
7. `Log` has what the game logs. `editorlink` makes its `logHandler` the default for `slog`, and sends at once, so that the last messages before a crash arrive.
8. `Show` asks for a `Picture` of the scene that just fits in the editor's panel. See below.
9. `Pick` asks what is at a point in the scene, and `Picked` answers with a `Placement`: where the entity is, where its parent is, and what it covers. That is all the editor needs to drag it.
10. When the connection is lost, the game quits.

`editedGame` in `window.go` runs a game that has an editor. Its window shows only while it plays, and closing it pauses the game and sends `Paused`. The window takes the focus when it shows, except in a game that replaced one that was playing: the user has just saved a file in another program. That one floats for a moment to get in front.

### Pictures

- `editedGame.sendPicture` draws the scene into an image of its own, at the size of the panel, whatever the game's resolution is.
- A picture is sent when the last one may be wrong: after every message from the editor, and after every tick while the game plays. `Link.WantsPicture` decides.
- The game never waits for the editor. There are two buffers for pixels, and without a free one the picture is left out.
- While pictures follow each other closely, they have at most `movingPixels`. When the scene has been still for `stillTime`, one of the full size follows.
- `protocol.Conn` writes the pixels right after the gob message, as they are. That is four times as fast as gob for a 4K picture.
- Each picture has the `Placement` of the selected entity, so the outline always fits the picture.

With `GOMENG_WINDOWLESS` set, a game with an editor runs its loop without a window and draws nothing. The slow test of `editor/session` uses that, so it cannot catch faults in drawing or in showing and hiding the window.

## The editor

- `session.Workspace` has the open project and remembers the recent ones, in `gomeng/recent` in the user's configuration directory. `Open` checks that a folder is a game before it closes the last one.
- `session.Session` lives as long as a project is open, and a `game` as long as one process. `Session.run` is the only goroutine that starts and replaces games: it builds, launches, and waits for changed code, the end of the game or Run.
- To replace a game, the session launches the new one, gets the old one's state with `Save`, sends it in `Begin`, and ends the old one when the new one is `Ready`. Edits made in between are sent to the new one afterwards. If any step fails, the old game stays.
- Every change calls `changed` with a complete `View`, one at a time and in order.
- The session's scene is the one in the scene file, plus the user's edits. `View.Selected` is the game's live state, or comes from the session's scene when there is none. A state from before an edit that adds or removes components is ignored, so that no edit lands on the wrong one.
- `history.go`: every edit is a `step` with its undo, in `past` or, once undone, in `future`. Until a game is replaced, `changes` keeps the order in which it was told of them. When it refuses one, `takeBack` undoes everything since, leaves that step out, and makes the others again where that still works.
- `scenes.go`: the game's scenes are the files next to the one it starts with. `OpenScene` lets the running game load another. A new version of the game goes on with the open scene, unless `main.go` now names another start scene and the last one was open.
- `pictures.go` passes on the pictures and the answers to `Pick`. They do not go through `View`, which would be too slow for 60 a second.
- `Preview` makes an edit in the running game only. Dragging uses it, and ends with an `Edit`, so a drag is one step in the history.
- If the game cannot load a scene, it is `behind`: it still has the last one. Then every edit makes it load the whole scene again, so that an edit can repair it.
- `log.go`: a `Log` keeps the latest 1,000 lines and lives as long as the editor. What the game logs with `slog` comes as `protocol.Log` messages, with the script and entity. Everything else it prints, and Go's report of a crash, is read from its output. Both go to the terminal too.
- `scenefile.go`: there are unsaved edits when the encoded scene differs from the one that was last loaded or saved, so undoing all the way back counts as saved. Four times a second the session compares the file with what it last read or wrote. A changed file is loaded if there are no unsaved edits. Otherwise the view says so, and `Save` returns `ErrChangedOnDisk` until it is told to replace the file.
- `ui.model` turns a `View` into FluidUI properties, and the widgets follow those. User actions go straight to the session.
- An `action` in `actions.go` is something the user can do from the menu bar, the tree's menu or with a shortcut; all three use the same list. On macOS the menu bar gets shortcuts first, elsewhere `model.shortcutPressed` does. Most actions make a `scene.Edit`, and those are what undo works on.
- `scenePanel` in `scene.go` shows the pictures with a `fluidui.VideoPresenter`, which reuses one texture. FluidUI keeps every `Bitmap` in memory, so those would fill it. The panel draws the selection on top, and turns the mouse and arrow keys into `Preview` and `Edit`.
- `entityTree` in `tree.go` handles dragging in the list. `place` turns the row under the pointer into the new parent and the sibling to come before.
- `afterSaving` does something that would lose unsaved edits, such as opening another scene or project, after asking about them. `mayLeave` does the same for closing the window.
- `model.session()` is the open project's session, or `noProject`, which does nothing. `switchTo` replaces it.
- `followEnd` in `log.go` keeps the log at its last line, unless the user has scrolled up.
- `editor/ui/editor.theme.json` sets the colours and the sizes of controls; `theme.go` has the few sizes a theme cannot set.
- The inspector is a column of `row`s, which say only what kind of control to show. The values are in a `field` with the same key, so rows are rebuilt only when the entity's shape changes. `kindOf` picks the control for an `api.Value`.
- While a text has focus, its `field` holds back live values. `model.keyPressed` sees keys before the text field does, and handles Escape, Up and Down there.
