# Plan 033: Releases (milestone 8, part 1 of 2)

**Goal:** turn a game into one file that runs on a Linux or Windows computer.

One agent researched how other engines do this, without seeing the draft. Another reviewed the draft and tried the uncertain parts on a copy of our code. It asked for a split: new projects are plan 034.

## Files
1. **The engine gets a game's files from one place,** an `fs.FS`: the folder while developing, and the packed files in an exported game. Paths inside a game use `/`, also on Windows, where scene switches would fail today.
2. **Nobody lists what to pack.** Export takes everything in `assets`, `data`, `scenes` and `templates`. It generates a Go file with `//go:embed` lines and hands it to `go build -overlay`, so nothing is added to the project.

## Export
3. **"Export…" in the editor, and a `gomeng export` command,** use the same package in the engine's module. They make one file each for Linux and Windows (amd64), and a plain program for the computer it runs on, to try.
4. **It checks the game first.** Every image, sound, font, scene and template that is named in scenes, templates, data or Go code must exist, with the same capital letters: Linux cares, macOS does not. If something is wrong, it stops and says where. It cannot see names that code puts together, such as `"assets/music-" + name`.

## On the player's computer
5. **Without a sound device, the game goes on in silence.** On Linux it quits today, because Ebitengine ends the game with the error. `oto`, the library below it, is used directly.
6. **A log file next to the saved games,** with crashes, because a Windows game has nowhere else to show them.

## Saved games
7. **`Version` in `engine.Config`,** a whole number to raise with each release. It is in the log and in every saved game.
8. **A save from a newer version is refused,** and scripts can find out why loading failed.
9. **Older saves load as they do now, with limits** that the guide explains: a save keeps its own copy of the level, and it cannot be loaded if a script it uses is gone. Converting old saves waits until a game needs it.

## Not included
Icons, signing, installers, a macOS app, ARM, Steam, CI, export settings, and a debug view.

## How we verify
Tests, and exported games in a Linux container with and without sound. The owner tries the Windows file on a real computer, and ideally the Linux one too.

## Answers
The owner said "go". Whether there is a Linux and a Windows computer to test on is not answered yet.

## Outcome
Built as planned, in the package `project`, with the command `cmd/gomeng`. `mise run export` was added for the examples.

- An exported `quest` ran from an empty folder: on Linux for ordinary PCs (in a container, with a silent sound server) and on a Mac. A `quest` with the same sound code also ran there without any sound device. **The Windows file has only been built, never run.**
- The tests found that nothing was packed, without an error, when the game's folder was reached through a link. The folder is now resolved first.
- The menus of `quest`, `defense`, `cards` and `climb` say "Cannot load" when a saved game is refused.

Waits for the owner's review.

Facts from trying: Ebitengine 2.10 needs no C compiler for Linux, unlike what the brief expected.
