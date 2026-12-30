# Plan 054: The command `gomeng`, and one set of rules for settings

**Goal:** whoever has Gomeng installed can make, edit, play and update a game from its own folder, and always knows where a setting comes from.

**Status:** signed off by the owner. Reviewed before that; the review tried most of what is below in copies.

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
