# Architecture

How the code works now. The reasons are in [decisions.md](decisions.md).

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
| `editor/session` | The editor without its window: runs the game, holds the scene and the data | `api`, `paths`, `filekind`, `value`, `data`, `scene`, `lacks`, `filewatch`, `protocol`, `project` |
| `editor/player` | Plays a sound file in the editor, without the game | `paths`, `soundfile`, `oto` |
| `editor/ui` | The editor's window | `editor/session`, `editor/player`, `api`, `paths`, `filekind`, `value`, `data`, `scene`, `protocol`, FluidUI, `purego` on a Mac |
| `editor/editortest` | Tests of the editor: its real window, with a fake game | `editor/ui`, `editor/session`, `api`, `paths`, `filekind`, `value`, `data`, `scene`, `script`, `protocol`, FluidUI, testify |
| `cmd/gomeng` | The program that people install: its commands and their texts | `paths`, `project`, `editor/session`, `editor/ui`, Cobra |
| `cmd/profile` | Measures how much of the processor the editor takes, for `mise run profile` | `paths`, `editor/session`, `editor/ui` |
| `cmd/icons` | Writes `engine/icon/all.go` from the icons that FluidUI has, for `mise run icons` | Lucide in FluidUI |
| `cmd/typedvalues` | Finds text where a value should have a type of its own, for `mise run lint` | `x/tools/go/analysis` |
| `examples/*` | Sample games, laid out like real ones | `engine`, `engine/api`, `engine/script`, `packages/*`, and `engine/gametest` in tests |

Imports only go down these layers. Everything is one Go module, so the editor and the engine always have the same version. Games still get nothing of Wails, because Go gives them only what they import, and nothing below the editor may import that; a test in `project` checks both. Only `editor/ui`, and `editor/editortest` for its tests, know FluidUI, of which `cmd/icons` reads the list of icons, and only `cmd/gomeng` knows Cobra. Only `engine/scripting` knows Yaegi, only `engine/toml` knows TOML, only `engine/graphics` and `engine/window` know raylib, only `engine` knows `oto`, and only `packages/physics2d` knows Box2D. `scene` and `scripting` do not know each other; `engine` connects them.

What is in `packages/` is optional. Scripts import it, `engine` never does, and it uses nothing that a game's own package could not. In a dev build it is interpreted like the scripts, unless it calls `script.Compile`.

`cmd/typedvalues` checks the rules of [plan 068](plans/068-typed-values.md) in every file but tests, generated files, the games in `examples`, and the files in its list `notYet`. That list only gets shorter: the checker reports a file in it that follows the rules, and a test fails if one is gone. `go vet` runs it as a tool of this module, after `golangci-lint`, and remembers what it said about a package until that changes. A type for text that people read or write has the comment `//gomeng:text`, and takes any text. One that values are put together in, such as the ID of an element in the window, has `//gomeng:parts`: text can be added to such a value, as in `id + "/menu"`, but is none by itself. A constructor of `T` is a function called `NewT`, `MustT` or `ParseT` that returns one. A method that an interface of an imported module asks for can have plain text, and so can a function literal that goes to another module.

`gametest` is made of `engine.Stage`, a game that only goes on when it is told to. The tests of one game share its loaded scripts, because loading them takes half a second in a dev build. Pictures need a window and the main thread, so `gametest.Main` runs the tests with `window.Beside`: it keeps a hidden window on the main thread, and `window.Do` hands it what draws.

## Two modes

| | Dev (`-tags dev`) | Release (default) |
|---|---|---|
| Scripts | Interpreted from the game's `scripts/` directory | Compiled into the binary |
| `scripting.Host` is | `Interpreted`, which forwards to a `script.Host` inside Yaegi | `*script.Host` itself |
| `source` is | `interpretedSource`, which polls the files | `compiledSource`, which never changes |
| `editorlink.Connect` | Connects if `GOMENG_EDITOR` is set | Never connects |
| `keepLog` | Does nothing | Writes `log.txt`, with crashes, next to the saves |

`engine/value`, `engine/script` and the game's scripts are the same source in both modes. `engine/api` is always compiled; interpreted code reaches it through the symbol table in `interpreted_dev.go`.

## Files and releases

`gameFiles` in `files.go` is the only place that says where a game's files are: the current folder, or what `Pack` was given. Everything that reads one gets that `fs.FS`, so paths in a game use `/` and the package `path`. Saves and the log are the only files that go through `os`.

`project.Export` works like this:

