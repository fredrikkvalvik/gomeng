# Plan 046: Trajectories

**Goal:** design how something gets from one place to another, by dragging in the editor while it flies. It is for projectiles first, but also for a jump, a card that flies to the hand, or a coin that goes to the counter.

The owner has decided that the editor describes the base trajectory only. Following a target, missing and hitting are up to the game's code. The projectile and the effect where it lands are chosen in the tool too. It builds on curves (044) and previews (045).

## In a game

1. **`script.Trajectory` has a shape and a pace.** The shape is a list of points between the start and the end, smooth or with corners, so that something can bounce. A shape can also go past the end or around it.
2. **The pace is a `Curve`: how far along the way it is, over time.** Steep is fast, flat stands still, and down goes back. It begins at the start and ends at the end, so it always arrives.
3. **It fits any two places.** A choice says what the arc does:
   - *Up:* always up, whichever way it is shot. It is for games seen from the side, and for 3D.
   - *Sideways:* it turns with the direction. It is for games seen from above.

   A longer way has a larger arc, or the same one in units, by another choice.
4. **The game asks where it is:** `at := kind.Flight.At(part, from, to)`, or `At3D`. `to` can be another place in every update, to follow a target or to miss. `Heading` and `Heading3D` give the direction, to turn an arrow. How long a flight takes is up to the game.

## In the editor

5. **The preview shows the way,** with a handle on each point, and dots at equal times, so that one sees where it is fast. The function of the preview says between which two of its handles it goes.
6. **The projectile flies along it again and again,** and the effect plays where it lands. Both are templates, with a sprite or a model, chosen with the picker of plan 044. The game's own code flies them in its preview function, in about ten lines.
7. A drag shows at once, and Escape takes it back.

## Example and docs

8. **`defense`:** each tower gets a `flight`, a `projectile` and an `effect`. Arrows fly straight, and cannon balls in an arc.
9. The guide gets a chapter with an exercise.

## Not included

Paths that lie in the world, such as the way of enemies, a timeline to drag, wobble and spin.

## How you verify

1. Run `mise run editor defense`, select the cannon among the towers, and drag its shot while it flies.
2. Draw a pace that starts slowly, and see it in the preview and in the game.
3. Move the target closer and further away, choose another projectile and another effect.
