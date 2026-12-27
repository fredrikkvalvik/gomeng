# Findings: climb, a platformer

Built without changes to the engine, in 24 script files of 1,340 lines. File names are in `examples/climb/scripts`. The game has only been played by its tests, never in a window.

## 1. Missing in the engine

| Wanted | How I got around it | Hurt | Other genres |
|---|---|---|---|
| Move a box over a map until it hits something | `body.go`, 98 lines: goes through every column or row on the way | Awkward: the largest piece of code that is not about this game | Action and RPG, if they do not walk by cells |
| Know who touches whom | `hero.go` has a list of names with a box for each. On every update it calls `FindAll` for each name, compares, and sends `Touched` | Awkward | All with shots, pickups or enemies |
| The size of another entity | Written down again in that list. A script can read `Sprite().FrameSize`, but not the size of an image or an `Area` | Awkward | Same |
| Place copies of a template in a scene | `level.go`: coins, springs, goblins and flags are painted as marker tiles, and replaced by templates at the start. Things with settings of their own (lifts, urchins) are written out in full in each scene | Awkward. Painting coins is a nice way to work, but the markers use up tiles, and a template's settings cannot differ from copy to copy | All with levels made by hand |
| A camera that follows, and stops at the edges of a map | `follow.go`. A script cannot ask how large the screen is, so 320 and 180 are written there again | Awkward | All with maps larger than the screen |
| Something about another script, such as which way the hero faces | `follow.go` reads the hero's `Scale().X`. The hero works out how a lift moves from its last position | Small | All |
| Move between menu buttons with the keys | Enter does the main thing in each menu. The rest needs the mouse, in a game that is otherwise played with the keyboard | Awkward | All that use the keyboard |
| The size of a tile from `script.Map` | `half` in `body.go`: the middle of the first cell | Small | All with maps |
| Mirror a sprite | `face` in `effects.go`: scale of -1. It works, but also mirrors the children | Small | All seen from the side |
| Fade from one scene to the next | `curtain.go`, in the global scene | Small | All |
| A background that moves slower than the map | `drift.go` | Small | Mostly platformers |

Nothing was blocking.

**What would make the collisions simple:** one call on the map, such as `tiles.Move(box, from, by, rules)`, with groups that are walls and groups that are only in the way from above, as plain data like `PathRules`. It returns where the box ends up and which sides were hit. It must look at every cell on the way. That replaces nearly all of `body.go`. Besides that, a way to ask which entities overlap a box, using the size of their `Area`. Lifts would still need code of the game's own: about 25 lines in `hero.go`.

## 2. Awkward or surprising

**Two examples cannot have a script with the same name.** The registry of `script.Register` is one per program, and a release test of package `engine` has the scripts of all examples in it. `climb` had a `Goblin` like `cards`, and every test stopped with `panic: script: two scripts are named Goblin`. All script names in `climb` therefore begin with `Climb`. To reproduce: import two packages with a script of the same name in one test. *The other three games can run into this when they are merged*, for example with `MainMenu`, which `cards` has.

**A jump by `KeyPressed` comes one update late.** Messages are delivered after all scripts have updated, so the handler can only change what the next update does. Measured with the key pressed before update 1:

| Update | `KeyPressed` | `KeyHeld`, compared with the last update |
|---|---|---|
| 1 | 0 pixels | 4.9 pixels up |
| 2 | 4.9 | 9.6 |

That is 1/60 s more. `hero.go` uses `KeyHeld`. Springs and stomps go by two messages (`Touched`, then `Bounced`), but both arrive in the same update, so nothing is lost there.

**A lift must be before the hero in the scene.** Scripts update in the order of the scene. With the lifts first, the distance between hero and lift stays the same to 0.001 pixels in 200 updates. With the lifts after the hero, it slid between 8.6 and 10.9 pixels, because the hero follows where the lift was. Entities made by `Spawn` always come last, so a lift from a template would have this problem, and there is no way to say "update after the others". The camera and the background depend on the order too.

**The first picture of a new scene is from before its scripts start.** `SwitchScene` loads the scene at the end of an update, and `Start` runs in the next one. In between, a frame is drawn. To reproduce: call `g.switchScene("level2")` and look at the entities before the next `g.step`. The camera is at 160, 90, where the file has it, instead of 160, 406, and the painted markers are still on the map. In `climb` the curtain hides it.

**An announcement that nobody handles gives a warning,** also when that is fine. `Run` announces the time every second. In the menu nothing shows it, so `Run` has to know when it is not being played.

**One method takes one type of message.** `saver.go` has three methods with the same body, because three different messages should save the game.

**Saving moves animations to their end.** It is documented, and `cards` waits a second for that reason. I had to do the same, or a save at the start of a level would cut off the curtain.

**In tests, stacks are placed only when something needs it.** The position of a button is 0, 0 until the first `g.step`, so a test that clicks at once misses it without any message.

Apart from these I found no bugs.

## 3. The guide

- It recommends `KeyPressed` for a jump. For a platformer that is one update too late, see above.
- It does not say in which order scripts update, or that spawned entities come last.
- It does not say that `Start` runs an update after `SwitchScene`.
- It does not say that a sprite is centred on its entity. I found it in `engine/api/sprite.go`.
- It does not say that layers can be negative, which is what a background needs, or that a scale of -1 mirrors.
- It says nothing about testing a game. I learned that from `examples_test.go`, whose helpers are private to package `engine`, so a game outside of this repository cannot be tested that way.

## 4. What worked well

- Messages kept things apart. The hero knows nothing of coins, springs or goblins but their names and sizes, and a new kind of thing is one script and one template.
- The global scene is the right place for lives, time, saving and the curtain.
- Saving the whole game with one call. Continue worked the first time, with coins, lifts and time as they were. A save takes about 5 ms.
- Compiled and interpreted scripts gave the same game: the test plays all three levels in both, and finishes with the same time and coins.
- Speed was no problem. With 61 entities, an update of level 3 takes 0.23 ms interpreted and 0.01 ms compiled.
- Templates with an `Anchor` for the HUD and the pause menu: all levels share them.
