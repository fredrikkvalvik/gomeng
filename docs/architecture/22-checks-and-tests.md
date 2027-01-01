# Checks and tests

## Typed values

`cmd/typedvalues` checks the rules of [plan 068](../plans/068-typed-values.md) in every file but tests, generated files and the games in `examples`. The files in its list `plainStrings` may have a plain `string`, which is mostly text for people; all other rules hold there too. That list only gets shorter: the checker reports a file in it that has no plain string, and a test fails if one is gone. `go vet` runs it as a tool of this module, after `golangci-lint`, and remembers what it said about a package until that changes. A type for text that people read or write has the comment `//gomeng:text`, and takes any text. One that values are put together in, such as the ID of an element in the window, has `//gomeng:parts`: text can be added to such a value, as in `id + "/menu"`, but is none by itself. A constructor of `T` is a function called `NewT`, `MustT` or `ParseT` that returns one. A method that an interface of an imported module asks for can have plain text, and so can a function literal that goes to another module.

## Testing a game

`gametest` is made of `engine.Stage`, a game that only goes on when it is told to. The tests of one game share its loaded scripts, because loading them takes half a second in a dev build. Pictures need a window and the main thread, so `gametest.Main` runs the tests with `window.Beside`: it keeps a hidden window on the main thread, and `window.Do` hands it what draws.

## Measuring the editor

`cmd/profile` opens the real editor on a copy of `cmd/profile/testdata/game`, in a temporary folder that also has the settings. Its `situations` are those of [plan 066](../plans/066-a-light-editor.md), with their targets.

- It runs itself a second time for the editor, because on macOS that never returns. The first process removes the folder, however the second one ends.
- `ui.Driver` in `driver.go` is all that the editor has for it: a program that plays, selects and opens workbenches in place of a person. The pointer goes through the windows then, and only `Window.SetFocused` counts for the focus.
- `settle` waits until the editor and the game take as much as a moment ago. A situation with a window that is covered is not judged, because the system lets that draw less.
- `processorTimes` has the times of the two processes. It works on macOS and Linux.
- The game has its engine from this folder, so the editor watches the code of the engine as well, as with `mise run editor`.

## Testing the editor

Two things can be replaced from outside. `session.Launcher` builds, starts and exports a game: `session.FromSource` does so with the Go tools, and `session.Games` is the function that returns one for a folder. `ui.Outside` is what `ui.NewWindow` gets of the computer: the folder that the editor remembers things in, `Games`, `NewGame`, the `Cache`, the dialogs for folders, the file manager, sound, quitting, and `OpenWindow`, which shows a `Content` in a `SystemWindow`. The main window is opened with that too.

`editor/editortest` gives both of them its own, and the rest is real: the content of the window, the session, and the protocol, over a connection in memory. `Game` holds a real scene and applies edits with the engine's own code, but it draws nothing: its pictures are empty and say where things are. `TestGameIsLikeARealOne` takes the same steps in it and in a real game. When a test needs the fake to do more, that test is where to compare it.

- `Run` opens a copy of a `Project` on fake time, with `testing/synctest`. After each step, `settle` goes on until neither the editor nor the game has anything to do, so no test waits. A test that is about time uses `Wait`.
- A test finds things as the user does, by the name that is on the screen or that a screen reader says, never by the ID of a widget. A thing without a name gets one with `AccessibleName`. FluidUI's accessibility tree has no icons, so the library adds those with a tooltip. Other icons, and what is only painted, cannot be tested this way.
- A `Target` is something to point at: a name, or `At` in the scene, `InWorld` in 3D, `InPreview`, `Point` on a picture and `Before` in a list.
- A `Scope` is a part of the window with everything that a user can do there. `Panel`, `Dialog`, `Entity`, `Table` and so on call a function with theirs, and fail the test if there is no such thing, or more than one.
- A test is in the main window. `Window` and `EntryWindow` in `windows.go` go to another one and back, and all that the `Editor` does is in that one meanwhile. All windows go on all the time. Keys go to the window with the focus, so pressing one from another fails the test.
- What should not happen is counted: `Frames` of a window, `Game.Pictures`, and with `Scope.Remade` what is made again although only a value has changed.
- What is wrong in the editor itself, such as a listener that returns an error or panics, fails the test, because nobody would see it otherwise. `ui.Outside.Fault` tells it. A test that wants this to happen says so with `ExpectFault`.
- A failure prints the steps so far, what is on the screen in each window and the last messages of the protocol.

**A new kind of thing** gets a file of its own, with a struct that has a `*Scope` in it and the methods that only it has. The method of `Editor` that opens it finds it, fails if it is not there, and calls the test inside `enter`, which puts its name in front of what fails. `sheet.go` is a short one to copy. Each way to use it wrongly gets a line in `TestAWrongTestFails`.

**Exact numbers and moments** go through the window too. `Entity.Handle` takes a handle by its name and moves it by an exact amount. `Game` has the values it got, and the view and previews that it was asked for. While it is `Silent` it answers nothing, and `AnswerOne` gives its answers one by one, for tests of messages that come late.

Tests in the package `ui` itself are for plain functions, which need no window: ranking, formatting, lines of a list, and marks that are only painted.

Previous: [The inspector and tables](21-editor-inspector-and-tables.md) | Next: [All pages](README.md)
