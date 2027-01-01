# Gomeng

> [!WARNING]
> Work in progress. There are no releases, and anything can change. It is developed on macOS and has barely been tested on Linux and Windows. Exporting games is unfinished.

A game engine and editor written in Go, for 2D, 3D and a mix of both.

- Game behavior is written as Go scripts. They reload while the game runs.
- Scenes and data are TOML files, edited in a visual editor.
- Physics, particles, sound, input and saving are separate packages.
- Scripts and packages can add their own tools and windows to the editor.

## Install

You need Go 1.27 or newer and Git, and on macOS and Linux a C compiler. The guide has [the packages for Linux](docs/guide/01-install.md#install-it).

```sh
go install github.com/fredrikkvalvik/gomeng/cmd/gomeng@main
```

## Use

Make a new game and open it in the editor:

```sh
gomeng new my-game
cd my-game
gomeng edit
```

Start from an [example](docs/guide/01-install.md#the-examples) and play it:

```sh
gomeng new my-bird --example bird
cd my-bird
gomeng run
```

## Documentation

- [Guide](docs/guide/README.md): how to make a game, and all commands
- [Architecture](docs/architecture/README.md): how the code works
- [Decisions](docs/decisions.md): what was chosen, and why
- [Status](docs/status.md): what is done, and known problems

Report bugs and ask questions in the [issues](https://github.com/fredrikkvalvik/gomeng/issues).

## License

- Engine, editor and packages: [MPL 2.0](LICENSE). Games made with them can have any license and can be sold. Changes to Gomeng's own files must be shared under the MPL when you distribute them.
- [`examples`](examples), and the files a new game starts with ([`project/newgame`](project/newgame), [`project/everygame`](project/everygame)): [MIT](examples/LICENSE).
- [`engine/libffi/packed`](engine/libffi/packed) contains libffi, with its own license beside it. The fonts in [`engine/pixelfont`](engine/pixelfont) are in the public domain.

This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
