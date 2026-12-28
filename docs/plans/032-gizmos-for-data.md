# Plan 032: Gizmos for data

**Goal:** see and drag the range of a tower, an enemy or anything else in the data, right in its preview.

One agent researched how other tools show the ranges of things that are not in a scene, without seeing a draft. Another reviewed the draft, mainly for being too narrow. The owner said yes to the plan.

## Shapes
1. **Same tags as in scripts:** `radius`, `box` and `point`, on fields of data and inside blocks.
2. **They are drawn around the preview's own entity,** which starts in the middle, where a preview normally puts its thing.
3. **Only the entry's own values.** To change something in an entry it refers to, follow the arrow there.
4. **A value that is not in the file is dashed,** and does not count for how far the view zooms out, unless its field has the focus. A wall in `defense` has a starting range that it never uses.
5. **A tag on a type without a preview** gives a warning in the log.

## The view
6. **Close up, as before,** until the user is in a field with a shape or presses a small button in the preview. Then it zooms out until everything fits.
7. **It goes back** when the pointer has left the preview and no such field has the focus.
8. **It never moves during a drag,** and never shows more than four screens, so a typo cannot ask for a huge picture.

## Dragging
9. **The game gets the new value when the user lets go.** Until then, the editor draws the shape and the number. Every change of data starts the preview over.
10. **One drag is one undo,** and Escape cancels. So does a change of the entry from elsewhere. A click still starts the preview over.

## Steps
11. Make the handles of the scene panel usable in both places, with no change to how scenes work.
12. The preview, with tests.
13. Tags for the towers in `defense` and the enemies in `swarm`, and a section with an exercise in the guide.

## Not included
Off-centre boxes, cones and paths, zooming by hand, and seeing the range of an entry inside a scene. An off-centre box would be the first to add, for hitboxes: a tag that names a `Vec2` next to it as the middle.

## Agreed at the same time, as a separate commit
In the editor, `main` instead of `main.toml`, and a search field above the list of entities.

## Outcome
Built as planned. The scene behaves as before, and its tests did not change.

- The button lies on the preview, so FluidUI counts moving onto it as leaving. The view stays wide while the pointer is on it.
- The button is only there if a value that is in the file has a shape. For others, there is the field.
- Small shapes, such as the body of an enemy in `swarm`, are visible close up as well.
- Tags on data without a preview give their warning together with those about misspelled tags.
- Dragging, cancelling, undoing and a tag that is added while the editor is open were tried in the real editor on a copy, with `defense`. In `swarm`, the shapes were looked at. Values in blocks have only been tried in the tests, because no example has one with a shape.

While the Mac was asleep, the tests that start a real game failed: Ebitengine finds no screen then, and `engine.Run` crashes. That was so before this plan.
