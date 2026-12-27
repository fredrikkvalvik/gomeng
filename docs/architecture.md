# Architecture

How the code works now. The reasons are in [decisions.md](decisions.md).

## Packages

| Package | Job | May import |
|---|---|---|
| `engine/api` | Types that cross between engine and scripts | standard library |
| `engine/value` | Converts Go data to and from `api.Value` | `api` |
| `engine/script` | What scripts import; also `Host`, which runs them | `api`, `value` |
| `engine/scripting` | Loads, reloads and runs scripts in either mode | `api`, `value`, `script`, Yaegi |
| `engine/scene` | Entities, components and scene files | `api`, `value`, the TOML library |
| `engine` | What a game's `main` imports: window, loop, images, drawing | all of the above, Ebitengine |
| `examples/*` | Sample games, laid out like real ones | `engine`, `engine/api`, `engine/script` |

Imports only go down these layers. Only `engine/scripting` knows Yaegi, only `engine/scene` knows TOML, and only `engine` knows Ebitengine. `scene` and `scripting` do not know each other; `engine` connects them.

## Two modes

| | Dev (`-tags dev`) | Release (default) |
|---|---|---|
| Scripts | Interpreted from the game's `scripts/` directory | Compiled into the binary |
| `scripting.Host` is | `Interpreted`, which forwards to a `script.Host` inside Yaegi | `*script.Host` itself |
| `source` is | `interpretedSource`, which polls the files | `compiledSource`, which never changes |

`engine/value`, `engine/script` and the game's scripts are the same source in both modes. `engine/api` is always compiled; interpreted code reaches it through the symbol table in `interpreted_dev.go`.

## Running a script

1. A script file calls `script.Register` from `init`. The scripts package has a `Host()` function that returns a `script.Host`.
2. `engine.Run` loads the scene and creates a `scripting.Manager`, which gets its first host from the `source`.
3. For each `Script` component, `Manager.Attach` creates a script instance by name, sets the fields from the scene and starts it. The engine knows it only by ID.
4. Every tick, `Manager.Update` polls the source, then updates each script.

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
