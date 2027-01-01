# Plan 071: Features that add themselves

Signed off by the owner on 2027-01-01.

## Why

The window of the editor knows each of its features. One function makes their state, one adds all panels and commands, and another clears eight things by hand when a project opens. So a new feature changes the same files as every other one, and what belongs to it is spread out.

Each feature is to have all of it in its own files: its panel, its commands, its settings ([plan 070](070-settings-that-features-declare.md)) and what it does when something happens.

## Three ways to work together

- **What is a certain way** is a shared value that others watch, such as the selection, or that the game is being built. Somebody who comes later can still see it.
- **What somebody wants** is a command, such as to save, or to go to an entity.
- **What has happened** is an event, such as that a project has opened. It never says what to do: each listener decides what it means. An event is only for what neither of the others fits.

A question that can be answered with no, such as whether to save first, is none of these, and stays a call.

## Events

```go
// ProjectOpened is for when another game is in the editor.
type ProjectOpened struct{ Settings settings.Settings }

func (ProjectOpened) happened() {}

func addSnapping(w *workbench) {
	s := newSnapping(w)
	w.listen(s.projectOpened)
}

func (s *snapping) projectOpened(e ProjectOpened) error { return s.load(e.Settings) }

w.send(ProjectOpened{Settings: chosen})
```

- `listen` takes the event from the type of the function. A listener for an interface hears of every event that has it, and one for `Event` hears of all.
- What is no event does not compile, because of the method `happened`. A test finds events that nobody listens to.
- `send` calls the listeners one after another, in the order in which they were added, on the thread of the window, and returns when all are done.
- A listener returns an error. It goes to the log with the name of the function, which Go knows. With `errors.Join`, each error gets a line. An error or a panic in one listener does not keep the others from hearing of it.
- A listener is quick. For slow work it calls `w.inBackground`, which runs a function in a goroutine and its result on the thread of the window. The result is dropped if the window has closed or another project has opened. `send` logs a warning for a listener that takes longer than 16 ms.
- Each window has its own listeners, and they go with it. There is none for the whole program.

## Features

```go
var mainFeatures = []func(*model){addOverlays, addSnapping, addLog}

var ownFeatures = []func(w *workbench, main *model){addLogPanel}
```

A feature is a function that gets a window and adds what it has. `mainFeatures` has those of the main window, and its order is that of the listeners and the panels. Nothing registers itself behind the scenes. The workbenches of a game have a list of their own, `ownFeatures`, with some of the same features. Each list has its own type, so a feature cannot use what its window does not have, such as the status bar.

The state of a feature is its own, and moves up only when several features need it. So the main window does not get a field for each of them. Decisions, such as what to filter or how to round, are plain functions that can be tested without a window.

The selection, the scene and the inspector are what features build on. They stay in the window.

## Menus

The order of the menus and of the sections in them is written down once, as constants in one list. A feature says in which section a command belongs, so it does not matter which feature comes first. A section that does not exist does not compile.

## Steps

Each is a commit. What the user sees stays the same.

1. Events and `inBackground`, with `ProjectOpened` in place of what is cleared and loaded by hand.
2. The sections of the menus.
3. The log adds itself: its panel in both kinds of windows, its button and its filter. Then the owner hears whether that is easier to follow. If not, the work stops.
4. Snapping, the overlays and the other features, one at a time.

The long list of what the window asks the session to do, `controls`, can then be split by subject.

## Outcome

**Step 1, 2027-01-01.** `editor/ui/events.go` has `listen`, `send` and `inBackground`. Nine parts of the window listen to `ProjectOpened`, each in its own file, and `switchTo` no longer knows them.

- The order of the nine does not matter, because each is about its own things only.
- `switchTo` works in a goroutine, so it hands the event to the thread of the window and does not wait for that. What has to be true before, such as which session counts, is done first.
- What is wrong is in the log of the editor as an error, and in the terminal. That a listener is slow is only in the terminal.
- `inBackground` is for opening the code of a script, which did this by hand, without looking if the project was still the same. An export and the dialogs of the system keep goroutines of their own, because their result counts in any case.

**Step 2, 2027-01-01.** `menuSection` in `editor/ui/commands.go` has the twelve sections. The menus of the main window and of both kinds of other windows, and the order in the finder, are the same as before. `menus_test.go` keeps them so.

- What the system has in the menus, **Open Recent** and the lines around the overlays are still in `menuBar`.
- The menus for an entity and for an entry have no sections, because their commands belong to a kind of thing.

**Step 3, 2027-01-01.** The log adds itself. All that it is, is in `log.go`, and one line in each of two lists puts it in the windows.

- There is no single type `feature`. One for the main window gets the `model`, and one for a workbench of a game gets the `workbench` and the main window. So what needs the status bar cannot end up in a window without one.
- The log has no commands in the menus, as before.
- What the windows show of the log is the same in all of them, so it is in `shared`, and `NewWindow` connects it to the session.

**Step 4, the first two, 2027-01-01.** The steps and the overlays add themselves.

- A test in `editortest` fails when a listener returns an error or panics, unless it says so with `ExpectFault`.
- `addToBar` puts something in one of three places of the toolbar and the status bar. It took the place of `addStatus`.
- Only the scene asks for the step, and no workbench does. So `addSnapping` makes the state and gives it to the `scenePanel`.
- What the session says about the overlays is in `shared`, as the rest of a view is, because the headers in the inspector need it too. The feature watches it, so the main window no longer tells it about every view. The session declares the settings, because it needs them before there is a window.
- The model of the main window has one field less than before this step: `overlays` and `statusItems` are gone, and `bars` is new.

**Step 4, the rest, 2027-01-01.** Export, New Project and the way to write a color add themselves.

- `addDialog` adds a dialog: what is in it, and whether it is open. Only these two dialogs use it. The others are of parts that stay where they are.
- Export and New Project keep their state to themselves, and the model no longer has a field for either.
- **New Project…** and **Open Project…** are each in a section of their own, so that their order in the menu does not depend on who adds first. The menus are the same as before.
- The button **New Project…** on the start page does the command, as it cannot reach the dialog.
- The choice of how to write a color stays in `shared`, because the picker of every window shows it. Its listener is what moved, and `colorSettings` declares its setting.

These stay where they are, each for a reason. Look at the reason before moving one:

- **Back and Forward.** Every jump to a place goes through the trail: from the finder, the project list, a new thing that was made, and a link in the inspector. It also keeps what was selected in each scene and table. The model would still need it, and only two commands and a listener would move.
- **The questions, the selection, the entity list and whether the user is outside the scene.** Many parts use them. They are what features build on.
- **The finder.** Six files use it, among them the handling of keys and the workbenches.
- **The sheet editor and the preview.** They are surfaces that the window is made of, and not additions to it.
- **The thumbnails.** Every window uses them.

The plan is built and waits for the review of the owner.
