# Gomeng

A small engine for making games in Go, in 2D, in 3D or in a mix of both, with a visual editor. Behaviour is written as short Go scripts, and the running game changes as you edit it.

This is a hobby project at an early stage.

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
