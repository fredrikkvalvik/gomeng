# Plan 042: Maths for scripts

**Goal:** scripts say what they mean ("go towards the target") and do not spell out the arithmetic. A saved game goes on with the same luck.

`Vec3` has methods and `Vec2` has none. The example games write about 45 sums of vectors by hand, 15 lengths, 17 clamps, 11 conversions of angles, and four identical blocks that step towards a place. Three games have made their own random numbers. The plan comes from research into other engines, and a fresh agent tried the draft in a copy of the project, in both modes.

## Vectors

1. **`Vec2` gets the methods of `Vec3`:** `Add`, `Sub`, `Mul`, `Dot`, `Length` and `Unit`. The unit of a zero vector is zero.
2. **Both get four more:** `Distance(to)`, `Mix(to, t)`, `Toward(to, step)` and `Limit(most)`. `Toward` never goes past, and returns exactly `to` when it arrives, so `at == to` tells a hit.
3. **`Vec2` also gets** `Angle()` and `Rotated(degrees)`, and `script.FromAngle(degrees)` makes a vector from an angle. All are in degrees and clockwise, like `Rotation`.
4. **`Transform3D` gets `Front()`,** the way a model looks, as a `Vec3`. Turning works differently in 3D, so the helpers for angles in 2D would be wrong there. Cameras look the other way, and the comment says so.
5. **`MixVec2`, `MixVec3` and `MixColor` become the method `Mix`,** so there is one way to do it.

## Numbers and angles

In `engine/script`, beside `Mix`:

6. `Clamp(v, low, high)`, for whole numbers too. If low is above high it gives the middle, as `camera.Keep` does.
7. `Toward(from, to, step)` for numbers, `Wrap(v, low, high)`, and `Part(low, high, v)`, which is `Mix` backwards: how far a value is between two others.
8. `ShortestTurn(from, to)` and `RotateToward(from, to, step)`, in degrees. Both know that 350 and 10 are close, and the second returns exactly `to` when it arrives.
9. `Closer(haste, dt)`, the part of the way to go in this update, so that something slows down as it arrives, the same at any frame rate: `at.Mix(target, script.Closer(5, dt))`.

## Random numbers

10. **A package `random`** in `packages`, next to `collision` and `camera`, because it needs nothing from the engine.
11. **`random.New(seed, use)` returns a `Source`.** The name of the use is hashed into the seed, so the deck and the rewards of one run do not roll the same. The same seed always gives the same numbers, 0 too. `random.NewSeed()` gives a new seed for each run.
12. **Numbers:** `Int(n)` from 0 to n-1, `Float()` from 0 up to 1, `Between(low, high)` for floats, and `Chance(part)`.
13. **Lists:** `Pick`, `PickWeighted` with a function that gives the weight of each, and `Shuffle`, which returns a new list. An empty list, or weights that are all 0, stops with a clear message.
14. **A script keeps its `Source` in its state,** and both a reload and a saved game go on with the same luck. The number inside is an exported `int64`, because a `uint64` can be too large for a saved field.
15. A test fixes the numbers of one seed, so that an update cannot change them unnoticed.

`math/rand` stays right for what nobody needs to repeat, such as the pitch of a sound.

## What follows

16. **All examples, tests and the guide use these.** The two `dice.go` and the generator in `quest` go away. Seeded runs then roll differently than before.
17. **The packages too:** `camera` uses `Closer` and `Clamp` inside, and `collision.Distance` gives way to the method. The inner loops of `collision` and `swarm` keep their plain maths, since a method costs 0.3 to 0.5 µs in dev builds.
18. The guide gets a chapter on moving, aiming and luck, with an exercise.

## Tests

19. Each function is tested in both modes, with zero vectors and arrivals. One test saves a `Source`, loads it into a new game and compares the rolls.

## Not included

The direction from the arrow keys (plan 043), noise, matrices, quaternions, springs, and a type for angles.

## How you verify

1. Play `defense`, `swarm`, `quest` and `ferry`: moving and aiming feel as before.
2. Save in `defense`, load twice, and draw the same cards both times.

## Outcome

Built. It waits for the owner's review. It is as planned, with these details:

- **The games move as before.** Every scene of the examples ran for 27 seconds with the same keys, before and after the scripts changed, and the place, rotation and scale of everything was compared. All are equal, except the boat of `ferry`: when it rubs along something, the last digit of a number decides about small bumps, and it ends up to 2 cm away. The menus of `defense` and `swarm` show another random fight each time and cannot be compared.
- Runs with a seed roll differently than before. Two tests of `defense` depend on what a seed deals: `TestDeck` expects the same hand in another order, and `TestTowers` uses seed 4 in place of 2.
- `Mover`, `Circle` and the exercises with a circle keep their sine and cosine: their speed is in radians, and the guide lets the reader change the sine.
- `diceOf` in `swarm` stays as a small function, for "0 is another one every time".
- `collision` keeps a `distance` of its own inside, for speed.
- The pitch of a hit in `swarm` and the coin in the guide use `math/rand`, as nobody needs to repeat them.
