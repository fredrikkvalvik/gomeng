# Gomeng

A small engine for making games in Go, in 2D, in 3D or in a mix of both, with a visual editor. Behaviour is written as short Go scripts, and the running game changes as you edit it.

This is a hobby project at an early stage, developed in the open. There is no release yet, and anything can still change. Exporting a game for players is experimental.

With [Go](https://go.dev/dl) and access to this repository:

```sh
go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main
gomeng new my-game    # makes a small game
cd my-game
gomeng edit           # opens it in the editor
```

To try a game that is there already, make a copy of an [example](docs/guide.md#the-examples):

```sh
gomeng new my-bird --example bird
cd my-bird
gomeng run            # plays it
```

[The guide](docs/guide.md#install-it) says what else your computer needs, how Go gets into the private repository, and how to make something with it.

## License

The engine, the editor and the packages are under the [Mozilla Public License 2.0](LICENSE). You can make any game with them, also one that you sell, and your own files stay yours. If you change a file of Gomeng and give the result to others, that file stays open under the same license.

> This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.

The games in [`examples`](examples), and the files in [`project/newgame`](project/newgame) and [`project/everygame`](project/everygame) that a new game begins with, are under the [MIT License](examples/LICENSE). Take what you like from them.

[`engine/libffi/packed`](engine/libffi/packed) has a library with a license of its own beside it, and the fonts in [`engine/pixelfont`](engine/pixelfont) are in the public domain.
