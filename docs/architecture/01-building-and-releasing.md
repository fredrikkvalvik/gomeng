# Building and releasing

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

## Without a C compiler

raylib is written in C. With `CGO_ENABLED=0`, the Go package for it has the finished library inside, unpacks it to a temporary folder when the program starts, and calls it with `libffi`. With cgo, it compiles raylib instead, which takes longer and needs header files on Linux. Both draw the same.

`CGO_ENABLED=0` is set by `mise.toml` and by `goTool` in `project`, which builds and tests games for `gomeng` and the editor. The `mise.toml` of a new game does not set it: `go install` of `gomeng` would fail in the folder of the game. The editor itself needs cgo, so its tasks and `editor/mise.toml` set 1. `./...` therefore never works for the whole module: `mise.toml` names the packages of the two halves, and a new folder at the top has to go there too.

On Linux, `libffi.so.8` is missing in older systems, such as Debian 11. The package `engine/libffi` has it inside and loads it if the system has none. This must happen before the package that needs it starts, and there is no call to put in the right place. It works because Go starts packages in the order of their import paths, as soon as what they import is ready. A test watches over that.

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

Previous: [All pages](README.md) | Next: [Running scripts](02-running-scripts.md)
