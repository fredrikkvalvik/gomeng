# Plan 044: Curves

**Goal:** draw how a value changes over time, in the editor, and use it anywhere in a game: a size, a color that fades, the pitch of an engine, or the movement of a card.

This is the first of three plans that lead to the owner's tool for projectiles: curves, then [previews](045-previews-are-small-scenes.md), then [trajectories](046-trajectories.md). After those, a game can describe tools of its own. The plan comes from research into other tools, and a fresh agent tried the draft in a copy of the project.

## In a game

1. **`script.Curve` is a value like a number or a color,** for the fields of scripts, data and blocks. It has points with a time from 0 to 1 and any value. `curve.At(t)` gives the value. An empty one goes straight from 0 to 1.
2. **Between its points it is smooth and never swings past them.** A point can be a corner instead.
3. **`Animate` takes `curve.At`** where it takes `script.EaseOut` today. It ends with the last value of the curve, which it does not do now: it always ends with 1.
4. **Reading an entry with a curve stays fast** in dev builds, as reading one with a `Vec2` is.
5. **In the file** each point has a line of its own, so that changes are easy to see in git.

## In the editor

6. **A curve is a small picture in its row.** A click opens it large, right below the row. Drag points, double-click to add one, press Backspace to delete one, and switch a point between smooth and corner. A button gives ready-made shapes, such as `EaseOut`.
7. **The view fits the points,** since a curve can go below 0 and above 1. A drag is one step to undo.

## A field that holds a template

8. **A field with the tag `file:"template"`** gets the picker that images and models have. It holds the template's name, as `ctx.Spawn` takes it.

## Example and docs

9. `swarm` uses a curve for how its numbers and hits grow and fade, and the new picker for its templates. The guide gets a chapter with an exercise.

## Not included

Handles for the slope of a point, curves of colors, and a timeline.

## How you verify

1. Run `mise run editor swarm`, open the curve of the numbers, drag it, and see it in the game while it runs.
2. Choose another template for an enemy with the picker.

## Outcome

Built. It waits for the owner's review. It is as planned, with these details:

- In the file, a curve is just the list of its points: `size = [{ at = 0.0, value = 1.0 }, …]`, a line for each.
- Reading an entry with a curve takes 3.7 µs in a dev build, where one with only a `Vec2` takes 0.6. Before, a list like that took over 40. In a game for players it is 0.14 µs. `At` takes 1.3 µs in a dev build and 0.01 µs otherwise.
- Two points at the same time make a jump.
- A script can use `curve.At(t)` for several curves in one animation, which `swarm` does for the size and the fading. There, the animation itself is `Linear`, so that `t == 1` still says when it is over.
- Dragging rounds the time to a hundredth, and the value to about a hundredth of what the picture shows. Near its sides, the time becomes exactly 0 or 1.
- A ready-made shape goes from the first value of the curve to its last. There is one more of them, "There and back".
- `crowd` and `waves` have the picker for templates as well.
