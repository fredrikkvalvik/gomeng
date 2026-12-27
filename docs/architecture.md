# Architecture

How the code works now. The reasons are in [decisions.md](decisions.md).

## Packages

| Package | Job | May import |
|---|---|---|
| `engine/api` | Types that cross between engine and scripts | standard library |
| `engine/script` | What scripts import; also `Host`, which runs them | `api` |
| `engine/scripting` | Loads, reloads and runs scripts in either mode | `api`, `script`, Yaegi |
| `engine` | What a game's `main` imports: window, loop, entities | all of the above, Ebitengine |
| `examples/*` | Sample games, laid out like real ones | `engine`, `engine/api`, `engine/script` |

Imports only go down these layers. Only `engine/scripting` knows Yaegi; only `engine` knows Ebitengine.

## Two modes

| | Dev (`-tags dev`) | Release (default) |
|---|---|---|
| Scripts | Interpreted from the game's `scripts/` directory | Compiled into the binary |
| `scripting.Host` is | `Interpreted`, which forwards to a `script.Host` inside Yaegi | `*script.Host` itself |
| `source` is | `interpretedSource`, which polls the files | `compiledSource`, which never changes |

`engine/script` and the game's scripts are the same source in both modes. `engine/api` is always compiled; interpreted code reaches it through the symbol table in `interpreted_dev.go`.

## Running a script

1. A script file calls `script.Register` from `init`. The scripts package has a `Host()` function that returns a `script.Host`.
2. `engine.Run` creates a `scripting.Manager`, which gets its first host from the `source`.
3. `Manager.Attach` creates a script instance by name and starts it. The engine knows it only by ID.
4. Every tick, `Manager.Update` polls the source, then updates each script.

`script.Host` turns panics into errors. In dev, a step limit also stops endless loops after about half a second.

## Reloading

1. `interpretedSource` sees a changed file, waits until it has been still for 100 ms, and loads all scripts into a new interpreter in the background.
2. If that fails, the manager logs the compiler's message and keeps the old scripts.
3. Otherwise `Manager.swap` saves every script to an `api.Snapshot` and restores it in the new host. A field that is gone or changed type keeps its default, with a warning.
4. The old interpreter is closed.
