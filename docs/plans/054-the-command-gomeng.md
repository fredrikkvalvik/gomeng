# Plan 054: The command `gomeng`, and one set of rules for settings

**Goal:** whoever has Gomeng installed can make, edit, play and update a game from its own folder, and always knows where a setting comes from.

**Status:** built, and waits for the owner's review. Reviewed before it was signed off; the review tried most of what is below in copies.

## One program, one module

`gomeng` is one installed program with the editor inside. It answers after 0.03 s. Cobra gives it help, suggestions after a typing mistake, and completion for shells.

The editor's own module goes: everything is in one. With two, an installed editor can get an older engine than its own, because a commit cannot name itself as what it needs. Games get nothing extra from it: the `go.mod` of a new game is the same as before. The editor stays the only part that needs a C compiler, so the tasks for lint and tests name their packages.

`go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main` installs it, and `mise run install` does so from the engine's folder. That task prints where the program went, and says if that folder belongs to one version of Go only.

| Command | Does |
|---|---|
| `gomeng` | says what it can do, in the order one usually does it |
| `gomeng new <folder>` | makes a game, and says the next steps |
| `gomeng edit [folder]` | opens the editor on a game; outside of one, on the last one, and says which |
| `gomeng run [folder]` | plays the game, with scripts that reload |
| `gomeng test [folder]` | tests it in both modes |
| `gomeng check [folder]`, `gomeng export [folder]` | as today |
| `gomeng update [folder]` | gets the engine that fits this program |
| `gomeng config` | every setting, its value and the file it is from; `config path` and `config edit` for your own file |
| `gomeng version` | this program, and the engine of the game you are in |

- The game is found from any folder inside of it: upwards, the first folder with a main package that imports the engine.
- `run` builds the game and then starts it, so that Ctrl+C ends the game too.
- If Go is missing, a message says so and what to do.
- `edit` keeps the terminal until the editor closes, as today.

## Versions

- `new` gets the engine of the program itself, not the newest. If that commit is not on GitHub, it takes the newest and says so.
- `edit` and `export` compare first. The protocol of a game's engine can be read before it is built.
- `update` never goes back: if the game is newer than the program, it says how to update the program. It refuses in the examples and where a game has a `replace` for the engine.
- `update` also removes the line for `go tool gomeng` from older games, which would not work any more. New games do not have it.

## Settings

| Kind | Example | Where |
|---|---|---|
| **Yours**, for every game | the command that opens code; panels and steps you like | `config.toml` in your settings folder |
| **The game's**, shared in Git | what scenes are listed under; the panels of the project | `.gomeng/editor.toml` |
| **Yours, for this game** | your panels here, the last scene | `.gomeng/editor.local.toml` |
| **History** | recent projects, where the last new game went | a folder for state |

- The later one wins: built in, yours, the game's, yours for this game, a flag.
- Every setting is declared once: name, type, start value, meaning, and **in which files it may be**. The command that opens code may only be in your own `config.toml`: in both files of a game it is refused, with a message, because both can come from somebody else.
- `settings.go` is extended with the layer of the person. Not Viper: it ignores the case of names, and writes what it merged into one file.
- A setting with a wrong value is left out by itself, always the same way, and named with its file; so is a name that no setting has. A mistake in the syntax is named with its line.
- In `config.toml`, the editor changes only the line of the setting, so your comments stay. If it cannot do that safely, it says so and leaves the file. Files in `.gomeng` are written anew, as scenes are.
- Folders: settings in `$XDG_CONFIG_HOME/gomeng`, or else `~/.config/gomeng` on Mac and Linux, and `%AppData%\gomeng` on Windows. State in `$XDG_STATE_HOME/gomeng`, or else `~/.local/state/gomeng`, and `%LocalAppData%\gomeng` on Windows. The build cache and the saved games of players stay where they are.
- The first start takes over the command that opens code, the recent projects and the place for new games, and leaves the old files alone.

## Steps, each useful alone

1. One module, with every task and test working as before.
2. The program: all commands but `update` and `config`, how to install it, new games, and the guide.
3. Versions and `update`.
4. The declared settings, their folders, taking over the old ones, and `config`.

## Not included

- A better way to export: the owner wants that later.
- A better settings page in the editor.
- Installers and finished downloads.
- `check` and `export` on a Linux server without a desktop: the program needs the libraries of the editor there. This belongs with the work on export.

## How you verify

1. `mise run install`, then `gomeng` in any folder.
2. `gomeng new ~/flappy`, and follow what it says until the editor is open.
3. In a folder inside the game: `gomeng run`, and Ctrl+C.
4. `gomeng config`: each setting names its file. Change one in `.gomeng/editor.local.toml`, and look again.
5. In a game with an older engine: `gomeng edit`, then `gomeng update`.

## Outcome

Built as planned, in four steps, with these differences:

- **`mise run dev` and `mise run release`** still start Go themselves, so that they need no C compiler. `editor` and `export` start `gomeng`.
- **A game whose engine does not fit** is refused by `edit` and `export`, with what to do. An editor that is open says the same when it would build such a game.
- **Whether a commit is on GitHub** is asked with `go mod download`. `go list` also knows commits that were never pushed, on the computer where they were built.
- **`update` does not change `mise.toml`.** If that has `go tool gomeng`, it says what to write there.
- **The mise tasks of a new game** call `gomeng`.
- **`config edit`** takes `VISUAL` or `EDITOR`, or else the command that opens code. With none of them, it says where the file is.
- **`config` shows families** of settings, such as the panels of a workbench, only where a file has them. Their start values are with the workbench. Values of more than 40 characters are cut off.
- **Sizes and steps** must be above 0. In a game with units, the step in 2D starts at 1, and not at the 16 that `config` shows.
- **On Windows,** the state is in the same folder as the build cache, so clearing that leaves it alone. `XDG_CONFIG_HOME` and `XDG_STATE_HOME` count on Mac and Linux only.
- **A line of FluidUI** about the graphics card is kept out of the terminal. Only problems and what the game prints are left.
- Many changes were made with short scripts, not with the edit tool.

**Tried for real** on macOS, with the program installed in a folder of its own, and a home folder of its own:

- `mise run install`, and `gomeng` in several folders.
- `gomeng new`, whose engine was not on GitHub, so it said so. Then `version`, `test`, and `edit` in a real window: from a folder inside the game, and outside of any game.
- `gomeng run` in `assets`, and Ctrl+C in a terminal: the game ended too.
- `gomeng config` with changes in both local files, wrong values and a command to open code in the game's file. The log of the editor named the same mistakes.
- Taking over a copy of the owner's old files.
- A game with an engine from before: `edit` and `export` refused, `update` helped, and then `test` and `export` worked.
- In a Linux container with Debian 13: building the program with the editor in it, `check`, `version` and `test`.

**Only tests cover** an update to exactly the engine of the program, going back, `replace`, taking `go.mod` back after a failure, the folders on Windows, and changing one line in `config.toml`.

**Not tried:** `go install …@main`, which needs these commits on GitHub; the editor's window on Linux; anything on Windows, where the program only builds, so also not Ctrl+C there; and completion in a shell.

**To do once, by hand:**

- Install again. An older `gomeng` may be in the folder of one version of Go; `mise run install` says so.
- In each game that exists: `gomeng update`, and in its `mise.toml` write `gomeng` where it says `go tool gomeng`.
