# Plan 034: New projects (milestone 8, part 2 of 2)

**Goal:** go from nothing to a game of your own that you can export, without copying an example.

The research and the review for plan 033 covered this part too, before I split it. The reviewer tried a game outside of this repository, and it builds.

## Making one
1. **"New Project…" on the start page and in the File menu** asks for a name and where to put it, nothing else. Then it opens the game.
2. **`gomeng new <folder>`** does the same from the command line. Both use the package `project`, next to export.
3. **It never writes over anything.** A folder that has files in it is refused.
4. **No kinds of project to choose from.** The view belongs to a scene, as we agreed, so there is nothing to decide up front.

## What is in it
5. **A small game that runs at once:** one scene, one image, and one script that moves it with the arrow keys. It is there to be changed or deleted.
6. **`main.go` has the choices as commented lines,** such as the size of the screen, a small screen for pixel art, and the filter. Each says what it does.
7. **The ID for saved games** is made from the name, with a few random characters, so two games never share saves. Changing the title later does not change it.
8. **`mise.toml` with the version of Go,** and tasks to run, test and export the game. `.gitignore` leaves out `build`.

## How it finds the engine
9. **`go.mod` names the engine's repository,** `github.com/fredrikkvalvik/gomeng`, like any other Go library. Your Go settings for private repositories are already right for it.
10. **This needs the repository on GitHub first.** It is not there yet, and this folder has no remote. You create it, or ask me to, and `main` is pushed.
11. **A new game gets the latest pushed version of the engine.** Later ones come with `go get github.com/fredrikkvalvik/gomeng@main`, so a change to the engine reaches your game after a push.

## Finishing
12. **Tests** make a project in a temporary folder, then check, test and export it, with the engine from this folder so that they need no internet. A fast one looks only at the files.
13. **Guide:** a chapter "Your first own game", from New Project to an exported file: make it, move something, add an image and a script, save, export. I do every step in the real editor first.

## Not included
Version numbers for the engine, templates to choose from, `git init`, renaming a project, icons.

## How you verify
1. Open the editor, choose **New Project…**, and press **Play**.
2. Follow the new chapter. Tell me where you get stuck: this is the start for your own game.
3. Close the editor and open it again. The new game should come back.

## Answers
The owner said "Start the plan" without answering two questions, so the suggestions count: the first scene has the small example, and new games go where the last one went, or into the home folder. The owner chose that `go.mod` names the repository on GitHub, instead of a folder on the computer.

## Outcome
Built as planned. The command `gomeng` is a tool in the game's `go.mod`, so `mise run export` in a game needs nothing installed.

All steps of the new chapter were done in the real editor, in a project outside of this repository, with a local copy standing in for GitHub. The arrow keys were pressed by a test, not by hand. Making a game took 8 seconds.

Open: the repository has to be created on GitHub, and `main` pushed. Until then, **New Project…** fails with the error from Git, and leaves nothing behind.

Waits for the owner's review.
