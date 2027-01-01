# Running scripts

## Running a script

1. A script file calls `script.Register` from `init`. The scripts package has a `Host()` function that returns a `script.Host`.
2. `engine.Run` creates a `scripting.Manager`, which gets its first host from the `source`. Then it connects to the editor, if there is one, and has the scenes and the data from there. Only without an editor does `game.open` read them from the files.
3. For each `Script` component, `Manager.Attach` creates a script instance by name, and sets the fields from the scene. The engine knows it only by ID.
4. Every tick, `Manager.Reload` polls the source. It loads again when a file changes in what `filewatch.CodeOf` calls interpreted: the scripts, and the game's other packages that they import, except for [compiled ones](03-systems-and-packages.md#compiled-packages). The editor builds the game again for changes in all other code. Unless the game is paused, `game.point` tells the scripts what the mouse does, and `game.step` lets `Manager.Update` start the new scripts, update every script and deliver their messages, and then does what the scripts asked for.

### Messages

`script.Host` wraps the engine's `api.Context` in a `script.Context`, which adds `Send` and `Announce`. They put a message in a queue. What the user does is in it before the scripts update, so `Manager.Update` empties it first, and again when all scripts have updated. `Manager.deliver` calls `Host.Deliver` in rounds until the queue is empty: the answers to one round make up the next. After 100 rounds, the script that got the last message is stopped.

The host keeps the handlers of every message type in the order of the scripts' IDs, so the order stays the same after a reload. A message that nothing handles gives a warning, once for each type.

The engine sends messages too, with `game.post`, which uses `Manager.Post`. Their types are in `engine/api`, because they do cross into the interpreter, and `engine/script` gives them their names for scripts. They arrive first, and nothing has to handle them.

A message belongs to the run of the scene that it was sent in, and goes with it. What scripts send in an update has arrived before the scene changes. What a system sends in `AfterScripts` or `AfterUpdate` still waits then. So `newWorld` calls `Manager.Assign` before it attaches scripts: the host decides which scripts get the messages that wait, and drops those for scripts that are gone when it delivers. The global scene still gets its messages, and announcements too. The new scene gets none, although its entities can have the same IDs.

### Timers and animations

Both are in `script/time.go` and belong to one script instance. `Host.Update` moves them on, right after the script's own `Update`, so they stand still whenever the script does.

- A timer puts its message in the queue, for that one script. `After` refuses a message that the script does not handle, or that is not plain data.
- `Cancel` takes messages out of the timers, out of the queue and out of the round that is being delivered. `delivery.timer` marks those that came from a timer, so it never takes one that somebody sent.
- An animation is a function, so the engine need not know what it changes.
- Timers are in the `api.Snapshot`, with the name of the message's type. The new host finds the type among those that the script handles.
- A function cannot move to another host. `Manager.Settle` therefore gives every animation its last call before a reload and in `game.Save`. What those start is ended too, but only once for each name.

### Failures

`script.Host` turns panics into errors. In dev, a step limit also stops endless loops after about half a second.

## Reloading

1. `interpretedSource` sees a changed file, waits until it has been still for 100 ms, and loads all scripts into a new interpreter in the background.
2. If that fails, the manager logs the compiler's message and keeps the old scripts.
   The same goes for a new list of systems: `game.replaceSystems` makes them all before anything old is touched. They are always made again, because functions of the old interpreter stop working.
3. Otherwise `Manager.Settle` ends the animations, the new systems get what the old ones save, and `Manager.swap` saves every script to an `api.Snapshot` and restores it in the new host. A field that is gone, or whose old value no longer fits, keeps its default, with a warning.
4. The old interpreter is closed. A function of interpreted code that went to compiled code, also in a struct of `engine/api`, keeps all of its interpreter in memory: 90 MB for each reload. So `engine/script` keeps functions in types of its own. `TestReloadMemory` finds it.

Previous: [Building and releasing](01-building-and-releasing.md) | Next: [Systems and packages](03-systems-and-packages.md)
