# Plan 031: Gizmos

**Goal:** change sizes, ranges and places by dragging them in the scene, as well as typing numbers.

One agent researched how other editors do this, without seeing the draft. Another tried the uncertain parts on a copy of our code.

## Fields of your scripts
1. **A tag asks for a handle:** ``Radius float64 `gizmo:"radius"` ``. The field stays a plain number. Unreal has this too, and Unity users keep building it themselves.
2. **Three kinds, because our games use these:**
   - `radius`: a circle around the entity.
   - `box`: how far something reaches to each side.
   - `point`: a place next to the entity.
3. **Values are in units,** measured from the entity as its siblings see it. In an isometric scene, a circle becomes an oval.
4. **The name and value are shown** at the handle while you point at it or drag it.
5. **A wrong or unknown tag** gives a warning in the log.

## Sizes and transforms
6. **`Panel`, `Button` and `Area` get handles that change their `Size`,** not their scale, so borders and text keep their shape. Both sides move, because the position is in the middle.
7. **Other things you can see get handles to scale and rotate,** around their position. Shift keeps the proportions, or turns in steps of 15 degrees.
8. **No such handles** on maps, cameras, or things too small on the screen. What a `Stack` or `Anchor` places can still be resized, but not scaled or turned.

## Using them
9. **No modes.** Unity and Godot switch between moving, turning and scaling with keys. Of 490 entities in our examples, 1 is turned and 4 are scaled, so I would rather show everything on the selected entity.
10. **Handles keep their size on the screen.** The nearest one wins. A press without a drag is an ordinary click, so you can still select what is behind it.
11. **A drag is one undo,** and Escape cancels it. Values are rounded to what you can see.
12. **While playing,** handles for script fields work, so you can tune a range live. The others are off, like moving.

## Finishing
13. **Examples:** tags in `mover`, `family`, `quest`, `looks` and `swarm`, only where the shape is true. A foe that walks sideways gets no circle.
14. **Tests** cover turned, stretched, mirrored and isometric parents. Handles that ignore the parent are a common bug in other editors.
15. **Guide:** a section and an exercise.

## Not included
- **Data, such as the range of a tower.** This is plan 032. The handle would be in the preview, but the range of an archer is three times as wide as the part shown now, so the tower would look much smaller.
- Paths and directions, since no game has such a field yet. Also snapping, zooming, and handles that a game draws itself.

## How you verify
1. `mise run editor mover`: drag the circle of the square, also while it plays.
2. `mise run editor quest`: resize a panel, turn a sprite, and undo both.
3. Do the exercise in the guide.

## Answers
The owner said "Go" to the plan, which shows all handles at once. How far a preview may zoom out is a question for plan 032.

## Outcome
Built as planned, with one change to point 7. FluidUI does not say whether Shift is held while the mouse is down, and we do not change FluidUI. So corners always keep the proportions, handles on the sides change one direction, and a rotation stops at every 15 degrees when it is close.

- A `Panel` and an `Area` on the same entity would have handles in the same place, so only the first `Size` that is set has them.
- `Trap` in `defense` got a tag as well, and so did `Shuttle` in `climb`, until the review. `Blades` in `swarm` did not: its radius is that of one blade.
- A circle or box that looks smaller than a few points cannot be dragged, or else it would be in the way of moving the entity. The inspector still changes it.
- A `point` at 0, 0 lies on the middle of its entity, so a drag from there moves the point.
- The geometry is tested with turned, stretched, mirrored and isometric parents, in units and in pixels. Dragging, undoing and playing were tried in the real editor on a copy.

### Review
The owner tried `mover` and saw that its circle moves along with the square while the game plays, although the square flies around a fixed place. `Circle` in `family` and `Move` of `Shuttle` in `climb` had the same mistake.

A prototype of tags such as `gizmo:"radius,from=start"` worked, but the owner's answer is simpler: a gizmo is around its own entity, so the setting belongs on the entity in the middle. The three tags are gone. The guide has the rule and an exercise with a moon. The lifts in `climb` were not split in two: the hero and the tests compare their positions with those of their siblings, and there are 20 of them.
