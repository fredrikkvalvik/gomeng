# Running a scene

## Worlds

A running scene is a `world`, in `world.go`: the scene, its scripts, and which entities scripts have made. A game has two: `current`, and `global` if `GameSettings.Global` names a scene that stays when others come and go. Within a layer, the global one is drawn first. A search for an entity starts in the current one.

Scripts change a scene through their `Context`, which only notes what they ask for in `game.wishes`. `game.step` carries it out:

1. All scripts update.
2. New entities go into the scene of their parent, or into the current one if they have none, and their scripts start. Then the waiting messages are delivered, so a message sent to an entity that was just asked for arrives. This repeats until nothing is left.
3. Entities to destroy are removed, with everything that moves with them.
4. If a script asked for another scene, that starts from its file. If one has quit, `game.Update` ends the loop, or with an editor pauses the game, as closing its window does.

A `scene.Template` is a scene file in `templates/` with one entity that has no parent. `game.spawn` reads it once and copies it with new IDs. `game.Load` forgets the templates, so that edits to them count.

## Speed

`game.speed` is how fast the game's time goes. `game.step` gives `Manager.Update` a function that says how much time passes for each script. For 0, the script is left out. At a speed above 1, `step` runs that many smaller updates, none longer than usual, and stops early if a script changes the speed or the scene. What is `Realtime` gets the real time, in the first of them only.

Messages are delivered and the mouse is read at any speed. A `GameState` carries the speed to a new version of the game. It is not part of any scene.

## Rebuilding a scene

`scene.State` is a `Document` plus an `api.Snapshot` of every script that has started, and says which entities scripts have made. `scene.GameState` has one for the current scene and one for the global scene. `game.Save` makes a `GameState` and `game.Load` runs one. `Load` makes both new worlds before it ends the old ones, so a scene that cannot load changes nothing. Stop is a `Load` of the editor's scene without snapshots; then the global scene starts from its file. If the global scene itself is being edited, it runs alone.

Once scripts have changed the running scene, it no longer has the same entities as the editor's. `world.adapt` then turns each edit into one that fits, and leaves out those about entities that are gone. While the game is in another scene, edits wait until it loads the edited one again.

## What stays when the game is closed

`disk` in `disk.go` keeps files in the user's configuration directory, in a folder with the name `GameSettings.PlayerFolder`. A name is a folder and a file in it, and the disk does not know what is in them. A new file is written beside the old one and then replaces it. What was read or written is remembered, so writing the same again costs nothing. A game that must not leave anything behind, such as a preview, has `noDisk`, which only remembers.

Packages reach it as `script.Disk`, one of the engine's parts. Each uses a folder with its own name, and says itself what version its files have. If something fails, `diskPart` logs it once and the caller gets false. Only a name that cannot be one is a panic, as a mistake in code. Without a `PlayerFolder`, writing fails, and reading finds nothing.

`packages/saves` is a small library on top: `Store` and `Recall` turn any value into an `api.Value` and that into gob, in the folder `values`. It is not compiled in dev builds, because compiled code cannot look into the types of scripts. What a game stores, and how it makes a scene of it again, is up to the game. The state of the running program is something else: `game.Save` makes a `scene.GameState` of it for reloads and the editor, and scripts cannot reach it.

Tests inside `engine` of a game with a `PlayerFolder` must give `game.disk` a temporary directory, so that they do not write to the user's own; `gametest` does so itself.

Previous: [Scenes and templates](06-scenes.md) | Next: [Drawing](08-drawing.md)
