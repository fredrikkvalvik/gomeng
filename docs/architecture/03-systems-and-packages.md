# Systems and packages

## Systems

A system is any state that the engine keeps for each game that runs. `script.NewHost` gets the systems of a game as a list of `api.Loader`, each of which makes one. `engine` runs them the same way in both modes: `Host.Systems` only hands over the list, and `systems.go` has the rest. Every `game` has systems of its own, so previews, tests and two games in one program share nothing.

- **What a system does** depends on its methods, and none is required. `each` goes through the systems that have one:
  - `AfterScripts` comes after every update of the scripts, with the time of the game.
  - `AfterUpdate` comes once at the end of `game.step`, with the time of the player, also in a pause.
  - `Hear` gets what the engine tells the scripts, at once and also if no script handles it. The engine tells everything with `game.post`, `tellIn` or `tellAbove`, which all call `tellSystems`. What scripts and systems send does not go there.
  - `Sounds` returns what is to be heard now. See [Sound](13-sound.md).
  - `Pictures` and `Pictures3D` return what is to be seen now, besides the entities. See [Pictures of systems](10-pictures-particles-overlays.md#pictures-of-systems).
  - `Overlays` lists what only who makes the game sees. See [Overlays](10-pictures-particles-overlays.md#overlays).
- `checkSystem` refuses a system with a method of one of these names that has other parameters, when the game loads.
- To add a method, add its interface to `abilities`, call `each` at the right moment, and describe it at `api.System` and `script.System`.
- Scripts and packages get to a system with `script.Loaded`, through `Entity.Game`. It finds a system by its Go type.
- **The first argument** of a function in a package says what it is about: `on` or `of`, a `script.Subject`, for an entity, and `in`, a `script.InGame`, for the game. A system has only a `Game`, so it can call the second kind.
- **The engine's own parts** are found the same way. `api/parts.go` has a small interface for each, and `game.part` in `parts.go` returns the engine's side of it. So neither `api.Context` nor `api.Game` grows with them. `Running` says how fast time goes for an entity, and which run of its scene it is in: when a scene starts over, its entities have the same IDs. A `world` keeps the name of its `run`, also over a reload. `Disk` keeps bytes until the next time the game runs. `Audio` knows the files of sounds. `Input` is what the user holds down and where the mouse is, as one entity can know it. `Screen` is what the player sees.
- `script.All` and `script.Find` look through all entities of both worlds for a type of script or component, first in the current one. `script.wanted` tells the two apart, and `api.Wanted` has a script by its name, since the engine knows no more. `All` gives pointers to the components of packages, so a system can change them in place, copies of the engine's own, and nil for a script, which only that script changes.
- `game.Save` and `Load` keep what a `Stateful` system saves in `scene.GameState.Systems`, by the name of its type with the path of its package.
- A system that panics stands still until the next reload, and is in `game.ScriptProblem`. All its code runs in a `scripting.Guard`: settings can have functions of the scripts, and the interpreter would end the goroutine of the game if one of those fails. The step limit counts for them too.

## Compiled packages

A package that calls `script.Compile` is compiled in dev builds. `compiled_dev.go` makes the symbol table that the interpreter needs from what the package lists.

- The package has the compiled `engine/script`, and scripts have the interpreted one. So only types that are aliases of `engine/api` go from one to the other. An interpreted `Context` becomes an `api.Subject` by way of `api.SubjectWrapper`, and an `api.InGame` by way of `api.InGameWrapper`. `checkShared` refuses functions, types and data that would need any other type of an interpreted package, in both modes.
- **What a package registers besides systems and components** is in the compiled `engine/script`. The interpreted one takes it over in its `init`, before any script registers something: `script.Bring` returns it as an `api.Brought`, and `takeOver` adds it to what is there. From then on, `Host` treats it like the rest, so `Host.Types` describes everything in one place. In a release build there is one `engine/script`, and nothing to take over.
- A tool or a workbench of a package comes as a function that takes an `api.ToolCall` and returns the answer, so `Host.RunTool` only passes it on.
- For a preview, the engine knows the `PreviewScript` in the host of the scripts, as always. `preview.runThere` hands its fields to an `api.PreviewRun`, which lets the compiled copy of the same script start or go on, and takes the fields back. That copy is in no host that the engine knows, so it sends messages through the `Game` and refuses `Add` and `Announce`.
- An endless loop in a tool or a preview of a package is not stopped, as in any compiled code.
- The program of a dev build also has the scripts of the game as they were when it was built. So `Bring` takes only what is from a package that calls `Compile`. `api.IsFromCompiled` reads that from the name of the function that the author gives, such as `fresh`.
- `script.Ref[T]` is one type in the scripts and another in the package. A package therefore has a named one, such as `type EffectRef struct{ script.Ref[Effect] }`, which is the same everywhere. A field with a bare `Ref` to data of a package is refused in both modes, by `value.Shapes` or `checkShared`. A script that makes one stops in a dev build, in `refTo` or `AllData`; a release cannot tell who asks.
- A block of the game does not fit an interface of a compiled package, see `blockKind.fits`. The package would not know it, or in a dev build only as it was when the program was built.
- `checkPackages` in `packages.go` has all that is refused about packages, and both modes call it when the scripts are loaded. A script in such a package is refused too, because interpreted code would not find it.
- What both a compiled package and the scripts import exists twice, with variables of its own in each.
- What only compiled packages import is in `filewatch.Code.Beneath`. `modesFor` tells the interpreter that all of these are compiled, because it would refuse the `unsafe` in Box2D otherwise. A package that calls `Compile` and is not in the running game gives an error.
- Interpreted code gets a `Compile` and a `NewLoader` that refuse. It only reaches them if the running game was built without the package, or if a system is in the scripts.
- `filewatch.CodeOf` finds the calls in the source, because the editor has to know before there is a build. `codeWatcher` in `editor/session` builds again when such a package changes, or when the scripts begin or stop to use one. It looks twice a second, because a build takes longer than that anyway. What a package registers is there as long as it is in the program, so only a build takes it away.

## Making a part without the engine's

Every ready-made part is built from things that scripts can use too. If a game cannot replace one, the missing piece belongs below it.

| Part | What a game uses instead |
|---|---|
| `Area`, `Button` | `input.Pointer`, `view.At`, and the mouse's buttons in `input.KeyHeld` and `KeyPressed` |
| `Window`, `Menu` | The same, and `KeyPressed`; the scripts agree on who listens |
| `Stack`, `Anchor` | `Children`, `Covers`, `view.Shown` and `SetPosition` |
| `Theme` | `script.Set` on every panel, button and text |
| `Tilemap`, pathfinding | An entity per tile, or `Map` with a search of its own, which is slow in dev |
| Timers, animations | `Update` |
| Messages | Go calls and variables, in one package or from those it imports; a reload does not keep variables |
| `packages/input`, `packages/view`, `packages/saves` | `script.Input`, `script.Screen` and `script.Disk` |
| `packages/sound` | A system with `Sounds`, and `script.Audio` |
| `sound.Music` | `sound.Start` with `Loop` and `Music`, on a `Realtime` entity in the global scene |
| `Sprite` | A system with `Pictures` |
| `Text`, `Panel` | Not yet: a system draws only images and rectangles |

`homemade.go` in `engine/testdata/world/scripts` has a button and a row made this way.

Previous: [Running scripts](02-running-scripts.md) | Next: [Values and data](04-values-and-data.md)
