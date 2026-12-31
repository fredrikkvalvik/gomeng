# Install and try Gomeng

## Install it

Gomeng is one program, called `gomeng`, that you use in a terminal. The editor is in it. To install it, you need:

- [Go](https://go.dev/dl) 1.27 or newer.
- [Git](https://git-scm.com).
- On a Mac and on Linux, a C compiler. A Mac gets it with `xcode-select --install`. On Debian 13, this installs it, together with what the editor's window needs: `sudo apt install gcc pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

With these in place, install it:

```sh
go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main
```

The first time takes a few minutes. On a Mac, warnings that begin with `ld: warning` are harmless.

```sh
gomeng
```

This lists what it can do. If the terminal does not find it, add the folder where Go puts programs to your `PATH`. That is what `go env GOBIN` says, or if it says nothing, the folder `bin` in the one of `go env GOPATH`.

`gomeng help edit` explains one command, here `edit`. `gomeng help completion` tells how your terminal can complete the names of commands when you press Tab.

## Try it

```sh
gomeng new my-game
cd my-game
gomeng edit
```

The first command makes a small game in a folder of its own. The last one opens it in the editor: an orange square on black. The first start takes a while, because the game is being compiled.

1. Click the square. Its values appear on the right.
2. Drag it to another place. Its `Position` follows.
3. Click the **Play** button, the triangle at the top left. The game opens in a window of its own. Move the square with the arrow keys.
4. In the editor, set `Speed` to 50 and press Enter. The square is slow now.
5. Click the **Stop** button next to Play. The game's window closes, and the square goes back to where you put it. Your new speed stays.

Then try changing the code. With the game playing, open `scripts/player.go` in the folder of the game, change `way.Mul(p.Speed * dt)` to `way.Mul(-p.Speed * dt)`, and save. The square now goes the wrong way.

You can also play without the editor. Close it, and type this in the folder of the game or in any folder inside of it:

```sh
gomeng run
```

It ends when you close the window of the game, or press Ctrl+C in the terminal.

## Get the examples

Gomeng comes with a few [games to try and learn from](#the-examples). This makes a new game that is a copy of one, here of `bird`, and starts it:

```sh
gomeng new my-bird --example bird
cd my-bird
gomeng run
```

The copy is a game of your own. Open it with `gomeng edit`, and change whatever you like.

Many chapters of this guide use an example in the folder of Gomeng itself. To follow them, get that folder. You also need [mise](https://mise.jdx.dev), which installs the right version of Go and runs the commands of the project:

```sh
git clone https://github.com/fredrikkvalvik/gomeng
cd gomeng
mise trust
mise install
mise run editor
```

`mise trust` allows the commands of this project, and is needed once. The last one opens the editor with the example `mover`, a square that flies in a circle when you play it. With a name behind it, it opens another example, such as `mise run editor bird`.

`mise run install`, in this folder, installs `gomeng` from it.

## The examples

| Name | What it shows |
|---|---|
| `mover` | One square that flies in a circle. The place to start. |
| `bird` | A bird that flies through pipes, with [physics](18-physics.md) |
| `defense` | A whole game: a tower defense with a deck of cards. Win by surviving six waves. Its cards, towers and enemies are data. |
| `ferry` | A whole game in [2D and 3D](17-3d.md#a-game-in-2d-and-3d-ferry): bring twelve people home by boat before the sun sets |

Each is a folder in `examples`. To begin a game of your own with one, give its name to `gomeng new`, as in `gomeng new my-bird --example bird`.

Previous: [All pages](README.md) | Next: [What a game is made of](02-what-a-game-is.md)
