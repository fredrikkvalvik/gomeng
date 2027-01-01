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
var mainFeatures = []feature{addSnapping, addOverlays, addLog}
```

A `feature` is a function that gets the window and adds what it has. The list is the one place that knows them all, and its order is that of the listeners and the panels. Nothing registers itself behind the scenes. The workbenches of a game have a list of their own, with some of the same features.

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