1. `Check` finds the files (`filesOf`), and looks for names of missing ones in the texts of settings, scenes, templates and data. It goes by how a text ends, so it needs no types. If there are no problems, `typesOf` builds the game as a dev build and sends it `protocol.Describe`: the game answers with its types and ends, without a window. `checkReferences` then looks for what references lack.
2. `pack` writes a Go file with a `//go:embed` line for each file and an `init` that calls `engine.Pack`. `go build -overlay` makes Go see it in the game's folder, so nothing is written there.
3. It builds each target with `CGO_ENABLED=0` into a temporary folder, and moves them to `build/` when all have worked. See [Without a C compiler](#without-a-c-compiler).

`project.NewFrom` makes a game that is a copy of another one: of the small game in `project/newgame`, which is in the program, or of an example. `project.New` always takes the small one.

1. It works in a temporary folder next to the new one, so a failure leaves nothing. `go get` adds the engine from GitHub, see [Versions](#versions).
2. `exampleOf` takes an example out of the folder of that engine, which Go has on the computer by then. Every folder in `examples` that is a game is one.
3. `write` copies the files, all but what was built or belongs to one person's editor. `withModule` changes the imports of the game's own packages. The title, the version and the `PlayerFolder` are new, and so are the files in `project/everygame`, which every game gets.

`project/newgame` is a game like the examples, so its test runs with all others.

A game has the engine as it was pushed. To try changes that are not, point the game to this folder with `go mod edit -replace=github.com/fredrikkvalvik/gomeng=<folder>`, and take that out again with `-dropreplace`. The tests do the same.

`project.NewScript` in `script.go` makes a file with a new script, for `gomeng generate script` and for the editor. `scriptName` makes a name in Go of what somebody typed, and `scriptFile` a name without underscores, so Go never leaves the file out because of its ending. `isFree` reads the code to see what is taken: by a script anywhere in the game, by anything in the package, or by a file. `FindScript` finds the type of a script in the code, also for `session.Session.ScriptCode`.

`scriptpackage.go` is for a script in a package below `scripts`, such as `enemies/Boss`. The game has only the scripts of packages that the package `scripts` imports, so `importScripts` adds a blank import to the file with `Host`. `withImport` puts it in as text and lets gofmt do the rest, so comments stay where they are. If there is not exactly one such file, or it does not parse or is generated, `Script.Note` has the line for the user to add.

`realDir` comes first in `Export`: Go compares paths without links, and otherwise ignores the overlay without a word.

## The command gomeng

`cmd/gomeng` has a Cobra command for each thing one does with a game, and no work of its own. `mise run editor` and `mise run export` start it on an example.

- **Which game.** `project.Find` goes upwards to the first folder that `project.Is` a game: its main package imports the engine. It reads only the files, without starting Go. The mark is not `go.mod`, which the examples do not have. `gomeng edit` outside of a game takes `Folders.LastGame`.
- **Making files.** `gomeng new` makes a game. Everything that makes files inside one is a command below `generateCommand`, and its files come from a `.tmpl` in `project`.
- **Starting Go.** Everything in `project` that needs Go uses `goTool`, which switches the C compiler off, and `explain`, which has the message for when Go is not installed. The editor builds games with the same `project.Build`.
- **Ending.** `gomeng run` builds the game and starts the result, because ending `go run` alone leaves the game running. Ctrl+C reaches the game as an interrupt. Where a system has none, as on Windows, or after three seconds, the game is ended.
- **Mistakes.** `SilenceUsage` is set right before a command runs, so the usage shows only after a mistake in the arguments.
- **What the terminal shows** while the editor is open is what the game prints, and problems. `quietTerminal` in `editor/ui` leaves out a line of FluidUI, and the level of Wails' log is that of warnings.
- `mise run install` installs the program from the folder of the engine. It tells the linker of a Mac to be quiet: Go's own files are for another version of macOS, which gives harmless warnings.

### Versions

The program and the engine are one module, so `project.Program`, the version that Go puts in a program, is also that of the engine it fits. What `go run` starts has none.

- `EngineOf` says which engine a game has: a version, or a folder for the examples and where `go.mod` has a `replace`. `protocolOf` reads the constant `Version` out of that engine's `protocol`, so nothing has to be built. `Fits` compares it with the program's, before `gomeng edit`, `Export` and each build in the editor. `ReceiveHello` compares again when a game connects.
- `fitting` finds the version for `New` and `Update`: the program's own, or the newest if GitHub does not have that commit. It uses `go mod download`, because `go list` also knows commits that were never pushed, on the computer where they were built.
- `HasSettings` has the message for a game without a `game.toml`, or with settings in its code, as games had them before that file. `Fits` asks it first. `Update` makes the file from the code (`moveSettings`) if every setting there is a plain value, and leaves `main.go` to the user: the message says what to change in it.
- `Update` refuses an engine by folder and a step back. It takes the line for `go tool gomeng` out, which games had before, and puts `go.mod` and `go.sum` back if anything fails. Its tests have a small engine in a Git repository of their own, where Git looks instead of on GitHub.

## Running a script

1. A script file calls `script.Register` from `init`. The scripts package has a `Host()` function that returns a `script.Host`.
2. `engine.Run` creates a `scripting.Manager`, which gets its first host from the `source`. Then it connects to the editor, if there is one, and has the scenes and the data from there. Only without an editor does `game.open` read them from the files.
3. For each `Script` component, `Manager.Attach` creates a script instance by name, and sets the fields from the scene. The engine knows it only by ID.
4. Every tick, `Manager.Reload` polls the source. It loads again when a file changes in what `filewatch.CodeOf` calls interpreted: the scripts, and the game's other packages that they import, except for [compiled ones](#compiled-packages). The editor builds the game again for changes in all other code. Unless the game is paused, `game.point` tells the scripts what the mouse does, and `game.step` lets `Manager.Update` start the new scripts, update every script and deliver their messages, and then does what the scripts asked for.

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

### Systems

A system is any state that the engine keeps for each game that runs. `script.NewHost` gets the systems of a game as a list of `api.Loader`, each of which makes one. `engine` runs them the same way in both modes: `Host.Systems` only hands over the list, and `systems.go` has the rest. Every `game` has systems of its own, so previews, tests and two games in one program share nothing.

- **What a system does** depends on its methods, and none is required. `each` goes through the systems that have one:
  - `AfterScripts` comes after every update of the scripts, with the time of the game.
  - `AfterUpdate` comes once at the end of `game.step`, with the time of the player, also in a pause.
  - `Hear` gets what the engine tells the scripts, at once and also if no script handles it. The engine tells everything with `game.post`, `tellIn` or `tellAbove`, which all call `tellSystems`. What scripts and systems send does not go there.
  - `Sounds` returns what is to be heard now. See [Sound](#sound).
  - `Pictures` and `Pictures3D` return what is to be seen now, besides the entities. See [Pictures of systems](#pictures-of-systems).
  - `Overlays` lists what only who makes the game sees. See [Overlays](#overlays).
- `checkSystem` refuses a system with a method of one of these names that has other parameters, when the game loads.
- To add a method, add its interface to `abilities`, call `each` at the right moment, and describe it at `api.System` and `script.System`.
- Scripts and packages get to a system with `script.Loaded`, through `Entity.Game`. It finds a system by its Go type.
- **The first argument** of a function in a package says what it is about: `on` or `of`, a `script.Subject`, for an entity, and `in`, a `script.InGame`, for the game. A system has only a `Game`, so it can call the second kind.
- **The engine's own parts** are found the same way. `api/parts.go` has a small interface for each, and `game.part` in `parts.go` returns the engine's side of it. So neither `api.Context` nor `api.Game` grows with them. `Running` says how fast time goes for an entity, and which run of its scene it is in: when a scene starts over, its entities have the same IDs. A `world` keeps the name of its `run`, also over a reload. `Disk` keeps bytes until the next time the game runs. `Audio` knows the files of sounds. `Input` is what the user holds down and where the mouse is, as one entity can know it. `Screen` is what the player sees.
- `script.All` and `script.Find` look through all entities of both worlds for a type of script or component, first in the current one. `script.wanted` tells the two apart, and `api.Wanted` has a script by its name, since the engine knows no more. `All` gives pointers to the components of packages, so a system can change them in place, copies of the engine's own, and nil for a script, which only that script changes.
- `game.Save` and `Load` keep what a `Stateful` system saves in `scene.GameState.Systems`, by the name of its type with the path of its package.
- A system that panics stands still until the next reload, and is in `game.ScriptProblem`. All its code runs in a `scripting.Guard`: settings can have functions of the scripts, and the interpreter would end the goroutine of the game if one of those fails. The step limit counts for them too.

### Compiled packages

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

### Failures

`script.Host` turns panics into errors. In dev, a step limit also stops endless loops after about half a second.

## Reloading

1. `interpretedSource` sees a changed file, waits until it has been still for 100 ms, and loads all scripts into a new interpreter in the background.
2. If that fails, the manager logs the compiler's message and keeps the old scripts.
   The same goes for a new list of systems: `game.replaceSystems` makes them all before anything old is touched. They are always made again, because functions of the old interpreter stop working.
3. Otherwise `Manager.Settle` ends the animations, the new systems get what the old ones save, and `Manager.swap` saves every script to an `api.Snapshot` and restores it in the new host. A field that is gone, or whose old value no longer fits, keeps its default, with a warning.
4. The old interpreter is closed. A function of interpreted code that went to compiled code, also in a struct of `engine/api`, keeps all of its interpreter in memory: 90 MB for each reload. So `engine/script` keeps functions in types of its own. `TestReloadMemory` finds it.

## Values

`api.Value` describes itself: bool, int, float, string, list or struct. Fields of components and scripts are stored, shown and edited as `Value`, by code that does not know their Go type. `value.Of` and `value.Into` do all conversion. A `Vec2` is a list of two floats, a `Curve` is a list of points, and a map with string keys is a struct. An int fits in a float field; nothing else mixes.

## Data

Tables of things such as cards, whose types are in the scripts and whose entries are in `data/<name>.toml`.

- **Types.** `script.RegisterData` keeps them in `engine/script/data.go`. `Host.Types` describes them as an `api.Types`, which is plain data, so that the editor can make forms without knowing the Go types. The fields of scripts are in it too, but only those that can be described. Structs are a flat list, and a shape refers to one by its index, because a type can hold itself. `value.Shapes` makes the description. It finds a reference by its method `RefersTo`, a choice by `Choices`, and a color by its type, `api.HexColor`. A color is written as a text, which `api.NewHexColor` checks, and `HexColor.Color` makes the numbers of it that code computes with. What cannot be described cannot be registered, and the game says so when it starts.
- **What fields mean** is in their comments in the Go code, which a build does not have. A `FieldShape` only says which struct its field is `In`, and an `api.ComponentType` and an `api.ScriptType` which type in Go they are, because one without fields has a comment too. `project/comments.go` finds the folders of those packages with `go list` and takes the comments of types and their fields out of the source, and `editor/session/comments.go` does that each time a game tells its types, so after every reload too. It happens in the editor, next to everything else: the game does nothing for it, and a release has no trace of it. The folders are only looked up again for a new build or another package. `View.Comments` arrive a moment after the types, and the old ones stay until then.
- **Curves** are `api.Curve`, a list of points. `At` and `Clone` are compiled, also in a dev build, and `value.Separate` uses `Clone`, because copying a list by reflection in interpreted code takes ten times as long. `engine/toml` writes each point on a line of its own, also inside the `fields` of a script.
- **Short files.** `data.Short` leaves out of a struct what it starts with, before the editor stores it, so that a tool that changes one field does not write them all. Blocks are written whole, because each kind can start with something else.
- **Blocks** are structs behind an interface: `script.RegisterBlock` names them, and `value/block.go` keeps them. As plain data, a block is a struct with its name in the field `Kind`. `api.Types.Blocks` has, for each interface that a type uses, the kinds that implement it. Only data can have them, so `value.DataFields` reads them and `value.Fields` does not. An unknown kind is left out of a list, and `data.Check` reports it.
- **Entries.** `data.Load` reads the files as `api.DataTable`s, with everything in them and in the order of the file. `data.Encode` writes the same bytes for the same data.
- **What does not fit** stays in the table. `value.Fill` leaves it out of the Go value, at any depth, and `data.Check` finds it for the warnings. These two must agree on what fits, also on how large a number can be, which is why a `Shape` has `Bits` and `Unsigned`. Fields of scripts still use `value.Into`, which refuses the whole field.
- **Who has them.** The `Manager` keeps the tables and gives them to every host in `Manager.feed`: the first one, one with new scripts before the old scripts move there, and the present one when the data has changed. If new scripts cannot take the data, the old ones go on. Each time, `Manager.WatchData` lets the engine have the tables too, because it needs the [sheets](#sheets).
- **Where they are from.** On its own, a game reads its files with `FollowData`, and warns about what does not fit. With an editor, it gets them from there with `SetData`, does not look at the files, and leaves the warnings to the editor, which uses the same `data.Check`.
- **Edits** are plain data, in `data/edit.go`. `data.Apply` returns new tables and the edit that undoes it, and leaves the old tables as they were. The editor and the game make the same edit, so a `SetField` says at which place a new field goes; `data.PlaceOf` knows where that is.
- **Whose data counts.** Each host has its own entries, as an `api.GameData`. `Ref.Get` does not know a game, so it looks in `api.DataInUse`, which is one variable for interpreted and compiled code. Only `Manager` switches it: to a host when that begins to run the scripts, and with `Manager.UseData` when a game loads, since tests have several in a process. One with `borrows`, which is that of a preview, has it only during `Within`.
- `Ref.Get` returns a copy. Only for types with lists does it cost more than an assignment, see `value.Separate`. A lookup takes 44 ns compiled and 0.5 µs interpreted.

### References

Code never names data. A field with a type of reference says to what it points, and only files have the name.

- **One interface.** `api.Reference` has `RefersTo`, which returns an `api.RefKind`: what it points to, and for an entry of data its table. The engine and the editor use only that: `Shape.Refers` is the same `RefKind`, and the dialog that chooses, **Used by**, missing marks and renaming ask it. A new kind of reference needs a type in `api/reference.go`, and a place where the editor finds what there is of it.
- **One type for each kind that the engine knows**, such as `SoundRef` and `TemplateRef`, in `engine/api`. They are plain compiled structs around an `api.Named`, whose text is not exported, so no text in code fits. A shared generic type would not be equal to itself between compiled and interpreted code. `Named` is exported because Yaegi cannot call the methods of an embedded type that is not. `script.Ref[T]` is for the data of a game, and the only one with `Get`: its type is in the scripts, so it cannot be compiled. It has a `Named` inside too. For `Sheet`, `Action` and `TileGroup`, which are data that the engine has types for, `value.Shapes` refuses `Ref[T]` in a field and names the right type.
- **A type is a script or data, not both.** `Register` and `RegisterData` panic otherwise, so that a type always says what kind of reference points to it.
- `api.RefTo` makes one from a text. It is for what reads files, for the editor and for tests, and not in `engine/script`.
- **In files and between programs** a reference is its text, `api.Value` of the kind `KindString`. One to an entity is a `KindEntity` with its ID, written `{ entity = "muz4c1" }`, so that whoever copies entities finds it without knowing the types.
- **Entities.** An `EntityRef` is the ID of an entity in the same scene or template. Data cannot have one, because no scene has to be there; `value.Shapes` refuses it. `ctx.Entity` finds the entity, `ctx.Ref` is the script's own, and messages have them too.
- **Copies point to copies.** `redirect.go` in `engine/scene` changes what points to an entity when that gets another ID: in `Template.Copy` for spawning, `Template.placed`, and `Duplicate`. What points to something that is not copied stays. `MakeTemplate` empties those in the template, because another scene does not have what they point to, and `Swap` keeps them as own values in the scene. `Swap` also makes the rest of the scene point to the parts, which then have other IDs.
- **What is inside an entry.** An `AnimationRef` points into a sheet: its text is the key of the sheet, a slash and the name of the animation, as in `hero/walk`. `RefKind.Owner` returns the sheet, and `data.Inside` what there is in an entry. `Target.IsIn` therefore makes the animation count for **Used by** of the sheet and when that is deleted, and `Redirect` changes it when the sheet gets another key. In the editor, `Session.renamedInside` finds out that an edit gives an animation another name, and `redirecting` adds the edits of all that refers to it to the same step.
- **What is inside a model.** A `ModelAnimationRef` is the path of the model, a colon and the name of the animation, as in `assets/whale.glb:swim`. A name can have slashes, but a path has no colon on Windows. `modelfile.Known` reads the names and does so again when the file changes; `data.Has` leaves the question to whoever knows the files. The editor lists them in `session.File.Animations`. As for a `Sprite`, an animation counts before the `File` of a `Model`, and `Model.Shown` says which model it is. The names belong to the 3D program, so nothing renames them here.
- **What references lack.** A reference that is empty is a mistake, unless its field has the tag `optional:"true"`, which is `FieldShape.Optional`. One to something that is gone always is. `data.Lacks` finds both in a value, `data.LacksIn` in tables, and `lacks.In` in a scene. The game logs each of them once: those of a scene before anything in it starts, and those of a template when it is first spawned. A template that is only placed can have a field that is set in the scene, so there the scene counts. The editor marks the field and the entity, and `gomeng check` fails.
- `data.References` finds all references in a value, by its shape, and `data.Redirect` changes them. A `data.Target` is what they point to.

### Settings of the game

`api.GameSettings` are the title, the screen, the scenes and so on, in `game.toml`. They are a table of data with one entry, called `api.SettingsTable`, so that the form, undo, saving and references need nothing of their own. `data/settings.go` has what differs: the file is in the game's folder and has no `[[entry]]`, and the engine gives the type to `Host.Types` with `AddSettings`. `engine.Run` reads them with `LoadSettings` and refuses a game without them. When they change in the editor, the game starts over, and `useSettings` applies them. The tag `hidden:"true"`, which is `FieldShape.Hidden`, keeps a field of the engine out of the editor's forms: the `PlayerFolder` is only in the file.

### Previews

`script.RegisterPreview` has a function that makes what there is to see of an entry. `api.DataType.Preview` tells the editor which types have one.

- `previewer` in `engine/preview.go` runs a second, small `game` inside the real one, from `game.Update`, also while that is paused. There is one for each `ShowPreview.ID` that the editor asks for, all in `previews`. The last one that is no longer shown is kept, without running, for the next preview.
- Each has its own `Manager`, made by `Manager.Copy`, so that messages, scripts and timers of the two cannot meet. Interpreting the scripts takes about 0.6 s and 90 MB, so it happens beside the loop. The copy does not watch files: when the real game has new scripts, the previewer makes a new one. If that fails, the last one stays.
- Each start is a new `game` with the loaded images and fonts of the last one. Its scene is one entity with the script `api.PreviewScript`, which calls the function and has its handles. That script is in every `Host`, but not among its `Names`.
- `script.Preview` is a `Context` with `Show`, `Add`, `Handle`, `Around`, `Update` and `StartOver`. `Add` makes an entity with a script from code: `Game.Add` plans the entity, and `Host.given` keeps the script until `Create` asks for the one on that entity. `previewer` reads the handles from the script, and tells it where the user has dragged them.
- `noDisk` keeps nothing after the start, `game.alone` ignores wishes for other scenes and the end of the game, nothing calls `hear`, and `lookOf` takes only the `Theme`s from the global scene.
- Each `game` and `Manager` has its own logger. That of a preview is a `problemLog`, which keeps the first warning or error, and that is what the editor shows. A copied `Manager` does not mind messages that nobody handles.
- `PreviewPicture.First` is how far everything went at first, and `Now` how far it goes, both as a `scene.Extent`. `Extent.LookAll` makes the first view of it, in the game and in the editor. After that, the editor says with `Look` and `Eye` what it wants, as for the scene. `picture.take` draws both.
- `ShowPreview` always has all that the editor wants: the entry, the view, the speed, the handles and `Try`, an edit that is shown but not made. Another `Round` starts over. A script with `Update` sees a try in its next update; without one, the preview starts over but keeps its first view.
- In a pause, a drag still counts: `previewer` then steps by `moment`, because scripts are not updated with no time at all.
- A preview that plays sends 30 pictures a second, because the editor draws a whole window for each: `previewer.waits`. What the user does, such as a drag, is sent at once, and so is the last moment before a pause.
- The real game waits while a preview updates, so `Manager.Within` stops its scripts after `previewLimit`. All calls in one update share that time. The preview then stands still until other data is stored or the scripts change; a try in a drag does not start it again.
- `game.daylight` gives a preview in 3D a sun, if it has no `Light`.
- `Preview.Dark` puts black behind everything, in 2D and in 3D. The previewer tells `picture.black` and `game.dark`, and `surround` in `space.go` makes the sky black if nothing has `Surroundings`.
- `Preview.Version` goes up when the editor asks for another round, and `Preview.Data` when it changes data. The previewer starts over then.
- A preview made with `Show` does not start over for data, a try, a dragged handle or something remembered: the script gets `Changed`, and calls the function again. Its handles and its `step` are collected anew each time. `Repeats` says that this is possible, because nothing came from `Spawn`.
- `ShowPreview.Surface` says that a preview is on the surface of a workbench. There it may be empty, as long as nothing came from `Spawn`. It then shows the game's screen, so the user can put the first thing there.
- `Preview.Around` says how much there is to see at least. `previewer.extent` counts it, also before there is anything to see, and the preview does not start over while it is empty. When the size changes, the first view does too. In 3D it is only about how far things go to each side: the eye makes no room for the corners of a box of that size.

Data is not part of a `GameState`, which has only the keys.

`sheets`, `actions` and `tilegroups` are types of data that `engine/script` registers itself, so every game has them and none can use the names for something else.

### Tools of a game

A **tool** is a function in the scripts that the editor shows as a panel, and as handles, lines and other marks in the scene or in a preview. `script.RegisterTool` keeps them by the type that they are for: a script, a type of data, or the type of a field. `api.DataType`, `api.ScriptType` and `api.Shape` list the tools of theirs.

- A tool is called anew each time, and keeps nothing. `api.ToolCall` has all it needs: the fields of the value, what its controls are set to, what is selected, the entities below its own, the handles of the preview, and what the user did. `Host.RunTool` calls it once to act, compares the value with what it was, and calls it once more to see what it looks like then. Both are in the `api.ToolAnswer`.
- `protocol.UseTool` asks the game, which only calculates. The session makes one step of the answer in `takeOverTool`, with edits like any others, so undo takes back all of it. During a drag it is only tried: the answer is shown in the running game or the preview, and not stored.
- An edit to several things in a scene is a `scene.Together`: if one part is refused, none is made.
- A tool that calls `Stroke` gets what the pointer draws where no handle is. The act is a `ToolStroke` with all places since the press, and with `GoesOn` until the button is up. Meanwhile it is only tried, always from the value before the press, and the marks are those of the call that acted. `Brush` is made with it. `ToolAct.From` and `To` are the names of the handles or spots at both ends.
- What is selected belongs to the editor: each `toolbox` has the names of handles and spots, so it is not in the data or in undo. `ToolCall.Selected` and `ShowPreview.Selected` tell the game. A name has no mode or panel in it, so all parts of a workbench share the selection, and it may be of something that is gone. A `ToolRow`, made by `Tool.Row`, is a row of a panel that selects a name: the editor does that by itself, and the next call has it. A tool can `Select` before it calls `Row`, so that there is always one selected. A drag of a selected handle says with `ToolAct.By` how far, and `Tool.handle` moves the others by that.
- A `Group` of a tool is a **section**. The IDs of the controls and marks made inside of it begin with its own, and that is all that says what belongs to it. `ToolControl.Folded` says that it starts folded. Which section is selected belongs to the editor, and the game does not know it.
- In a scene, `Touch` asks the game what is under the points of a stroke, and `Touched` has the places, in the space of the entity.
- The pointer can mean several things on a surface. The first of these that fits counts: moving the view, a handle, a line, a stroke or a box, and then what the surface itself does. `gripped.draw` has the stroke, whose places `roundedPlaces` shortens, and `selectWith` the box, which there is only in a 2D workbench with modes. `workbench.dropGestures` ends one without storing it, for undo and new code.
- A tool that fails shows its error in the panel. The interpreter stops an endless loop after its usual limit, and one that waits after `toolLimit`.
- `script.RegisterWorkbench` has what a game adds to the workbench of a type, which `api.DataType.Workbench` describes. All its panels are one tool, run by one call, so that they agree: `api.ToolControl.Panel` says where a control goes, and the IDs of its controls and handles begin with that. `Tool.showPart` catches a panic, which becomes a `ToolProblem` in that panel, and the others go on. If it was the panel that the user did something in, nothing of that call counts.
- `api.WorkbenchType.Modes` are what the pointer can be for on the surface. The editor keeps which one is in use and sends it as `ToolCall.Mode`; only that one runs, before the panels. Its controls have no `Panel`, and `modesElement` puts them in a corner of the surface.
- The surface of a workbench has the preview of the type. Modes need one, so a workbench that has modes and no preview is reported as a problem.
- `script.Remember`, in `remember.go`, has what the editor keeps for the tools and the preview of a type. It comes with `ToolCall.Remembered` and `ShowPreview.Remembered`, and a tool that changes it says so in `ToolAnswer.Remembered`. The row for a field of it is a `ToolField` with a name in `Remembered`, and brings its own `Shape` and `Value`, because the types of data do not have it. `toolboxes.remember` in the editor keeps it for each window, by table. In a preview that has an `Update`, the pointer that `Remember` returned gets the new value before each step.
- Nothing in the engine or the editor knows any tool. `packages/trajectory` is made with what every game can use.

### Thumbnails

- `engine/thumbnail.go` draws a model or a template as it is in its file. Each one gets a `game` of its own from `bareGame`, without scripts, which is gone after the picture. So nothing of it can stay in the real game. It has the data and the global scene's themes of the real one.
- Its files come through `notedFiles`, which writes down what was asked for, also files that are not there. The editor gets that list with the picture.
- `closeUp` draws up to three times: what it sees in one picture tells how to fit the next.
- The answer has no pixels if there is nothing to see. While the game plays, the question waits.
- `thumbnails` in the editor's `thumbnails.go` asks for one at a time, when a card is first painted. It makes those of images itself. A thumbnail remembers when the files it used were written, and `View.Changed` tells when they are now. One from the game is also made again when the sheets change.

## Scenes

- A `Scene` holds entities in order, and a map to find one by its ID. An entity has a fixed random ID, a name, a `Transform` relative to its parent, and components. The `Layer` in the transform adds up along the parents, and `Hidden` counts for everything below. The `Tint`s of an entity and its parents are multiplied. None of these is part of its matrix. The name is for people: the editor and tests show and search it, and scripts never see it.
- A component is a plain struct. `scene.ComponentsOf[T]` finds them on an entity.
- Which types there are is in a `scene.Catalogue`, which is passed in and never changes. `EngineTypes` has those of the engine, and what a new one begins with. Files have the names of their structs; a test fails when one of those changes. `engine/api/names.go` has constants for those that several packages know, such as `api.SpriteComponent`. `With` adds those that packages have registered with `script.RegisterComponent`, for the game. `Described` adds those of which only an `api.ComponentType` is known, for the editor: their components have no `Data`, only fields. A test keeps files the same both ways.
- `Catalogue.Groups` is the only place that says which group a component is in, for who chooses one. `EngineTypes` says it for each of the engine, where it is added. A component of a package is in the group with the name of its package.
- `Catalogue.Title` is what the inspector calls a type: `2D.Sprite`. Files and errors have only `Sprite`, so an engine component can go to another group without a change to any file.
- What is optional about a component is a `script.ComponentOption` of `RegisterComponent`, which fills in its `api.ComponentType`. `WithIcon` is the first.
- Tags on the fields say their limits, also those of scripts and data: `limitsOf` in `engine/value/tag.go` reads them for all. Data with a number outside is reported by `engine/data/check.go`, and `value.Fill` leaves that field as it starts in the game. A tool gets it with `value.FillRaw`, or it would be lost when the tool stores the value. `Catalogue.Check` finds values outside them, choices that do not exist and texts that are no color, and `Catalogue.Named` the files and entries that fields name, for all types.
- `value.ComponentFields` refuses fields that a script could not get a copy of, when the package registers the type.
- `Scene` ⇄ `Document` ⇄ TOML. `Document` is the scene as plain data, which gob can store directly. Checks on the data (IDs, parents, format version) are in `FromDocument`, so every source gets them.
- What a file holds but this version cannot use gives a warning, stays in an `unknown` field, and is written back on save.

## Worlds

A running scene is a `world`, in `world.go`: the scene, its scripts, and which entities scripts have made. A game has two: `current`, and `global` if `GameSettings.Global` names a scene that stays when others come and go. Within a layer, the global one is drawn first. A search for an entity starts in the current one.

Scripts change a scene through their `Context`, which only notes what they ask for in `game.wishes`. `game.step` carries it out:

1. All scripts update.
2. New entities go into the scene of their parent, or into the current one if they have none, and their scripts start. Then the waiting messages are delivered, so a message sent to an entity that was just asked for arrives. This repeats until nothing is left.
3. Entities to destroy are removed, with everything that moves with them.
4. If a script asked for another scene, that starts from its file. If one has quit, `game.Update` ends the loop, or with an editor pauses the game, as closing its window does.

A `scene.Template` is a scene file in `templates/` with one entity that has no parent. `game.spawn` reads it once and copies it with new IDs. `game.Load` forgets the templates, so that edits to them count.

## Placed templates

A template that is placed in a scene is one `[[entity]]` with a `template` in the file, its place, and an `[[entity.own]]` for each value that does not follow the template. In memory it is ordinary entities, so that the engine and scripts need to know nothing about it.

- `Decode` fills in the links, also those inside templates, and refuses none: one that is missing, broken or in a loop becomes an empty entity with a `Problem`. `Encode` writes only the link again. Values for something that the template no longer has are `Kept`, and written back. A file with links has `format = 2`; others keep their bytes.
- The entities of a template get the ID of the one at the top, a dot, and their own ID in the template.
- `Entity.Placed` says where an entity comes from and which fields are its `Own`. `IsPlace` names the fields that always are. Edits keep that up to date: `SetField` and `Rename` make a value its own, and undoing the first one makes it follow again. `Follow` in those two, and `Scene.Follow` and `FollowAll`, take the value of the template.
- What would change the parts of a placed template is refused by `inTemplate` and `withoutLink`. `Scene.Unlink` takes the links away and keeps the values.
- `Scene.MakeTemplate` and `Scene.Swap` turn an entity into a template and a linked one with the same ID.
- `Spawn` copies without links, and a `GameState` has none.
- `project.Check`, `data.UsesOf` and renames look only at values that are set in the file itself.

## Speed

`game.speed` is how fast the game's time goes. `game.step` gives `Manager.Update` a function that says how much time passes for each script. For 0, the script is left out. At a speed above 1, `step` runs that many smaller updates, none longer than usual, and stops early if a script changes the speed or the scene. What is `Realtime` gets the real time, in the first of them only.

Messages are delivered and the mouse is read at any speed. A `GameState` carries the speed to a new version of the game. It is not part of any scene.

## Sound

Two sides share the work. `packages/sound` keeps the books: what plays, how far it is, how it fades, and what the player's volume does to it. The engine makes that audible, and knows nothing of scenes, entities or music.

**Between them** is a list. After each update of the real game, `game.hear` asks every system that has `Sounds` for its list of `api.Voice`, joins them, and gives the result to `sounds.follow` in `sound.go`.

- A voice with an ID that was not in the last list begins, at the place `At` in its file. After that it plays on by itself, and only its volume, pitch, side and `Held` are followed.
- A voice that is no longer there is stopped. If it was at the end of its file, it is heard to that end, because what is heard is a little behind the list.
- So a system that is stopped falls silent. Over a reload, the new system lists the same IDs, and nothing is interrupted. `game.Load` cuts all sounds, and the next list starts them again where they were.
- Previews run `step` and not `play`, so nobody asks for their lists. Time passes for their sounds all the same.
- `check` refuses what is wrong with a voice, and the log says it once. The others play on.
- `script.Audio` is the part of the engine that tells a package how long a file is.

**The device.** Only if `sounds` is `audible` does it open the computer's sound device, at the first sound. Tests and windowless games are not, and follow the lists all the same. Nor is a game whose device fails: `follow` asks it for its error. The device is that of `oto`, of which there can be only one. An `oto` player goes silent when nothing refers to it any more, so `sounds.last` keeps those whose voice is over until they have played what they had read.

- **`mixer`** in `mixer.go` turns voices into what is heard. All loops share one, because players of their own would start up to a buffer apart. Every other sound has its own, so that it starts at once. The sound device reads them from its own goroutine. `mixer.set` hands over all changes of an update together; a `tape` belongs to that goroutine from then on.
- **No jumps.** A tape glides to a new volume and pitch, and takes 5 ms to stop or go on. All tapes take the same number of frames for that, so layers stay together.
- **`buffered`** is 100 ms. At 40 and 60 ms there were gaps on a busy computer. A change is heard after 0.1 to 0.3 s.
- Files up to `longFile` seconds are decoded once and kept. Longer ones are decoded while they play. `soundfile.Open` gives a stream with the rate of the device for both.

**`packages/sound`** has one system, `Mixer` in `mixer.go`. `sound.go` is what games use.

- In `AfterUpdate`, all goes by the player's time. A loop leaves when `Running.Run` of its entity is no longer what it was: the entity is gone, or its scene has ended or started over. It stands still while `Running.Speed` of its entity is 0.
- A `Music` component is a voice without an entity, so it never stands still, and does not count among the loops. `followMusic` finds it by its file: the same music in the next scene plays on.
- `Hear` gets every `Pressed` from the engine, and plays the closest `Buttons`.
- A sound that started less than `apart` ago, or that can be heard `mostAlike` times already, is left out.
- A voice does not move on in the update in which it begins, or its first moment would never be heard.
- `SaveState` has all voices and the volumes. The volumes are also on the disk, as `sound/volume`, half a second after their last change.

## The window and the graphics card

`engine/window` and `engine/graphics` stand between the engine and raylib. raylib opens the window and talks to the graphics card with OpenGL 3.3. Its drawing functions and its loop are not used.

**The loop.** `window.Run` calls `Update` 60 times a second. After a delay it catches up with several updates, but with five at most. It draws once after those, and only then. `window.Now` is the input for one update. It also has keys and clicks that were over before the update; on a Mac, `clicks_darwin.go` finds those clicks, because raylib does not tell.

**Images** begin in memory. `graphics.NewImage` needs no window, so loading a scene does not either. When an image is first drawn, it goes to the graphics card: up to 512 pixels wide and high on a page of 2048 by 2048 that it shares with others, and a larger one by itself. There are at most four pages, unless one picture needs more. When they are full, the page with the fewest pixels in use is emptied.

**Drawing** is written down first. `Target.Draw` adds triangles to a list, and `Submit` sends them to the graphics card together. What follows each other on the same target and from the same page becomes one call, however each part is blended, because the vertices carry the `Blending`. The window submits after each picture, and `Target.Read` before it reads. So everything but those two works without a window, and only they must be on the main thread.

**What an image is made of is apart from where it goes.** A `Quad` has four corners, with a place, a part of the image, and the distances to the sides of the picture. `Target.Draw` takes a matrix for all of them. Colors are multiplied with their opacity everywhere, also in a `Tint`.

raylib has a batch of its own, and changes the state of OpenGL when it empties that. `run` in `submit.go` therefore sets the blend mode first, before it binds the shader, and puts everything back at the end.

**Memory on the graphics card** is given back by the garbage collector: `runtime.AddCleanup` puts what nobody has any more on a list, which the next `Submit` deletes on the main thread. `Target.Free` does it at once.

### Letters

`letters.Lay` turns text into images with their places, and `textVisual` draws those like any other image. For a font from a file, `go-text/typesetting` chooses and places the letters. `outline.go` fills their shapes, in up to four places between two pixels if they are small. Each image is kept, and so is the layout of each line. Both caches start over when they are full. An emoji shows only if the font has it as a shape.

### Without a C compiler

raylib is written in C. With `CGO_ENABLED=0`, the Go package for it has the finished library inside, unpacks it to a temporary folder when the program starts, and calls it with `libffi`. With cgo, it compiles raylib instead, which takes longer and needs header files on Linux. Both draw the same.

`CGO_ENABLED=0` is set by `mise.toml` and by `goTool` in `project`, which builds and tests games for `gomeng` and the editor. The `mise.toml` of a new game does not set it: `go install` of `gomeng` would fail in the folder of the game. The editor itself needs cgo, so its tasks and `editor/mise.toml` set 1. `./...` therefore never works for the whole module: `mise.toml` names the packages of the two halves, and a new folder at the top has to go there too.

On Linux, `libffi.so.8` is missing in older systems, such as Debian 11. The package `engine/libffi` has it inside and loads it if the system has none. This must happen before the package that needs it starts, and there is no call to put in the right place. It works because Go starts packages in the order of their import paths, as soon as what they import is ready. A test watches over that.

## What can be seen

`game.visualOf` in `visual.go` returns the `visual` of a component: the area it covers and how to draw it. `drawScene`, `At` (what is at a point) and `Areas` (for outlines) all use it. To add a kind of component that can be seen, add its `visual` there; the editor needs no change.

A `visual` that shows an image only says which `draw.Piece`s it consists of, and `draw.Image` draws them in a `Style`. `game.style` picks that from the `Filter` of the sheet, or else of the game, and from `SmallScreen`.

- `Pixels` copies whole pixels, for a small screen.
- `Crisp` and `Smooth` blend the four closest pixels, and never read outside the `Picture` of a piece. `Crisp` first moves the place it reads to the middle of a pixel, except within half a pixel of the display from where two meet. When a picture is made smaller, both read as many places for a pixel as pixels of the picture fall in it, up to 4 by 4. That is most of what large particles cost, so no more are read than needed.

In `graphics`, these are the `Blending`s `Copied`, `Kept` and `Mixed`. The outer edges of a picture fade out over one pixel. Sides that are `Joined`, such as those of a tile with a neighbour, do not. `OfPlain` keeps plain colors crisp, because their images have 3 by 3 pixels. The tests of the package read pixels, so the slow ones run inside of `window.Beside`.

`game.entities` returns everything that is not hidden, in the order it is drawn: by layer, then the global scene before the current one, then by place in the scene. Drawing, clicking and the editor all go by this one list.

There are three kinds of places. The scene's own; the *game's screen*, `GameSettings.Width` by `GameSettings.Height`, which is what the camera makes of the scene; and the pixels of the window or the editor's picture. A `lens` in `camera.go` goes from the first to the second, or changes nothing for an entity that is `Fixed`. `game.lens` returns the one of the player, and drawing and clicking get it as a parameter, so that somebody else can look at the scene in another way. `drawScene` also gets the matrix from the second to the third.

Positions are in units, and `GameSettings.UnitPixels` says how many pixels one is. Sizes in components are in pixels, as those of images are, and so are `visual`, `box` and `Areas`. Only `lens` in `camera.go` knows both: `lens.of` is for positions, and `lens.look` for what an entity looks like. Two more places convert, with `game.unit`: `arranger.put`, which sets positions, and `scriptMap`, which scripts ask about cells. What is `Fixed` is placed in pixels of the game's screen.

A `Projection` puts a grid between an entity and the positions of its children. `scene.Entity.Grid` is the matrix from that grid to the entity's own space, and changes nothing without one. `Entity.World` sends only the position of a child through it, so that nothing gets skewed, and `Entity.Inside` is the matrix for all positions in an entity. What turns places into positions must use `Inside`, not `World`: `game.siblings`, `game.inside`, `Transform.placed`, `arranger.put` and `protocol.PlacementOf` do.

For scripts, `game.view` says what the camera shows, and `game.convert` goes from the positions of one entity to those of another, by way of the screen. `game.siblings` is the matrix that both the mouse and `convert` use: from positions next to an entity to the screen. For both `convert` and `convert3D`, an empty reference stands for something without a parent.

`Draw` gets a target with as many pixels as the window has on the display, and fits the game's screen into them. A `Text` is drawn with letters of the size they end up with, so it is sharp at any zoom.

The choices of a look are independent of each other:

- With `GameSettings.SmallScreen`, `game.render` first draws the screen into `canvas`, which has exactly the game's size, and enlarges that. `draw.Snap` puts everything on whole pixels, and `View.Pixel` is their size. It is 0 without a small screen, so `camera.Snap` changes nothing.
- With `GameSettings.WholeSteps`, `fit` only picks whole numbers, for the window and the editor's pictures, and `Picture.Whole` tells the editor to do the same.
- `scene.PixelFont` is a `pixelFont`, with the letters of `engine/pixelfont`. Its letters are images, and drawn like them. On a small screen, its sizes are multiples of theirs.

An area is a rectangle, so a click on a transparent corner of an image counts too.

### The order

`game.order` in `order.go` lists what is drawn, from the back to the front, and drawing, clicking and focus all go by it. An item is a `drawn`: an entity, or one strip of its map.

1. Without a `DepthSort`, the order is the one in the scene.
2. Below a `DepthSort`, `depthSorter` makes a `clump` of each child with everything that moves with it, and sorts them by where their positions are on the screen, after all parents. A map becomes one clump for each of its `strips`: the cells that are equally far down its picture. Those are rows, or diagonals on an isometric `Projection`. If the steps of a `Projection` do not fit each other, a strip is a pixel high. What is below a map or another `DepthSort` is sorted along with the rest.
3. Layers are sorted last and keep that order among equals.

In a map that is sorted, `tilemapVisual.strip` is the one to draw or to click on; everything else of the entity goes with strip 0.

### Pictures of systems

A system lets the player see something with lists of `api.Picture` and `api.Picture3D`. A picture is no entity: `game.At`, `script.All` and a state do not know it. Everything about them is in `engine/paint.go`.

- **When.** `game.paint` asks each system at the end of `game.step`, and keeps the lists in `game.pictures` until the next one, so they stay in a pause. `game.wipe` clears them when the systems are replaced: by `Load`, and when the scripts reload.
- **Where.** A picture is where a `Sprite` on a new child of `Under` would be, with the grid of a `Projection` and what `Under` has of tint, layer and being hidden. No `Under` is the scene. `isUnder` looks for the entity each time that something is drawn, so a picture follows it in a pause too.
- **What.** `visualOfSprite` finds the image of a `Sprite` once, also one that is not there, and `lookAgain` forgets that when files or sheets change. Without an image, a picture is a white one of 3 by 3 pixels.
- **Glow.** Colors are multiplied with their A before they are drawn, so a tint with an A of 0 only adds light. `tinted` does that.
- **The order.** `game.order` takes pictures as an argument, and only `drawScene` and a `View3D` give it any. Below a `DepthSort`, each is a `clump` at its `Position`; the others come after all entities. Their layer then moves them, like an entity.
- **In 3D.** A `Picture` under a 3D entity lies on its plane, between what else is flat there. A `Picture3D` is a `space.Flat` of its own that is turned to the camera, without light and shadow. `space.Camera.Turned` makes its `Along` a rotation there.
- `game.visible` and `game.solid` count pictures, so previews do too. `gametest` has the lists as `Pictures` and `Pictures3D`.

### Overlays

An overlay draws lines over the picture for who makes the game. Everything about them in the engine is in `engine/overlay.go`, and `api.Overlay` and `api.Lines` are what systems and scripts use.

- **Which there are.** `game.listOverlays` lists the engine's own, Areas and Hidden, those of each system with `Overlays`, and one for each script type that is a `script.Overlayer`. It does so again only when the systems or the scripts are others. The editor gets them in `api.Types.Overlays`.
- **Which are wanted** is in `editorlink.Overlays`: the names that are on, and the selected entity. The editor sends the names as `protocol.ShowOverlays`, and `gametest` uses `ShowOverlays`. In a release build, the link has none, so `drawOverlays` returns at once.
- **When.** `askOverlays` collects the lines for a picture, and only if the game has gone on since. Nobody asks for one that is neither on nor for a component of the selected entity.
- **About.** `Lines.About` says what places count from, and returns false for all but the selected entity if the overlay is off. Lines without it are left out then.
- **In 3D,** places in 2D about a 3D entity are on its plane, and `Path3D` and the like are in the 3D world. `overlay.go` puts all of them on the screen itself, so nothing covers them and they are equally thin everywhere. Only the picture of the main camera has lines, not a `View3D`.
- **Nothing changes.** While one draws, `overlays.asking` is on. Everything that changes the game for a script or a system calls `game.changes`, or `Host.changes` in `engine/script`, which panics with `api.OnlyDraws`. A new way to change the game has to call it too. The fields of a script and what a system keeps cannot be guarded.
- **If one fails,** its lines are dropped, the log says so, and it is in `overlays.failed` until the scripts reload.

### Sheets

A `Sprite` shows a whole image, or a frame of a sheet. An `api.Sheet` is an entry in `data/sheets.toml`: the image, where the frames are in it, and the animations with their names.

- **What a `Sprite` shows.** It has an `api.AnimationRef`, an `api.SheetRef` and an `api.ImageRef`, see [references](#references). The first one that is set counts, and an animation has its sheet with it, so `Sprite.Shown` is the only one to ask for the sheet. `script.SheetOf` returns the entry that a `SheetRef` points to.
- **Cutting.** `Sheet.Cut` is the only code that knows where a frame is, with the offset and the gap. `Sheet.Grid` says how many there are. `Sheet.Shown` chooses the frame for a `Sprite`, with its animation, direction and frame. All three need only the size of the image, so the editor can use them too.
- **Looking up.** `game.useSheets` decodes the table into `game.sheets` whenever the data changes. `game.imageOf` and `game.animate` look a sheet up by its key every time. So nothing in a `Sprite` has to follow a change, and it keeps its animation and frame. `Shown` takes the first frame for one that is gone.
- **Playing.** `Sprite.Advance` counts the time that is left over in parts of a frame, so that another `Rate` does not make it jump.

### What is not there

Sheets and images can change without the scenes that use them. `game.fetch` therefore finds out what is not there, apart from `game.check`, which finds what is wrong with a component by itself.

- A scene, a template or a state with such a component is loaded. It shows nothing there, and `game.warnOfLack` says so once for everything that needs the same thing. `game.lookAgain` does the same after a change to the sheets.
- `script.Set` and `game.Apply` refuse a change that causes it. `isNew` compares with what was not there before, or nothing about a panel without its image could be changed any more.

### Changed images

`game.reloadImages` runs in every update and loads the images again whose files have changed, also those that were not there before. Then it does what `game.useSheets` does after a change, and `Link.Redraw` lets the editor have a new picture even in a pause. If a file is broken or gone, the old image stays, with a warning.

An `imageFiles` says which files have changed. In dev builds it is a `filewatch.Files`, which looks at each file about ten times a second, in the game's own loop, and waits until it is still. In release builds nothing ever changes. A `gametest` game does not look either, because it never calls `game.Update`.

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

## The 3D world

An entity with a `Transform3D` is in the 3D world, and so is everything that moves with it. `scene.Entity.Space` returns the closest 3D entity, and `World3D` its matrix. `checkSpace` in `engine/scene/space.go` is the one place that says what goes together; loading, editing, spawning and moving to another parent all call it. A `Matrix3D` has four columns, as OpenGL wants them.

What there is goes through three layers:

1. **`engine/space.go`** turns the scene into a `space.World`: `solidsOf` makes the `Thing`s of `Shape` and `Model`, `flatOn` those of everything 2D on a 3D entity, and `surround` adds the sun, the sky and the fog. To add a kind of component that is solid, add it to `solidsOf`; drawing, the mouse and the editor then know it.
2. **`engine/space`** decides what is drawn in which order, what is out of sight, and what the sun sees. It knows no scene and draws nothing, so its tests need no window.
3. **`graphics.World`** is what is left: a list of `Step`s with triangles. `Target.DrawWorld` writes it down like any other drawing, and `Submit` runs it in the same order as the rest.

**The camera is a parameter.** `cameraOf` makes a `space.Camera` of an entity, and `cameraFor` one of the editor's `scene.Eye`. `drawScene` draws the world of `game.eye` first, and all that is 2D over it.

**Flat things** are drawings of the usual kind on a sheet. `flatOn` runs the same `visual`s as in 2D, with a matrix that ends on the sheet and not on the screen. All that is on one 3D entity is one `space.Flat`: its drawings keep their order, and only the first test against the depth counts for them. So a panel and its text cannot flicker. Text gets letters in a few sizes, by `game.fine`, whatever the camera does.

**The order** in `World.Picture`, for each layer: solids, which hide each other by depth; then what is flat or can be seen through, from the back (`fromTheBack`). A layer above starts with a new depth, so it is seen in front of the others. Pixels with less than half of their color leave no depth and no shadow. The pictures of systems never leave depth (`NoDepth`), because nothing is drawn after them that they must hide, and all that leaves depth is drawn twice.

**Light** is worked out for each pixel, in `light.glsl`. The sun and the light from everywhere are added and multiply the color, so together they keep it as it is when they make 1. What is upright, or turned to the camera, takes the light of the ground it stands on: else it would get darker as the camera turns. In the shadow map it is turned to the sun, so that its shadow never gets thin.

**Shadows** come from one map of 2048 by 2048. `shaded` fits it around what the camera sees, as far as the `Reach` of the `Light`, and moves it by whole pixels of the map, so that the edges do not crawl.

**Edges** are smooth because the world is drawn at twice the size and then made smaller, unless the target has more than 2560 by 1600 pixels or is a small screen. The large target with its depth, a `room`, is shared by all worlds of the same size.

**Models.** `engine/model` reads glTF with `qmuntal/gltf` into meshes, pictures, joints and animations, all in memory, so it works without a window. `model.Pose` works out where the joints are; skins are bent on the processor. Shapes to blend between (morph targets) are ignored. `game.models` keeps what is loaded, and the dev build loads a changed file again. `engine/modelfile` only knows which files belong to a model and what its animations are called. It has no graphics, so `project` and the editor can use it.

**`View3D`** is a `visual`, in `view3d.go`. It draws the world into a target of its own and that like an image. A `View3D` in the world of another one stays empty, so there is no endless mirror.

**Points and lines.** A `sight` in `sight.go` is a way to look at the world: through the main camera or a `View3D`. `sightAt` finds the one at a point on the screen. `inWorld` returns what a ray meets, by the triangles of solids and the areas of flat things. `toScreen` and `fromScreen` are what the mouse, `At`, `Convert` and `Inside` use for entities of all kinds. A drag keeps the height at which it began.

## Tile maps

- `scene.Tilemap` names a sheet, and has the tiles as rows of numbers: tile n is frame n−1, and 0 is empty. Image, filter, animations and groups all come from the sheet. `scene.Tilemap.Check` looks at the map alone, `game.fetchTilemap` at what is not there of the sheet. Without its sheet, a map has cells but no groups, so nothing is a wall; that gives a warning.
- `api.Sheet.Moving` finds the frame that a tile shows. The time comes from `game.clock`, or `game.realClock` for what is `Realtime`, so all tiles are in step. Neither is saved.
- `tilemapVisual.cell` is the box around a cell on the picture, and a tile stands in the middle of the lower edge of that. On a `Projection` the cell is a diamond in the box, and the tile stays upright. `cells` finds the cells whose tiles reach into an area, from the back to the front, for drawing and clicking.
- `covers` says if a tile was clicked: in its cell, or above or below it as far as the tile goes over the box.
- `engine/toml` writes one row of tiles per line. `SetTile` copies the row it changes, so what was read before stays as it was.
- `tilemapVisual` draws only the cells that can be seen. It has a `Contains` of its own, so a click goes through empty cells.
- **Groups.** What tiles have in common, such as being a wall, is an entry in the table `tilegroups`, which has nothing but a key. The `Groups` of a sheet say which of its frames are in one, so tiles of several sheets can be in the same. Scripts and `PathRules` have a `TileGroupRef`.
- In the editor, the groups of a tile are changed where it is painted, but the edit is one to the data of the sheet, with the entity as the place that undo goes to. The user types their keys, and `groupsRow` adds an entry for each one that is not there yet, in the same step.
- `scriptMap` is the `api.Map` that scripts get. Its positions are relative to the entity with the map.
- `api.Map.Version` is another value whenever tiles or their groups may have changed. Physics compares it instead of all the tiles.
- `engine/pathfind` is compiled in both modes. It turns the rules into a cost for each cell once, and then searches. 100 paths on a 40 × 23 map take 1.9 ms (`BenchmarkPaths100`).
- A `PaintTiles` edit has only the cells it changes, so painting does not undo what scripts did elsewhere.

All components but `Script` and `Tilemap` are in `engine/api`, because scripts read and change them as a whole, with `script.Get` and `script.Set`. A script gets a copy, and `scriptEntity.SetComponent` runs `game.fetch` and `game.check` on it before it counts, as an edit would. None of them may have a slice or a map, because the copy would share it; a test in `engine/scene` checks that. To add a component, define it in `engine/api`, register it in `engine/scene`, and list it in `engine/script/component.go` and the symbol table. `game.animate` moves its frames on with the speed that the entity's scripts have.

## Physics

`packages/physics2d` calculates with `box2d-go`, a port of Box2D to Go. None of its types are in the API, and numbers from scripts are checked first, because it panics if they are not finite.

- **The components are the truth.** `World.AfterScripts` runs `sync`, which tells Box2D what scripts have changed in positions and bodies. After the step, `writeBack` changes positions and bodies to where things are now. So a scene and a reload need nothing from Box2D.
- **A `thing` is a body in Box2D:** an entity with a `Body`, or one with only a `Collider` or `Tiles`. A `part` is a shape of it. `frame.go` turns places under moved, turned and scaled parents into those in the world. A circle stays one, also if it is stretched.
- **A steered body** travels to where scripts have put it, so it pushes what is in the way. Further than a meter in one update, or turned by more than 90 degrees, it jumps there.
- **Two fixed or steered things** never touch in Box2D. So steered bodies have a second shape, a sensor, that finds those.
- **`contact.go`** makes meetings of entities from the touching shapes, and compares them with those of the last update for `Touched` and `Parted`. These have an `EntityRef`, like the messages of the engine, because the other can be gone when they arrive. Things and meetings are known by a `who`, which is an entity and the `Run` of its scene: when a scene starts over, its entities have touched nothing yet.
- **`Walk`** casts the shapes of the body itself, first sideways and then up or down. It rides along on what is steered, because that has moved since its script asked.
- **`Through`** is a number, and what has the same one does not meet. It is the negative `GroupIndex` in the filter of Box2D. `passes` says the same where the package looks for itself.
- **Tile maps** become outlines of the solid areas, so nothing gets stuck between two tiles. They are made again when `Map.Version` changes.
- **`SaveState`** has only what the components do not: changed gravity, what touched, and what stood on something. The gravity has the one of the `Settings` with it: if that is another one after a reload, it counts. Entities are in there with their IDs and runs.
- 500 bodies take 0.5 ms for an update at rest, and 0.8 ms while they tumble (`BenchmarkUpdate`).

## Particles

`packages/particles` is a system that lists pictures. `Swarm` in `swarm.go` has everything that plays now, and moves it in `AfterUpdate`.

- `playing` is one effect that plays. It has a `bunch` of particles for each `Part`, in the order of the parts, which is the order of the pictures.
- A `particle` has its place, its speed, its age, and numbers from 0 to 1 for how much it has of what the `Part` says. The rest comes from the data, which `prepare` reads once per update for each effect. So a change in the editor counts for those in the air.
- `step` has the exact movement with `Slowdown` and `Gravity` over some time, so the number of updates does not matter.
- `place.go` finds where particles begin: in the scene, or under the closest parent that is `Fixed`, has a `DepthSort` or is 3D. In 2D, `Picture.Position` is where the effect was, and `Offset` how far the particle is from there. So a `DepthSort` sorts the whole effect as one.
- What plays ends with the run of its scene, see `Running.Run`. It gets the player's time, times the speed of the game unless its entity is `Realtime`. `Swarm` has no state for a reload, so that drops all of it.
- `Play` leaves out parts that would never end, and the log says each problem once. `most` is the highest number of particles in a game.
- A `bunch` knows if its `AtOnce` has been, so that of a part which is added while the effect plays comes at once.
- The workbench in `workbench.go` selects a part by its place in the list. `selected` finds that, or the closest one that there is, and selects it, so both panels always agree. The names of handles are not numbers, so it passes over them. `showPart` has a section for each group of fields.
- `gizmos.go` draws the section Start in 2D, with the handles that change it. `step` says how far a particle gets, so the cone ends where the particles do. `gizmos3d.go` does the same in 3D: the outline of the flat cone is on two planes that cross each other in the middle, with two points for the Spread on each, so that one plane always faces the user. The Speed is a `HandleAlong` the cone. `turn` has a `Turn` on each of two planes through the Direction: an upright one, and one square to it. Their angles count from what is level, so that the steps stop at level and straight up; on the second plane of a slope they count from the cone. The plane of the handle is turned by a fixed angle, so that the handle is beside the cone and still says the angle of it. The corner of the box goes in all directions, so it is a `Handle3D`, with the arrows that the editor has for an entity.
- `movement.go` draws the section Movement, with the same code in 2D and in 3D, because a flat place is one with a Z of 0. `Part.after` says where a particle is after some seconds, with the `step` that moves the real ones, and the dots of `Part.path` are at equal times. `Part.planes` has the planes of the cone, one in 2D and two in 3D. The handle for the Gravity is a `HandleAlong` the way that `step` says gravity pulls. Its arrow points away from the start, or it would cover a path that goes straight up.
- `look.go` draws the section Look, also with one code for 2D and 3D. The frame at the end uses `Part.end` and `Part.sizeAt`, which the `Swarm` uses for the size of the particles too. The frames and arrows are on a `script.FacingPlane`, because particles face the camera too. All handles are a `HandleAlongOn` in directions of their own, so that they are apart when both frames are in one place.
- The preview in `preview.go` hands the effect to the `Swarm` of its own small game, which starts it again and again. It uses neither `Show` nor `Spawn`, so nothing starts over when a value changes. `Effect.reach` is what it gives to `Around`: a size that has the parts which cover most of the picture, so a few quick sparks may leave it.

## What stays when the game is closed

`disk` in `disk.go` keeps files in the user's configuration directory, in a folder with the name `GameSettings.PlayerFolder`. A name is a folder and a file in it, and the disk does not know what is in them. A new file is written beside the old one and then replaces it. What was read or written is remembered, so writing the same again costs nothing. A game that must not leave anything behind, such as a preview, has `noDisk`, which only remembers.

Packages reach it as `script.Disk`, one of the engine's parts. Each uses a folder with its own name, and says itself what version its files have. If something fails, `diskPart` logs it once and the caller gets false. Only a name that cannot be one is a panic, as a mistake in code. Without a `PlayerFolder`, writing fails, and reading finds nothing.

`packages/saves` is a small library on top: `Store` and `Recall` turn any value into an `api.Value` and that into gob, in the folder `values`. It is not compiled in dev builds, because compiled code cannot look into the types of scripts. What a game stores, and how it makes a scene of it again, is up to the game. The state of the running program is something else: `game.Save` makes a `scene.GameState` of it for reloads and the editor, and scripts cannot reach it.

Tests inside `engine` of a game with a `PlayerFolder` must give `game.disk` a temporary directory, so that they do not write to the user's own; `gametest` does so itself.

## In-game UI

Panels and buttons are entities like any other. Nothing but the parts below knows about UI.

- `game.arrange` in `layout.go` works out what every `Stack` and `Anchor` does, and writes it to the positions of the entities. Drawing, clicking, scripts and outlines then need no special case. It runs before drawing and pointing and at the end of a step, but does nothing unless `game.arranged` is false. Whatever changes how large an entity is, or if it is there, must set that to false: edits, new and removed entities, and the setters in `context.go`.
- It then does all of the layout again. 300 entities, with finding what is under the pointer, take 0.24 ms (`BenchmarkUI300`).
- Positions are rounded in `arranger.put`, to whole pixels from the corner of the parent. Its middle is between two pixels if its size is odd.
- `Entity.PlacedBy` says if a position is decided by one of these two. An edit or a script that moves such an entity is refused.
- The size of an entity in a layout is what its own components cover, without its children. A `Stack` counts, so stacks work inside each other.
- `frame.go`: a `frameVisual` draws an image in nine parts. A plain color with a border is such an image too, of 3 by 3 pixels. These are kept, up to `mostPlainFrames`, because scripts can now ask for any color.
- `buttonVisual` picks the look of a button from `game.pointer` and `game.focus`, so nothing about it is stored. A selected button without an image for that gets an outline, `frameVisual.mark`. `game.press` sends `Pressed` to the closest entity upwards with a script that handles it.
- `game.theme` finds the closest `Theme` that says what is asked for: upwards along the parents, then in the global scene.

## The mouse

`pointer.go` takes three steps, so that another device can replace the first:

1. `readMouse` takes the mouse from `window.Now`, and says where the pointer is on the game's screen and what the button does.
2. `target` finds who gets it. `topmost` walks from the entity on top down, and asks for the `shape`s in which each is touched. The first that contains the point takes the event, also if none of its scripts handles it, so nothing behind it hears of it. `Area` and `Button` have such shapes. To add another, return it from `touched`.
3. `point` compares that with the last update and tells the scripts, with positions relative to the parent of the one that is told.

After 4 pixels a press becomes a drag, but only on an entity with a script that handles drags; `Host.Handles` knows. From then on, the dragged entity gets everything, and `target` skips it and what moves with it to see what is below.

An open `Window` leaves out everything that is not in it, and ends a drag that began behind it.

Scripts can also ask, with `packages/input` and the part `script.Input`. `game.pointerFor` says where the pointer is as an entity sees it, and `view.At`, by the part `script.Screen`, goes through `game.under`, which is also what `topmost` uses. Behind an open `Window`, `Over` is empty and no button is held.

The editor's scene panel uses `At` instead: what can be seen comes first there, and an `Area` only where there is nothing else, so that one as large as the screen is not in the way.

## The keyboard

`window.Now` has the keys, and the buttons and wheel of the mouse, and `game.typed` tells the scripts, so tests can type too. A press is a `KeyPressed` message to every script that handles it, posted without an entity; while a `Window` is open, it is posted to each entity in the window instead. It is a message because those arrive once at any speed, and in a pause. `Scrolled` takes the same way, `game.tellIn`. All keys are constants in `keyboard.go` of `api`, and its list `keys` is what the data is checked against. `engine/script` passes the constants on to scripts. `input.go` of `window` has raylib's number for each, and a test compares it with the list.

`actions.go` has what the user does by its meaning. The table `actions` belongs to the engine, like `sheets`: `game.useData` gets the data whenever it changes, and makes an `api.Actions` of it, which begins with the six actions that every game has. Only those have names in code, such as `script.ActionLeft`: the engine brings them, so they are always there. A script gets any other from an `ActionRef` in a field. An empty one has no keys. `Held` of `script.Input` asks `game.holds` for each key of an action, and `packages/input` makes `Axis` and `Direction` of that, so windows count for them too. A `KeyPressed` has an unexported pointer to the actions, which `Is` asks. One without it is no action: a script has made it, it was saved, or it was a click on a `Button`. `focus.clicked` remembers those clicks for `Held`. An `Area` does not stop an action, because it can be as large as the map.

## Windows and menus

`focus.go` decides who gets the input. `game.focus` has the open `Window`, the `Menu` in use and the button selected in each menu that is shown.

- `refocus` finds the topmost `Window` and `Menu` again. It runs before the input and at the end of a step, because scripts may have shown, hidden or removed something.
- `typed` first gives a key to `steer`, which moves between the buttons or presses one. The arrows, Enter and Tab always do that, and the keys of the actions do too. If a key moves and confirms, it moves. What it does not use goes to the scripts. All keys of one update go to the window that was open when it began, so a key pressed with the one that closes a window cannot reach what is behind.
- `focus.taken` remembers the keys that went down while a window was open. `game.holds`, behind `KeyHeld`, says they are not held for anybody outside of that window until they are pressed again.
- `beside` finds the next button by the areas on the screen: the closest in that direction, with what is off to the side counting double. If there is none, it goes on at the other end.
- The pointer selects a button only when it moves or presses, so a mouse that lies still does not work against the keys.
- Nothing of this is saved. After a reload, a rebuild or a load the first button is selected again, and scripts get a new `Selected`.

`game.begin` runs at the start of every update and right after the scene has changed. It starts new scripts and delivers their messages, so `Start` has run before a scene is drawn or gets keys. Of what the scripts ask for, only removing entities is done at once; the rest waits for the end of the step. An editor that is paused does not step, so it runs no scripts.

## Editing a scene

A `scene.Edit` is one change to a scene, as plain data: `SetField`, `Rename`, `AddEntities`, `RemoveEntity`, `MoveEntity`, `AddComponent`, `RemoveComponent`, `PaintTiles` or `ResizeTiles`. `Scene.Apply` makes it and returns the edit that undoes it; if it fails, nothing has changed. `Scene.NewEntity`, `Duplicate` and `Move` work out the edits that need more than an ID. A `SetField` with an `Item` changes one number of a vector. The others stay what they are where the edit is made, so what scripts have moved does not get into the file.

An entity has two types. An `api.EntityID` says which one is meant in the engine, the editor, files and messages, where it is plain text. An `api.EntityRef` is what a script or a field points to one with, and no text fits in it. `EntityID.Ref` and `EntityRef.ID` in `engine/api/names.go` turn one into the other.

An `api.DataID` says which entry of data is meant: its `api.TableName` and its `api.EntryKey`. Scripts and fields have a reference to an entry instead, and `RefKind.Entry` turns the text of one into a `DataID`.

A type of component has an `api.ComponentName`, and a field an `api.FieldName`. That is the name of any `api.Field`, so it can also be a key of a map. An `api.FieldPath` leads to a value inside another one, through fields and items of lists: `data.Spot.At` and `With` follow it, and problems, references and the controls of tools have one. `PathTo("Levels").At(0).Into("Damage")` makes one, and as text that is `Levels, item 1, Damage`. What people call an entity is a `scene.EntityName`.

A template is an `api.TemplateRef` and a scene an `api.SceneRef`, also for the functions that place, make or start one. Where only data says what kind of thing a field points to, its text is an `api.RefName`: `RefKind.What` has the kind, an `api.RefType`, and `engine/filekind` turns the two into the path of a file. A script has an `api.ScriptName`, which is what its method `ScriptName` returns. In a tool, `api.ToolID` is for the tool, `api.ControlID` for a control or a mark with the groups that it is in, and `api.MarkName` for what the user can select: a handle, a spot or a row. Scripts know that one as `script.MarkName`. A line cannot be selected, so its name is text. Games write the other names as text in `engine/script` and `engine/gametest`, which make the values of them.

- Removing or moving an entity includes its family: everything that moves with it. Edits store the index of each member, so an undo puts all of them back in their old places.
- An entity that gets another parent keeps its place on the screen. Its `Transform` is worked out by whoever applies the edit, because in the game the parent may have moved.
- To add a kind of edit, write its `apply`, and register the type in `protocol.go`.

## Rebuilding a scene

`scene.State` is a `Document` plus an `api.Snapshot` of every script that has started, and says which entities scripts have made. `scene.GameState` has one for the current scene and one for the global scene. `game.Save` makes a `GameState` and `game.Load` runs one. `Load` makes both new worlds before it ends the old ones, so a scene that cannot load changes nothing. Stop is a `Load` of the editor's scene without snapshots; then the global scene starts from its file. If the global scene itself is being edited, it runs alone.

Once scripts have changed the running scene, it no longer has the same entities as the editor's. `world.adapt` then turns each edit into one that fits, and leaves out those about entities that are gone. While the game is in another scene, edits wait until it loads the edited one again.

## The editor connection

1. The editor listens on `127.0.0.1` and launches the game with the address in `GOMENG_EDITOR`. The game connects, sends `Hello`, with the protocol version, and waits. The editor reads the settings and the scene itself. `Begin` has the `scene.GameState` to start from. The game answers `Ready` and runs.
2. A game with an editor starts paused, unless `Begin` says that the one it replaces was playing. Paused, it draws and reloads scripts, but does not run them.
3. `Link.Update` runs at the start of each tick, so edits never land in the middle of a frame. Network work happens in goroutines beside the loop.
4. `Change` has a `scene.Edit`, which the editor has made in its own scene already. `game.Apply` makes it in the running one, passes a changed field on to its script, loads new images, and starts and removes scripts so that they match the scene. If that fails, the game sends `Refused`, and the editor takes the edit back.
5. The game sends the selected entity's `EntityState`, with script fields read from the script itself: when it has changed, at most ten times a second, and once more after each message from the editor, which can have dropped the last one. While the editor stands still, changes wait.
6. `Scripts` has the names of the scripts and says what is wrong with them, each time that changes.
7. `Others` lists the entities that run but are not in the editor's scene, and names the current scene if it is another one. It is sent when that changes, at most ten times a second.
8. `Log` has what the game logs. `editorlink` makes its `logHandler` the default for `slog`, and sends at once, so that the last messages before a crash arrive.
9. `Show` asks for a `Picture` of any part of the scene at any size, see below. `Measure` asks how large the scene is, and `Measured` has its `scene.Extent`.
10. `Pick` asks what is at a point on the game's screen, and `Picked` answers with a `Placement`: where the entity is on that screen, where its parent is, and what it covers. That is all the editor needs to drag it.
11. `ShowPreview` asks for pictures of an entry of data by itself, and `PreviewPicture` has one, or says why there is none. Each window of the editor has a preview with an ID of its own. The scene needs none, because only the main window shows it. See [Previews](#previews).
12. `DrawThumbnail` asks for a small picture of a model or a template, and `Thumbnail` has it. See [Thumbnails](#thumbnails).
13. `UseTool` lets a tool of the game act, and `ToolUsed` has its answer. `Touch` and `Touched` are about places under the pointer. See [Tools of a game](#tools-of-a-game).
14. When the connection is lost, the game quits.

`editedGame` in `window.go` runs a game that has an editor. Its window shows only while it plays, and closing it pauses the game and sends `Paused`. The window takes the focus when it shows, except in a game that replaced one that was playing: the user has just saved a file in another program. That one floats for a moment to get in front.

### Pictures

- `editedGame.sendPicture` draws the scene into an image of its own, at the size of the panel, whatever the game's resolution is.
- A picture is sent when the last one may be wrong: after every message from the editor, after new scripts or images, and after every tick while the game plays, unless the scene stands still. `Link.WantsPicture` decides.
- `StandStill` says if what the editor shows stands still. The scene then sends no pictures of what only moves, and `WantsPreviews` gives every preview the speed 0, as its pause button does. `shared.followFocus` in the editor decides: when no window of the editor has the focus, unless the user has chosen `update-unfocused`. `Run` in `editor/ui/window.go` asks all windows at each event about the focus, so going from one to another changes nothing. The session tells each new version of the game.
- The game never waits for the editor. There are two buffers for pixels, and without a free one the picture is left out.
- While pictures follow each other closely, they have at most `movingPixels`. When the scene has been still for `stillTime`, one of the full size follows.
- `protocol.Conn` writes the pixels right after the gob message, as they are. That is four times as fast as gob for a 4K picture.
- `Show.Look` says which part of the scene the editor wants: the point in the middle, and how many pixels of the picture one pixel of the game's screen has. `picture.draw` in `picture.go` draws any part at any scale, for the scene and for previews. `Picture.Corner` and `Picture.Scale` say what was drawn, and the panel uses those for the mouse, so both always fit what the user sees.
- `Show.Eye` is the editor's own camera in 3D. With one, `game.drawFor` draws only the 3D world, without fog, and a grid. `Picture.Eye` returns it, as `Corner` does.
- `Picture.Scene` and `Picture.World` are the matrices from the scene and from the 3D world to the game's screen. With them, the editor finds the place that the pointer is at. `Matrix3D.On` gives it for a plane, such as the ground.
- For a 3D entity, `Placement.Outline` has the lines around it, made by `game.Outline`. The editor only draws them.
- Each picture has the `Placement` of the selected entity, so the outline always fits the picture.

With `GOMENG_WINDOWLESS` set, a game with an editor runs its loop without a window and draws nothing. The slow test of `editor/session` uses that, so it cannot catch faults in drawing or in showing and hiding the window.

## The editor

- `session.Workspace` has the open project and remembers the recent ones, in the folder for state of `session.Folders`. `Open` checks that a folder is a game before it closes the last one.
- `session.Session` lives as long as a project is open, and a `game` as long as one process. `Session.run` is the only goroutine that starts and replaces games: it builds, launches, and waits for changed code, the end of the game or Run.
- To replace a game, the session launches the new one, gets the old one's state with `Save`, sends it in `Begin`, and ends the old one when the new one is `Ready`. Edits made in between are sent to the new one afterwards. If any step fails, the old game stays.
- Every change calls `changed` with a complete `View`, one at a time and in order.
- The session's scene is the one in the scene file, plus the user's edits. `View.Selected` is the game's live state, or comes from the session's scene when there is none. A state from before an edit that adds or removes components is ignored, so that no edit lands on the wrong one.
- `document.go`: a `document` is something that is edited and has a file of its own: a scene or template (`sceneDocument`) or the data of one type (`table`). A document has unsaved edits when what it would write differs from what was last loaded or saved, so undoing all the way back counts as saved. `Save` writes all that have, each to a new file that then takes the place of the old one. If something else has changed one of these files, it writes none and returns `ErrChangedOnDisk`, until it is told to replace them.
- Four times a second, the session compares the files with what it last read or wrote. A changed file is loaded if its document has no unsaved edits. Otherwise the view says so.
- `scenefile.go`: `open` has the scene that is shown and all others with edits, also saved ones that undo can still reach. `opened` returns one of them or reads the file, and `closeUnused` drops those that nothing needs. The game only has the one that is shown, so edits to others are not sent to it. `learnComponents` takes the components of packages from the `Types` of the game: fields that the file does not have get the values of a new one, which is no edit. `View.Told` is false until then.
- `history.go`: what the user does at once is a `step`: a list of `documentEdit`s, each for one document and with its undo. Steps are in `past` or, once undone, in `future`, so there is one history for all scenes and all data. What does not fit is looked for after all edits of a step, because those to several tables may only fit together. A step that cannot be undone now stays where it is. Loading a document again removes only the steps about that document, and earlier ones that cannot be undone without them. `Undo` and `Redo` return the `Place` that they changed, and the window goes there. A step about another scene opens that first.
- `workbench.go`: a `Workbench` is a window's side of the session. `OpenEntry` makes one that owns an entry and the parts that only that uses; the main one, which a `Session` has the methods of, owns everything else. `mayChange` says if a workbench may change some things. `do` and `travel` ask it before anything else, `ShowPreview` and `UseTool` for what is only tried. An edit in another workbench than the main one also takes what it changes, if that is free.
- Undo in a workbench takes the newest step about something it owns, see `Workbench.last`. It stops at the step that made its own entry, which would close the window. A step that is also about something of another waits until that is closed. `inOrder` keeps the steps in the order in which they were made, so closing a workbench has nothing to move. Steps can therefore be undone in another order than they were made: a place in a list that is not there any more is the end, and `missing` keeps an undo from bringing back a reference to what another workbench has removed.
- Each workbench gets a `View` of its own: `complete` adds its undo, its problem and `Table.Locked`, which says what others own. If its entry is gone, the session closes it and calls `Output.Gone`.
- What a step changes in the open scene goes to the game as one `Change`, with `scene.Together` if it is several edits. So the game makes all of it or refuses all of it: `game.Apply` checks only when the last part is made, and `game.change` knows how to undo each. If the step also changed data, `takeBack` sends all data again.
- Until a game is replaced, `changes` keeps the order in which it was told of edits to the scene. When it refuses one, `takeBack` undoes every edit to the scene since, leaves that step out, and makes the others again where that still works. The game cannot refuse edits to data, so those are never in there: `EditData` checks them first, with `data.Check` and the types that the game has sent. It takes the place where the user is, which can be another entry than the one that changes.
- `gamedata.go`: the tables in the `View` have everything that the window needs of a type: its fields, the values of an empty entry, what does not fit, and why it is read-only. That is when the file cannot be read, when the game has no such type, and before any game has run. A table whose file cannot be read keeps its last entries, and is never saved.
- `startMoving` copies the data for a game that takes over in the same moment from which edits are kept for later. If the data changes after that, the new game gets all of it again before it is in charge.
- `uses.go`: an entry, a scene or a template that is used cannot be deleted, also not by undo. The scene that a game starts with is used by the settings, so it needs no rule of its own. `Uses` finds every reference in the data, the open scenes and the files of all others. For a file it keeps the answer until that, one of its templates or the types change. `large_test.go` measures this in a game with 200 scenes, 200 templates and 5000 entries. It sees only fields that have a shape. `RenameEntry` changes them all in one step, with `data.Redirect`, and opens the scenes that have some. Running scripts still have the old key, so such a step `restarts` the game. The uses of an entity are in its own scene or template, which `Target.In` names.
- `lacks.go`: an entity that is used cannot be deleted either. What goes with it, and parts of a template that scenes use, are not in the edit, so `take` compares all references to entities that are not there (`lost`) before and after the step, and undoes the step if there are more. A reference that is deleted together with its entity does not count. `lacks` says which entities get a mark, and is worked out again only after something has changed (`forgetLacks`).
- `parts.go`: the parts of an entry are the entries in its lists of references, at any depth, that nothing else uses. `DuplicateEntry` can copy them too, and `AddPart` makes another one.
- Entities from `Others` are in the `View` with `Running` set. The window shows them dimmed and read-only; `treeNodes` groups them by scene, and those that scripts have made by name.
- `scenes.go`: the game's scenes are the files in `scenes/`, and its templates those in `templates/`. Deleting one is a `fileEdit`, a step that takes a file away or brings it back with its unsaved edits. A template is opened and edited like a scene, except that new entities move with the one at the top. `OpenScene` lets the running game load another. A new version of the game goes on with the open scene, unless the settings now name another start scene and the last one was open.
- `entities.go` has what the user does to entities: `Add`, `Move`, `Duplicate`, and what ties them to a template. Each of those asks the scene for an edit and makes a step of it.
- `placing.go` makes scenes follow their templates: a `sceneDocument` remembers the template files that were read for it. Templates with unsaved edits count as they are in the editor (`gameFiles`), but the game only has the files. When one changes, `refresh` writes the scene to memory with its unsaved edits and reads it again, and the game starts over, paused. Steps from before that are `outdated`: they bring back values of the old template, so the scene is refreshed again after them. If the components of an entity have changed, the steps are forgotten, because an edit names a component by its index.
- `pictures.go` passes on the pictures and the answers to `Pick`. They do not go through `View`, which would be too slow for 60 a second.
- `workspace.go`: `Create` makes a new game but does not open it. The workspace remembers where it went, for the next one.
- `export.go`: `Export` takes the files as they are on disk, so the window asks about unsaved edits first. `Close` waits for it.
- `ShowEntry` is kept, like `ShowPictures`, and sent to every new game.
- `Preview` makes an edit in the running game only. Dragging uses it, and ends with an `Edit`, so a drag is one step in the history.
- If the game cannot load a scene, it is `behind`: it still has the last one. Then every edit makes it load the whole scene again, so that an edit can repair it.
- `builds.go`: where the binaries of games go, in the user's cache directory. Each editor has a folder there with the ID of its process, and removes those of editors that no longer run. `Cache.Clear`, for the button in the settings, also removes everything else in `gomeng` there, but not what the editor remembers, which Windows has in the same folder.
- `declared.go` has the list of all settings of the editor: name, start value, meaning, and the files that each may be in. A new setting goes there. The files are `places`, and a later one wins: `config.toml` of the user, `.gomeng/editor.toml` of the game, and `editor.local.toml` next to it. `readPlace` is the only way that values get out of a file. It leaves out what is not declared, has a wrong type or is in the wrong file, and `Problems` returns that for the log and for `gomeng config`. The command that opens code may only be in the user's own file, because whoever makes a game must not choose what runs on the computers of others. Names with a `*` are families, such as the panels of each workbench; their start values are with the workbench.
- `settings.go`: `Settings` gives the window and the session what counts for a game, and writes what the user changes. The local file gets only what differs from the files before it. Files in `.gomeng` are written anew, but one with a mistake is never replaced, and what is not declared stays in it. The session keeps which scene is open and, in `names.go`, what scenes are listed under; the window keeps the rest.
- `folders.go`: `UserFolders` returns the folders of the user for settings and for state, by the rules of each system, and the first time copies what older versions had elsewhere. The sign for that is that `recent` is missing. In `config.toml`, which people write by hand, `setLine` changes one line. It reads the result, and refuses if anything else has changed.
- `log.go`: a `Log` keeps the latest 1,000 lines and lives as long as the editor. What the game logs with `slog` comes as `protocol.Log` messages, with the script and entity. Everything else it prints, and Go's report of a crash, is read from its output. Both go to the terminal too.
- The window turns a `View` into FluidUI properties, and the widgets follow those. User actions go straight to the session. Three types, each inside the next, have them: `shared` is what all windows of the editor have together, such as the session and what it says about the project; `workbench` is one window; and `model` is the main one, for the scene. What another window could use takes a `*workbench`, not the `*model`.
- `workbench` in `workbench.go` is an inspector, a preview, tools and a text field that the user is in, and does not know what it is for. A window registers that: `setSurface` has what is in the middle, `addPanel` a panel, and `addCommands` a menu of the menu bar. `model.register` in `main_workbench.go` does so for the main one, and also sets the few functions, such as `keyDown` and `others`, for what does not fit those.
- `entryWorkbench` in `entry_workbench.go` is the workbench of an entry, which `model.openWorkbench` opens. It registers the preview as its surface, and a panel with the inspector. Without a preview, the inspector is in the middle. Its `workbench.session()` goes to a `session.Workbench` of its own. Whatever closes it goes through `model.closeWindow`: the user, the session when the entry is gone, `mayLeave` and `switchTo`. What needs a question, such as saving over a file that has changed, brings the main window to the front, which has the dialogs. All windows run on one thread on macOS; `finishAllTyping` counts on that.
- `own_workbench.go` has the panels that a game registered for such a workbench. `registerOwn` puts them before the inspector, the files and the log, and the order decides where each starts. If there are any, the place with the inspector starts hidden, and `register` in `entry_workbench.go` opens it when the window shows another entry, which only the inspector can. `showOwnPanels` gives each panel its rows, out of the answer for one `toolbox` that `stays` open. The tool of a field that a panel shows opens beside it. `Settings.LayoutOf` keeps where the panels are, by the name of the workbench. `followCommands` turns the commands of the game into a `command` each, without a shortcut that the editor needs, and `useCommand` runs one with `api.ToolCommand`.
- What another window owns is locked. `whyReadOnly` says so for an entry, and the form, the grids, the gizmos and the tools ask it. The session refuses such edits by itself, so this only decides what one sees.
- Which system it is comes in with `Outside.System`, so `editortest.RunOn` can test the keys of each.
- `menuBar` makes the menu bar of one workbench. `shared.showMenu` puts the one of the window with the focus in place, whenever a window gets the focus or a new one opens. It only gives a signal, and one goroutine sets the menus, so an older one can never come last.
- Every element that code finds again has an `elementID`, from `elements.go`. It is a constant next to the code that makes the element, or that of a row or another element with a part added. A gizmo has that of the row of its field. FluidUI takes text, so an ID becomes `string(id)` where it goes there. The nodes of a tree have IDs of their own, such as the ID of an entity, and are text.
- A `command` in `commands.go` is something the user can do, has a `commandID` from the list in `commandids.go`, and is registered once in `commands`, for the kind of `thing` that it is about: the whole window, an entity, an entry, a row of a list, a field in the inspector, or something in the project. `things.go` has those kinds, and what must be true to change one. A thing without its last part is the empty space where one can be added. A `verb`, such as `deleteVerb`, is the name and shortcut that commands for many kinds share. `do` gets the thing as an argument and never asks what is selected. `can` says why it cannot be done now, which makes it grey in menus. `stays` marks what Undo does not take back; such a command asks for something first.
- Menus, buttons and shortcuts are all made from the registry: `commandMenu` is the menu of a right click, about what is below the pointer; `buttonsFor` makes the buttons above a list; `menuItems` has what is in the menu bar; `pressed` finds the command of a key. The last two are about `inQuestion`: what has the focus, or else what is selected. `meant` puts a command for that thing before one of the whole window or of the game's workbench. Plain keys count only while a list or a surface has the focus. `perform` does a command or shows why it cannot be done. On macOS the menu bar gets shortcuts first, elsewhere `pressed` does.
- `shortcuts.go` is the only place that knows which key the main key is and what systems call keys. A `shortcut` may not be one of `ofTextFields`, the keys that text fields use on any system.
- Two tests go through the whole registry. `TestNoTwoCommandsHaveTheSameShortcut` is about the keys, and `TestUndoTakesBackEveryCommand` does everything to every kind of thing and undoes it. A new kind needs a name in `export_test.go` and a menu in `inMenuOf`.
- `panels.go` has the three panels around the middle. A `panelView` from `addPanel` works in all of them, and the order decides which ones are there from the start: left, right and at the bottom. `also` adds views that come and go, one for each table. A view is made again when it comes to a panel, so what must stay is in the workbench. `session.Layout` says which view is where, by its `session.ViewName`, and `fill` makes the panels follow it. FluidUI divides the space in percent among what is visible, so `resize` sets the sizes again after every change. The edge below the preview in the inspector works the same way, and `Layout.Preview` is its place. While an edge is dragged, `letEdgesPass` makes what is around it `Inert`, because a surface below the pointer would take the drag.
- `files.go` has the `fileBrowser`: the files of a game as cards, with folders and a search. In the main window, `cardThing` gives the cards of sheets and templates the menu that those have elsewhere. `filesPane` is one of the views, and also has sheets and templates, as if those were files. It gets `asset`s, see `reference.go`. What is in no folder, such as an entry or a scene, shows only when its own kind is asked for, so it is never among all files. The session lists the files itself, in its own `files.go`, so that this works while the game does not compile. `hasThumbnail` says which kinds have a picture; the others, and those without one yet, show an icon. The bitmaps are small, because FluidUI keeps every one in memory. See [Thumbnails](#thumbnails).
- `reference.go` has all that a field can refer to. An `assetKind` is the entries of a table or the files of a kind, and `referredBy` reads it from the `api.Shape`. An `asset` is one of them, named as the field has it. `workbench.assets` lists those of the game. A `referenceRow` shows one as a button. The `assetPicker`, one for each window, is a dialog around a `fileBrowser`: `ask` takes a `choice`, which says what is chosen now and what to do with another. The inspector, the cells of an `entryGrid` and the fields of tools all ask it. `pictureOf` finds the picture of an entry, from its values and what counts without them. `api.PixelFont` is no file of the game, so only the picker adds it.
- `entitypicker.go` is what the `assetPicker` shows for entities: the tree of the open scene, with a search. `takeEntity` in `reference.go` lets an entity of the list be dropped on the button of a `referenceRow`. For that, the list selects when the mouse button goes up, so that the inspector still shows the field during the drag.
- `links.go` has what the inspector shows of a placed template. The mark of a value hangs on its `field`, because rows are made again when their keys change, and Tab would lose its place.
- `placing.go` adds what is dropped on the scene. `spotAt` turns a point on the screen into a `session.Spot`, `OnScreen` or `InWorld`, and `Session.Add` turns that into a position below the parent. The entity and its components are one step.
- `pictures` in `pictures.go` shows the newest picture in a surface with a `fluidui.VideoPresenter`, which reuses one texture. FluidUI keeps every `Bitmap` in memory, so those would fill it. `looking` is made of it.
- A window draws a frame only when the user does something in it, when something in it moves, or when it is woken. `inFrames` in `window.go` lets a surface look in each of those frames if it has to be painted again; all five surfaces use it, and only an open sheet says that it moves. FluidUI would draw the window 60 times a second for ever for a surface with an `Update` of its own. So what changes on another goroutine calls `workbench.wake`: `pictures.replace` for a picture, `setRows` for all that a view of the session or the answer of a tool changes, and the thumbnails for every window. `editortest` draws frames by the same rule, and `Editor.Frames` counts them.
- `looking` in `look.go` is what `scenePanel` and `previewPanel` have in common: a `sceneView`, with the look in 2D and the eye in 3D, the grips on top, and the keys and drags that change the view.
- `previewPanel` in `preview.go` shows the entry that `workbench.preview` names, above the inspector, or in the view `preview` if a panel has that. In the workbench of an entry it is the surface. It keeps a view for each table. `begin` works out the first view, also from the gizmo whose field has the focus. `workbench.tryOut` makes any edit a try: with it, gizmos and the curve editor show a change during a drag.
- `tools.go` has the panel of an open tool, see [Tools of a game](#tools-of-a-game). A window can have several, and each has a `toolbox` that keeps what is asked and what came back. For each, `nextTool` sends one thing at a time, and drops tries that are overtaken by newer ones. `toolAsked` has all that a tool can look at, also the types, the data of other tables and the number of entities. When any of it changes, the tool is asked again. `toolmarks.go` draws the lines, spots and dots of all of them, makes a gizmo of each handle, and has what the user draws. A handle on a plane has none while `Matrix3D.Facing` says that too little of the plane is seen, as for the ground. One of `HandleAlong` is a `gizmoAlong`: a single arrow of those that move an entity in 3D, drawn and dragged by the same code, so it has none either while its line leads to the user. For that, `toolSpace.at` makes a flat world of a 2D surface. A plane with `Facing`, from `script.FacingPlane`, has its axes only here: `toolSpace.placed` turns it to the user with every look at the marks, and gives lines on a plane their places, so that all other code gets marks that are in the world. So turning the view does not run the tool again. Right and up come from `Matrix3D.RightAndUp` of the picture, and a test in `engine/space` compares them with those of a picture that is turned to the camera. A drag sends them along, for the other handles that are selected. While a handle on a plane is dragged, it is drawn on the plane from when the drag began, because what it changes can turn that plane.
- `scenePanel` in `scene.go` draws the selection on top, and turns the mouse and arrow keys into `Preview` and `Edit`.
- `releases_darwin.go` makes a window hear that a key is up while Command is held, until Wails does. `workbench.holdView` is the one place that begins and ends holding Space for a view; it also ends when the window loses the focus.
- `code.go` opens scripts in the user's own code editor, and has the settings dialog, with the command for that and `update-unfocused`. `session.Session.ScriptCode` finds the type of a script in the code, `session.CodeIn` a line that an error names, and `OpenCode` starts the command.
- `snapping.go` has the steps where places stop. `snapping.of` returns the one for an entity, in what its position counts in: the game sends its unit with every picture. `session.Settings` keeps the steps for each game.
- `view.go` has what all views share. `viewControls` turns gestures, keys and the buttons in the corner into calls of a `viewed`, which the scene and the sheet editor are. A `flatView` is a view of something flat: without a `look` of its own, all of it is shown. A pinch reaches only a `PanZoom`, so there is one behind each picture. FluidUI does not tell a surface that Shift is down at a press, but it does tell a widget with `OnPointer`, so a `glass` over the scene and the preview hands on a press and the drag after it. Where the pointer rests with no button down, the glass looks up in each frame of the window (`inFrames`): a custom element that takes pointer events makes FluidUI paint the window again and again for as long as the pointer rests on it.
- `turning.go` has the zones that decide where a turn stops, for the ring in 3D and the round handle in 2D. A `dial` hides the difference between the two.
- `gizmos.go` has the gizmos: what each looks like, and what a drag makes of its value. A `gizmo` is a value, and its `grip`s are the parts to drag. `model.gizmos` returns those of an entity, and `workbench.entryGizmos` those of an entry of data and its blocks. Which fields have one is in their `FieldShape`: from the tag for a script or a component of a package, and set by the catalogue for the `Size` of the engine's components. `api.GizmoSize` is in units inside the entity, and `api.GizmoPixels` in its pixels. `FieldShape.Around` names the field that a size is around, and both then count inside the entity. The gizmos of a component that is not handled are `faint`, without grips to drag. The geometry that depends on parents, cameras and projections is in the methods of `protocol.Placement`, and for a `Transform3D` in those of `scene.Frame`, which is in its `Outline`. `gizmos3d.go` has the grips for that, and the arrow keys. What is flat in the 3D world uses those of 2D: `Placement` then goes by the planes in its `Outline`. `gripped` in `grips.go` draws them and handles the mouse, for `scenePanel` and `previewPanel`. In a scene, a drag is a `Preview` for every new value, and one `Edit`. In a preview it is only one `EditData`, because new data can start the preview over.
- `handled.go` keeps which component of the selected entity has the handles. `model.handle` gives them to one: from `clickHeader`, and from `handleFocused` when anything in its rows gets the focus. `followHandled` finds it again in every new state. The header with `handledFill` is bound to `handledHeader`.
- `sections.go` does the same for the sections of a tool. `toolbox.section` is the ID of the selected one, from `clickHeader` and `sectionOfFocus`, and stays when the tool is asked again. `sections.isFaint` says which marks are faint: those in a section that is not the selected one. While none is selected, or the selected one is gone, no mark is. A `sectionRow` is its header, and both kinds of headers get their color from `tinted`. What the user selects on the surface goes through `chooseMarks`, which leaves rows alone that have no mark.
- `overlays.go` has the switches for [overlays](#overlays): commands for the menu View > Overlays, made anew when the game has others, the button in the toolbar and those in the headers. A command with `is` has a check mark. `session.Overlays` is what the user chose. The session keeps it in `editor.local.toml` and sends it to every new game.
- `look.go` has the views of scenes, one `sceneView` for each file: a `flatView` for 2D, and a `scene.Eye` for 3D. While the game plays, or with **2D** chosen, there is no eye, and the game's camera shows the scene.
- `tiles.go` has painting. A `brush` in the model is what the user paints with, and `scenePanel.paintWith` gets the mouse while there is one. Cells are shown with `Preview` as they are painted, and the whole `stroke` is one `Edit`. The `palette` is a surface that draws the sheet itself. `showEntity` shows the rows of a map as its size, and its groups as those of the tile in the brush.
- `project.go` has the project view. `model.inside` says which of its two lists shows: `projectList` with everything in the game, or the `entityTree` of the open scene. While a table is in the middle it is always the first. `projectList.open` is for a click, which only brings a scene into the middle, and `enter` also shows its entities. Whatever else goes somewhere, such as the finder and **Back**, uses `goTo`, which enters.
- `projectNodes` makes the list from the `contents` of the game. `session.Names` says what scenes and templates are listed under, from `editor.toml`; `section` turns that into a tree. A name that does not exist becomes a group, and what is under itself, after a merge for example, goes to the top.
- `newscript.go`: the name of a new script is typed in the place of the button Add component. `session.Session.NewScript` makes the file, and remembers in `awaited` which entity gets the script. `giveAwaited` adds it when the game says that it has loaded the script; if the game says that scripts have a mistake, ends, or takes longer than `scriptComesWithin`, nobody gets it any more.
- `making.go`: something new is a `making`, and has a row in the project list before it exists. The name is typed in a `rowNameField` that lies over that row, because a FluidUI tree has none. `finish` makes it, also when the user goes on to something else. `projectList.register` has the commands for what is in the list, and `thing` turns a node into what they are about.
- `places.go`: whatever goes somewhere calls `visit` with a `session.Place`. It remembers in the `trail` where the user was, for back and forward, and what was selected there. `goTo` only goes. The path above the middle is there too.
- `finder.go` goes to anything. It lists everything when it opens, ranks the names itself with `bestMatches`, and gives the FluidUI palette only the best ones. What was open last comes from the trail. While it is open, `model.show` lets it `refresh`, which keeps the highlighted row or takes the one in its place.
- The finder also does commands to the highlighted row. `perform` is the way in for all of them: `key` calls it for the window, and `workbench.performOver` for the menu bar, which gets shortcuts first on macOS. `shortcut.overText` turns a plain key into one that works while a text has the focus. `legend` makes the line with the keys out of the same commands. Tab puts the commands of the row in the same list, and `goBack` returns from there. Nothing can be asked on top of a dialog, so `model.ask` lets the finder `stepAside`, and it is back after the answer.
- A command that needs a name `takes` it, such as Rename. Its `do` puts a field where the thing is listed, and `named` gets a name that is typed already. The finder calls only `named`: `askName` makes a field of its search. New scenes, templates and groups get their name in the project list instead, so the finder closes for those.
- `kinds.go` has the icon and colour of each kind of thing, such as scripts. That of a component is in the catalogue, by the name that Lucide gives it: `EngineTypes` says it for those of the engine, and `script.WithIcon` for those of packages. Without one, it is a box. The colour says if a package brings the component. A FluidUI tree has one colour for a row, so `inkIcons` paints over the icons.
- `entityTree` in `tree.go` handles searching, renaming and dragging in the list. A name counts when its field loses the focus, and `finishTyping` makes it count too. `matching` keeps what a search finds. `place` turns the row under the pointer into the new parent and the sibling to come before.
- `afterSaving` does something that would lose unsaved edits, such as opening another project, after asking about them. `mayLeave` does the same for closing the main window, and closes the others with it.
- `shared.session()` is the open project's session, or `noProject`, which does nothing. `switchTo` replaces it. `workbench.session()` has only what every window may do, the interface `work`; `model.session()` has all of it.
- `followEnd` in `log.go` keeps the log at its last line, unless the user has scrolled up.
- `editor/ui/editor.theme.json` sets the colours and the sizes of controls; `theme.go` has the few sizes a theme cannot set.
- The inspector is a column of `row`s, which say only what kind of control to show. The values are in a `field` with the same key, so rows are rebuilt only when the entity's shape changes.
- `form.go` fills the inspector, from the selected entity or, while a table is open, from the selected entry. A `rowSpec` says what a row shows and which function makes its edit. The control depends on the `api.Shape` of the field where there is one (`kindOfShape`), because a decimal number can look like a whole one. The shapes come with the types of the game or, for components, from the catalogue in the `View`. Without one, as for a script that the game does not have, the row goes by the value (`kindOf`). `optionsFor` makes the menu of a choice. `row.clears` says that a value can be taken away, and `fieldMenu` then puts the menu with **Clear** around the row.
- `components.go` is the dialog of Add component. `addablesOf` makes the list of what there is from a `session.View`, group by group, whenever the session tells of one, so the dialog also follows the game while it is open. The `componentPicker` closes when the `addRow` that has opened it is gone, as its entity is then. Its keys stay in the search, and highlight a card. It shares `cardArea`, `cardElement` and `hasWords` with `files.go`.
- `comments.go` shows what the code says about a field, a component or a script while the pointer is on its name: `explained` for a name in a form, and `titles` for the columns of a grid. `componentComment` finds that of a component or a script. FluidUI only has a tooltip for what takes the mouse, so both give presses on to what is there without them. `describedAs` gives the same text to the control, for screen readers.
- `dataTable` in `table.go` is a table, in the place of the scene (`model.data`) or in a panel. Each has a selected entry of its own. `model.table` and `entry` are the last ones that the user clicked, which is what the inspector, commands and shortcuts are about; `lookAt` sets them, and `showing` returns the `dataTable` that shows a table. The table itself is an `entryGrid` in `grid.go`, which works for anything with entries and fields. It is a `fluidui.DataGrid`, which gets a few things done to it: it is as wide as its columns need, inside a `ScrollArea`; `keepOrder` puts its columns back in order, because it edits the wrong cell otherwise; its footer is hidden; and it always gets a layout, because without one it crashes when a screen reader asks before the first frame. Starting values are painted over the empty cells by `paintCell`. `fill` deselects before it changes the rows, because the grid crashes if the selected one was the last and is gone. A grid keeps its columns, so a type with other fields gets a new one.
- `sheetEditor` in `sheet.go` is below the table of `sheets`. So `workbench.elsewhere` keeps the inspector of that window from showing the animations a second time. It has a second `entryGrid`, for the animations of the selected sheet: `sheetIn` makes a table of that list, with the place of each as its key. All changes to an animation, also a drag over its frames, are one `data.SetField` with the whole list. The frames and what plays come from `api.Sheet` and `api.Sprite`, so the editor shows what the game will.
- `inWords` in `words.go` writes the name of a field as people read it, "End Color" for `EndColor`: in forms, tables, menus and beside gizmos. Paths, files and edits keep the name of the Go field, and so do errors that the game sends.
- `form.addField` adds the rows for any value, however deep it is: a line for what fits in one, a list, blocks, or the fields of a struct one by one. The inspector and `t.Field` of a tool both use it. It goes by a `target` (`targets.go`), which is an entry or a script, and a path into that. `data.Spot` in `engine/data/path.go` knows what a path leads to: the shape, the value and what counts without one. `changeAt` makes the edit: it reads the target again, puts the new value where the path leads to, and sets the whole field. So everything inside a field is one `data.SetField` or `scene.SetField`, and one step to undo.
- `itemList` in `items.go` is a third `entryGrid`, inside the form, for every list that is not of words or blocks. Its table has a row for each item, with the place as the key. `itemTable` makes it for structs, and with one column for anything without fields, such as numbers, files, or references in a script. A new row is a copy of the last one, or in an empty list of what a new entry has there. `refTable` makes it for references in an entry: the reference, and then the fields of the entry, so a change to a cell goes to that entry. What does not fit in a cell is in `itemList.below`, for the selected row: these are rows of a form again, so a list can be in a list. The workbench keeps the `itemList` of a row, so that its selection survives when the form is built again.
- `numbers.go` lets the user drag any number in the inspector. A press on a field without the focus is a `numberDrag`, until the button is up. If the pointer did not move, the press is given to FluidUI again as a click in the text. The values go through `workbench.tryOut` and end with one change, as for a curve. Meanwhile `workbench.cover` lies over the window, because a surface below the pointer would take the drag. The limits are in the `FieldShape`s, which `game.check` goes by too. A number with a lowest and a highest value also has a slider: `sliderOf` says where it begins and ends, and a drag of its knob is a `numberDrag` too. The session refuses data outside the limits. For a script the field itself does (`strict`), because nothing else checks it.
- `curves.go` has the editor for a curve. A `curveEditor` takes a curve with `show` and gives a new one to the function `change`, so it does not know about forms or data. A `field` with a `curveRow` has one. During a drag, `curveDrag` has the curve as it would be, and the view of when it began, or the point would run from the pointer.
- `colors.go` has the `colorRow`, for every field whose `Shape.Color` is set, and paints the swatch, also in the cells of a grid. A `shade` is a color with the hue and saturation that the user had, which a gray, white or black cannot say.
- `colorpicker.go` has the picker. There is one in each window, and it is an element of our own on top of everything, next to the swatch: a popover of FluidUI would close when a number in it is dragged. The square and the strips are FluidUI's, and the numbers are `field`s as in any row. A `colorSpot` is where the color is, a `field` or a cell, so the picker does not know about forms or data. `held` is what there was before a drag, which goes through `workbench.tryOut` and ends with one change, as for a number. While it is open, `workbench.cover` takes the clicks next to it. `colorWay` says how the numbers are written, in all windows, and `session.Settings` keeps it for each game.
- `blocks.go` has the rows for blocks: a `blocksRow` with the menu, and for each block a `blockRow` and its fields. `editBlocks` starts from the list as it is at that moment, because a `field` and its edit outlive the rows they were made for. `whileKind` drops an edit to a block that has become one of another kind. Row keys have the place and the kind, so a field keeps the focus when a block of the same kind takes that place. `Table.Types` is there to look up the kinds.
- `findUses` runs when another entry is selected or the data changes, which takes about 5 ms in a game with a dozen tables. The rows under **Used by** and the questions come from what it found. `follow` goes to a place.
- `sprites.go` has the `spriteRow`, for the component `Sprite` and for fields whose `Shape.Sprite` is set. It draws the picture itself, from the image that `spritePictures` keeps for each sheet. A `pictureFile` in `picture.go` is asked to load whenever it is painted, and reads the file again when `shared.writtenAt` gives another time for it: that is `View.Changed`, so painting never looks at a file. The `spritePicker` is the dialog behind it: it lists the animations and frames of all sheets, the one in use first, and at most `mostSprites` of them. A choice is one edit, which leaves the `Direction` as it is.
- While a text has focus, its `field` holds back live values. `workbench.keyPressed` sees keys before the text field does, and handles Escape, Up and Down there.

### Measuring the editor

`cmd/profile` opens the real editor on a copy of `cmd/profile/testdata/game`, in a temporary folder that also has the settings. Its `situations` are those of [plan 066](plans/066-a-light-editor.md), with their targets.

- It runs itself a second time for the editor, because on macOS that never returns. The first process removes the folder, however the second one ends.
- `ui.Driver` in `driver.go` is all that the editor has for it: a program that plays, selects and opens workbenches in place of a person. The pointer goes through the windows then, and only `Window.SetFocused` counts for the focus.
- `settle` waits until the editor and the game take as much as a moment ago. A situation with a window that is covered is not judged, because the system lets that draw less.
- `processorTimes` has the times of the two processes. It works on macOS and Linux.
- The game has its engine from this folder, so the editor watches the code of the engine as well, as with `mise run editor`.

### Testing the editor

Two things can be replaced from outside. `session.Launcher` builds, starts and exports a game: `session.FromSource` does so with the Go tools, and `session.Games` is the function that returns one for a folder. `ui.Outside` is what `ui.NewWindow` gets of the computer: the folder that the editor remembers things in, `Games`, `NewGame`, the `Cache`, the dialogs for folders, the file manager, sound, quitting, and `OpenWindow`, which shows a `Content` in a `SystemWindow`. The main window is opened with that too.

`editor/editortest` gives both of them its own, and the rest is real: the content of the window, the session, and the protocol, over a connection in memory. `Game` holds a real scene and applies edits with the engine's own code, but it draws nothing: its pictures are empty and say where things are. `TestGameIsLikeARealOne` takes the same steps in it and in a real game. When a test needs the fake to do more, that test is where to compare it.

- `Run` opens a copy of a `Project` on fake time, with `testing/synctest`. After each step, `settle` goes on until neither the editor nor the game has anything to do, so no test waits. A test that is about time uses `Wait`.
- A test finds things as the user does, by the name that is on the screen or that a screen reader says, never by the ID of a widget. A thing without a name gets one with `AccessibleName`. FluidUI's accessibility tree has no icons, so the library adds those with a tooltip. Other icons, and what is only painted, cannot be tested this way.
- A `Target` is something to point at: a name, or `At` in the scene, `InWorld` in 3D, `InPreview`, `Point` on a picture and `Before` in a list.
- A `Scope` is a part of the window with everything that a user can do there. `Panel`, `Dialog`, `Entity`, `Table` and so on call a function with theirs, and fail the test if there is no such thing, or more than one.
- A test is in the main window. `Window` and `EntryWindow` in `windows.go` go to another one and back, and all that the `Editor` does is in that one meanwhile. All windows go on all the time. Keys go to the window with the focus, so pressing one from another fails the test.
- What should not happen is counted: `Frames` of a window, `Game.Pictures`, and with `Scope.Remade` what is made again although only a value has changed.
- A failure prints the steps so far, what is on the screen in each window and the last messages of the protocol.

**A new kind of thing** gets a file of its own, with a struct that has a `*Scope` in it and the methods that only it has. The method of `Editor` that opens it finds it, fails if it is not there, and calls the test inside `enter`, which puts its name in front of what fails. `sheet.go` is a short one to copy. Each way to use it wrongly gets a line in `TestAWrongTestFails`.

**Exact numbers and moments** go through the window too. `Entity.Handle` takes a handle by its name and moves it by an exact amount. `Game` has the values it got, and the view and previews that it was asked for. While it is `Silent` it answers nothing, and `AnswerOne` gives its answers one by one, for tests of messages that come late.

Tests in the package `ui` itself are for plain functions, which need no window: ranking, formatting, lines of a list, and marks that are only painted.
