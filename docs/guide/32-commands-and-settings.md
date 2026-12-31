# Commands and settings

## Running without the editor

`gomeng new` makes a game. The other commands work in the folder of a game and in every folder inside of it. With a folder behind them, as in `gomeng run examples/bird`, they take the game in there.

| Command | What it does |
|---|---|
| `gomeng new <folder>` | Makes a small game in a new folder. With the name of an example, as in `gomeng new my-bird --example bird`, the game is a copy of [that one](01-install.md#the-examples). |
| `gomeng run` | Plays the game. Scripts still update when you save them. |
| `gomeng generate script <name>` | Makes a file with a new script, as in `gomeng generate script Bird`. It works on the game that you are in. `gomeng gen` is short for `gomeng generate`. |
| `gomeng test` | Runs its [tests](28-testing-and-exporting.md#testing-a-game) |
| `gomeng check` | Looks for [missing files, and for fields that refer to nothing](28-testing-and-exporting.md#what-it-checks) |
| `gomeng export` | Makes files to give to players, see [Giving the game to players](28-testing-and-exporting.md#giving-the-game-to-players) |
| `gomeng update` | Gives the game [a newer engine](05-first-own-game.md#get-a-newer-engine) |
| `gomeng config` | Shows every [setting of the editor](#your-settings-for-every-game), and which file it is from |
| `gomeng version` | Says which version of Gomeng you have, and which engine the game has |

For the examples, there are also `mise run dev` and `mise run release`, in the folder of Gomeng. The first is like `gomeng run`. The second runs an example the way players would get it, with the scripts built in. Both take the name of an example, as in `mise run dev bird`.

You can also call Go yourself, in the folder of the game:

```sh
CGO_ENABLED=0 go run -tags dev .
```

`-tags dev` is for scripts that update when you save them. Without it, they are built in. `CGO_ENABLED=0` tells Go not to use a C compiler. The engine works with one too, but then a part of it is compiled first, which takes longer and needs more packages on Linux. `gomeng run`, `gomeng test` and `gomeng export` do this for you.

## Your settings for every game

The editor starts with a file of your own, `config.toml`. What it says counts in every game. This opens it, and makes it if it is not there yet:

```sh
gomeng config edit
```

It opens in the editor that `VISUAL` or `EDITOR` names, as terminals use them. If you have set neither, it takes the command that [opens scripts](29-editor.md#opening-scripts). `gomeng config path` says where the file is, for when you would rather open it yourself.

With this in it, the panel on the left is wider in every game, and **Snap** has steps of 8:

```toml
[panels.left]
size = 25

[snapping]
step = 8
```

A game can say something else in the files in its folder `.gomeng`. If more than one file has a setting, the last one of these counts:

1. your own `config.toml`
2. `.gomeng/editor.toml` of the game
3. `.gomeng/editor.local.toml` of the game

To see which settings there are, what they are now and which file says so, type this in the folder of a game:

```sh
gomeng config
```

It cuts long values off. The file next to one has all of it.

A setting with a wrong value does not count, nor does one with a name that the editor does not know. The others in the file still do. `gomeng config` names such a setting at the end, and so does the **Log** when you open the game. The command that opens code may only be in your own file, because it runs on your computer, and a game can come from somebody else.

A change to these files counts the next time you open the game in the editor. What you choose under **File**, **Settings…** counts at once and is in your own file: the command that opens scripts as `code-command`, and **Update while not focused** as `update-unfocused`. With that on, the scene and the previews in the editor keep moving while another program has the focus.

## Where things are kept

| What | Mac | Linux | Windows |
|---|---|---|---|
| [Your settings](#your-settings-for-every-game) | `~/.config/gomeng` | `~/.config/gomeng` | `%AppData%\gomeng` |
| Which projects you have opened, and where the last new one went | `~/.local/state/gomeng` | `~/.local/state/gomeng` | `%LocalAppData%\gomeng` |
| The game that the editor has built to run it | `~/Library/Caches/gomeng` | `~/.cache/gomeng` | `%LocalAppData%\gomeng` |

On a Mac and on Linux, the first two follow `XDG_CONFIG_HOME` and `XDG_STATE_HOME` if you have set those.

You can remove the built games whenever the editor is closed. **Clear Build Cache…** in the settings of the editor (**File**, **Settings…**) does that too. It says first how much space that frees, and leaves the games of editors that are open. How the editor looks for one game is in the folder `.gomeng` of that game, exported games are in its folder `build`, and [saved games](27-saving.md) have a folder for each game.

Go keeps compiled code in a cache of its own, which all Go projects share. It can grow to many gigabytes. `go env GOCACHE` says where it is, and `go clean -cache` empties it. The next build then takes longer.

Previous: [The components](31-components.md) | Next: [How it works inside](33-how-it-works.md)
