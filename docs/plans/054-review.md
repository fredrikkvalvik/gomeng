# Review of the draft of plan 054: details

Experiments: copies in `/private/tmp/claude-501/s/804030183752/scratchpad/r054.wx8jQ4`. The "remote" was a local bare
repository that Git was pointed to with environment variables, with a separate module cache. macOS arm64, Go 1.27.2.
Nothing in the project changed. Windows and Linux programs were only built, not started.

## 1. Installing without `replace`

| Tried | Result |
|---|---|
| `go install …/gomeng/editor@main` today | refused: "contains one or more replace directives" |
| Two modules, no `replace`, `require` of a pushed commit | installs |
| The same, developing with `go.work` (`use . ./editor`) | works; engine changes are seen at once |
| The same, without `go.work` | the editor silently builds with the last *required* engine, not the one next to it |
| One commit changes `protocol.Version` to 42; then install `@main` | **the program has 41**: a commit cannot name itself in `go.mod`, so the editor's requirement is always at least one commit behind. In the repository the same commit gives 42 |
| **One module** (`editor/go.mod` deleted, `cmd/gomeng` in the engine) | `go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main` works; program and engine have one version by construction; no `replace`, no `go.work` |

A new game from the one-module engine compared with one from the two-module engine: `go.mod` and `go.sum` are the same
except for the version of Gomeng (36 and 64 lines). No Wails, no Cobra. Go prunes what a game does not import. So the
reason in the draft for moving the command ("so that no game gets Cobra") holds only for games with the `tool` line,
and the reason in architecture.md for two modules ("so games do not depend on Wails") is not needed for that.

Costs of one module: `go vet ./...` and `go test ./...` with `CGO_ENABLED=0` fail on the editor's packages (Wails has a
guard), so the tasks need a list of packages; `golang.org/x/term` went up a version; it reverses a decision.

The program is called after the last folder of its package: `gomeng/editor` would install `editor`. It needs a folder
`cmd/gomeng`, in either layout.

Where it lands: GOBIN. In the shell I had, `go env GOBIN` was `…/mise/installs/go/1.27.2/bin`: a folder of one version
of Go. Installed there, the program disappears from the PATH with the next Go, or in a game whose `mise.toml` has
another one. Without that variable it was `~/go/bin`. The install task should print where it put the program, and
warn if that is not on the PATH.

Building prints about 20 linker warnings about macOS versions. They look like a failure to somebody new.

## 2. Versions

| Program | Main module's version | `vcs.revision` |
|---|---|---|
| `go build`, clean | `v0.0.0-<time>-<commit>` | yes, `modified=false` |
| with a change, or only an untracked file | the same with `+dirty` | yes, `modified=true` |
| `go run` | `(devel)` | none |
| `go install …@main` | pseudo-version | none |

With two modules, the engine's version is that of the *dependency*, not of the main module; in the repository that is `(devel)`.

- `go get …@<commit>` works for a pushed commit. Not pushed: "unknown revision". The owner's `main` is one commit ahead now.
- `go get …@…+dirty` succeeds, and gives the commit without the local changes. No warning.
- `go get` of an older version **downgrades silently**. So "gets the engine that fits this program" moves a game back when the program is the older one.
- Protocol of a game before building: `go list -f '{{.Dir}}' github.com/fredrikkvalvik/gomeng/protocol`, then read `const Version`. 22 ms. Works for downloaded and replaced engines, and by reasoning for examples.
- In an example the engine is the main module and has no version; with a `replace` the version shown is not the one used. `version` must say "from <folder>", and `update` must refuse.
- `project.New` asks for `@main`. An installed program that is a week old makes a game with a newer engine, which it then cannot open.

## 3. Starting from Cobra (macOS)

Started `edit mover` four times from a Cobra command, with and without `signal.NotifyContext`: the window opens, SIGINT and SIGTERM
end it, no game stays behind. Wails locks the main thread in `init`, and Cobra calls on the same goroutine. A relative folder works.

- `ui.Run` does not return on macOS: nothing after it in the command runs.
- The signal goes through `MayClose`, so with unsaved edits Ctrl+C asks in the window (read, not tried).
- Wails writes INF lines to the terminal. An installed program should not.
- Cobra prints the whole usage after any error of a command unless `SilenceUsage` is set (tried).
- Start: 0.03 s confirmed (0.64 s the very first time).
- `gomeng run` through `exec.CommandContext(go run)`: after SIGINT to the parent alone, `go` was killed and **the program it had started stayed**. Build, then start the binary, as the editor does.
- `run` must set the game's folder as working directory and `CGO_ENABLED=0`; without that, raylib is compiled with the C compiler.
- No Go: `find the code of the game: exec: "go": executable file not found in $PATH`. Not helpful enough. A game that needs a newer Go gets it by itself (`GOTOOLCHAIN=auto`); with `local`, Go says so clearly.

C compiler: `CGO_ENABLED=0 go build -tags purego` built the whole program for macOS, Linux and Windows from this Mac, and it ran on macOS.
Wails calls that experimental. Windows needs no C compiler and no tag. Not for this plan, but "needs a C compiler" is not a law.
A normal Linux build links GTK, so `gomeng check` on a server without it would not start (reasoned).

## 4. Removing `cmd/gomeng`

New game with `go get github.com/fredrikkvalvik/gomeng@main` and `go mod tidy`: right requirement, `go test` passes.

Existing game, after its engine is updated: `go build` and `go test` work, `go tool gomeng` fails, and **`go mod tidy` fails**
until the `tool` line is gone. `go get -tool …/cmd/gomeng@none` removes it. `update` must do that, and the
`export` task in the game's `mise.toml` must be changed by hand.

Lost: checking and exporting with the game's own version (decision "The command gomeng is a tool in the go.mod of a game").
`Export` writes Go code that calls `engine.Pack`, so the program and the engine must fit there as well, not only for `edit`.

## 5. TOML

`toml.Read` and `toml.Write` lose all comments (tried). Two honest rules:

1. As scenes today: what the editor saves is written anew, without comments. No code.
2. For `config.toml` only: replace the one line `key = …`, read the result again, and refuse ("change it by hand") if anything but that key differs. About 20 lines; tried with comments, an empty file, a missing key and multi-line texts. A comment on the changed line itself is lost.

Take 2 for `config.toml`, 1 for `.gomeng/`. Do not promise more. `replaceFile` already follows links, which matters for people who link `~/.config` from another folder.

## 6. Declared settings

A prototype with ten declarations, three layers, sources and four kinds of mistakes was about 70 lines. It fits `settings.go`.

| Now | Where | Kind |
|---|---|---|
| `panels`, `snapping` | `.gomeng/editor*.toml` | layered: fits |
| `panels of <workbench>` | the same | layered, but a *family* of names, whose start values come from the game: `config` can only show what files say |
| `scenes`, `templates` | `editor.toml` | the game's; a map with any names. Content more than settings |
| `open` (last scene) | `editor.local.toml` | history, but in the game's folder |
| `code-command` | config folder, gob | yours |
| `recent`, `new-games` | config folder, gob and text | history |
| build cache | cache folder | not a setting |

Missed by the draft: the families, `new-games` in the takeover, `open` in the takeover, and `GOMENG_EDITOR`/`GOMENG_WINDOWLESS`, which are internal.
Leftovers of older versions (`snapping`, `zoomed`) can lie in the old folder too.

"The rest counts" is not true today: with one value of a wrong type, 200 reads of the same panel gave three different results, because the
library fills a struct in random order. `Fill` also writes the keys out again first, so the line it names is not a line in the user's file.
Unknown keys are ignored without a word. Syntax mistakes do have the right line. For the others: name the file and the key, not the line.
A person writes `step = 8`; a declared number must take whole numbers too.

Security: `editor.local.toml` is inside the game's folder and can be committed in spite of `.gitignore`, so the code command must be refused there as well. But opening a game
builds and runs its code anyway, so this protects little. One field, "in which files", is enough; no separate permission.

## 7. Other tools

| Tool | Finding |
|---|---|
| Git | system, `$XDG_CONFIG_HOME/git/config`, `~/.gitconfig`, repository, worktree, then command; last wins. `--show-origin` names the file. Some options count only outside the repository ("protected configuration") |
| gh | `$XDG_CONFIG_HOME`, then AppData on Windows, then `~/.config/gh`, also on a Mac |
| Helix | `~/.config/helix` on Linux and Mac, `%AppData%` on Windows; `.helix/config.toml` in a project is merged over it |
| Zed | `.zed/settings.json` over the user's; some settings are refused in a project |
| Godot | the game is `godot`, the editor `godot -e`; `--upwards` looks in parent folders |
| Go | `go run` and `go test`; `go env -w` for settings (from memory) |

So the draft's folders and order are the usual ones. `run` suits Go people. `edit` and `run` are clear.

Sources: git-scm.com/docs/git-config, cli.github.com/manual/gh_help_environment, docs.helix-editor.com/configuration.html,
zed.dev/docs/configuring-zed, docs.godotengine.org (command line tutorial).

## Finding the game's folder

`go.mod` is not the mark: examples have none, so looking for it gives the engine's folder. `.gomeng` is not either: a new game has none.
Look upwards for a `main.go` that imports the engine, without starting `go`. `edit` outside of a game opening the last one is surprising in a wrong folder: say which game it opens.
