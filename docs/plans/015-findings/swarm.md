# Findings from `swarm`, the action game

The game is in `examples/swarm`, its tests in `engine/example_swarm_test.go`. Nobody has played it in a window yet: everything here comes from tests, simulated runs and measurements.

## 1. Missing in the engine

| What I wanted | How I got around it | How much it hurt | Other genres? |
|---|---|---|---|
| Remove many entities at once without a stutter. One `Destroy` takes 0.2 ms with 300 entities and 0.6 ms with 600, so beating 40 enemies at once costs 9 ms for that alone, in release too. | `swarm.go` hides the dead and removes four per update. `gems.go` reuses the oldest gem instead of removing it. | Awkward: the longest updates, and more code | Any game with many short-lived entities |
| Find what is near a point, such as all enemies in a circle | A grid of my own in `grid.go` | Awkward | Yes: tower defense, platformer |
| Keep a moving thing out of solid tiles | `around` in `hero.go`, and a copy of the solid cells in `ground.go` | Awkward: twice, once exact and once cheap | Yes: platformer, RPG |
| A bar for health, points and the boss. Scripts cannot change the `Size` of a `Panel`. | A sprite of 1 by 1 pixel with a scale, and its position corrected because it grows from the middle: `fill` in `effects.go` | Awkward | Yes, all |
| Let an enemy flash white. A `Tint` only multiplies, so nothing gets lighter. | Every sheet has its frames again in white, and `whiten` in `effects.go` switches `First` | Small, but it doubles the art | Yes |
| Follow with the camera, stop at the edge of the map, and shake | `follow.go` | Small | Yes, all with a map |
| Choose how loud one sound is | The volume is in the WAV files, so every change means making the file again | Small | Yes |
| Tell a new entity what it is before it runs. `Spawn` returns only an ID. | A message for each kind of thing: `Flight`, `Sized`, `Written`; and three templates for one gem | Small | Yes |
| Draw what is lower on the screen in front | Not done: enemies overlap in the order they came | Small here | RPG: more |
| The place of a child in the scene. `Position` is relative to its parent. | `blades.go` adds the hero's position itself | Small | Yes |

Nothing was blocking.

## 2. Awkward or surprising, and bugs

- **The first time a sound plays, the game stands still.** `sounds.play` decodes the whole file and brings it to 48,000 Hz inside the update. A WAV of 1.3 s at 22,050 Hz took 30 ms, one of 1.8 s 42 ms. To reproduce it, time `newSounds().play(path)` in a test. The same sounds saved at 48,000 Hz take under 0.3 ms, so I did that with all of mine except the music, which is streamed, and `click.wav`, which is from `cards`. The sounds of the other examples have 22,050 Hz.
- **`Destroy` looks at every entity in the scene again.** `game.destroy` calls `game.follow` for each entity that goes. Doing that once per update for all of them would probably solve the first row above.
- **`ctx.Entity(id)` searches the list from the start.** With 300 enemies that is about 40 % of an update in release, and 12 % in dev. A map from ID to entity would remove it.
- **Two games in one program cannot have scripts with the same name.** `script.Register` panics, and the tests in `engine` import all examples. My `Choice` stopped the whole test program because `cards` has one, and `Help`, `MainMenu` and `PauseMenu` would have been next. All my scripts are therefore called `Swarm…` in the scenes. The four proof games may collide in the same way when they are merged.
- **The two modes do not give exactly the same run.** With the same seeds, the number of beaten enemies differed by a few after five minutes, and then more. I think that compiled code rounds some multiplications differently, but did not check. Tests of a long run must allow for that.
- **Testing a game from outside is hard.** A test cannot see a script's private state, and in dev it cannot send the game's own messages, because their types exist only in the interpreter. I read texts, bars and entities instead, and added settings for tests: `Seed`, `Pace`, `Gain`, `Tough`.
- **There is no way to get a picture without a window.** To check my layout I wrote a throwaway program of 200 lines that draws a scene in software. `game.render` into a file would be worth a lot to anyone who works without a screen.

## 3. What the guide did not tell me

- The names for the `Side` of an `Anchor`. I guessed `top center`; the error message then listed the right ones.
- How to test a game. I learned it from `engine/examples_test.go`.
- Which packages of the standard library scripts can use. `math`, `math/rand`, `fmt` and `strconv` work.
- What costs time: how many entities or scripts are fine, and that a sound should have 48,000 Hz.
- That a `Tint` cannot make things lighter. It says "multiplied", but that is easy to miss.

Nothing I tried from it was wrong.

## 4. What worked well

- Scripts that ran the first time were the rule, in both modes. I found no difference between interpreted and compiled code other than the rounding.
- Messages kept the parts apart: weapons know nothing of enemies, and the bars nothing of the hero.
- `SetSpeed(0)` with `Realtime` made the level-up window and the pause simple.
- `Stack`, `Anchor`, `Theme` and `Panel` made four windows without a script for their looks.
- Data in Go tables: a kind of enemy, an upgrade or a level of a weapon is one line.
- Saving and loading in the middle of a run worked at once, although no script was written for it beyond `SaveState`.

## 5. Measurements

On an Apple M1 Max, without a window, while other agents used the computer. Drawing on the graphics card is not included. The budget is 16 ms.

**One script on each enemy, or one for all?** A throwaway scene in which enemies walk to a hero. The single script also kept them apart; the scripts on each did not. Milliseconds per update, the median of three rounds of 500:

| Enemies | Each, release | One, release | Each, dev | One, dev |
|---|---|---|---|---|
| 50 | 0.016 | 0.007 | 0.22 | 0.18 |
| 100 | 0.040 | 0.013 | 0.47 | 0.29 |
| 200 | 0.12 | 0.023 | 1.03 | 0.45 |
| 300 | 0.24 | 0.031 | 1.67 | 0.61 |

One script is 2.7 times as fast in dev with 300, and also needs no messages to know who is next to whom. I chose it for the enemies. Bolts, darts and effects have a script each, because there are few of them.

**The game itself**, with all weapons at their highest level and enemies that do not die: `go test ./engine -run XXX -bench 'BenchmarkSwarm$'`, and the same with `-tags dev`. Milliseconds per update, the median of three rounds of 1,000:

| Enemies | Release | Dev |
|---|---|---|
| 50 | 0.10 | 0.67 |
| 100 | 0.17 | 1.11 |
| 200 | 0.35 | 2.19 |
| 300 | 0.59 | 3.31 |

**A whole run** of 38,000 updates, played by the simulated player to a win: 0.20 ms on average in release and 0.84 ms in dev. In dev, 63 updates took over 8 ms, and the longest 20 ms. In release almost none took over 5 ms; before the two workarounds for `Destroy` and the sounds they were 10 to 27 ms.

**Where the time goes** with 300 enemies:

- Dev: over 90 % of the update is the interpreter. About a third of that is calls from scripts into the engine, such as `Entity` and `SetPosition`. Clearing away unused memory takes another two thirds of the update's processor time, mostly on other cores.
- Release: about 40 % is `ctx.Entity`, and a third `Destroy`, although only a few effects end in each update.
- Preparing 300 sprites for drawing takes another 0.17 ms.

So 300 enemies fit in a dev build with much room, and that is the limit in the game (`Most` on **Swarm**). The plan rarely has more than 200 alive. What limits the swarm is what a player can survive, not the engine.

**Balance.** The simulated player won 7 of 16 runs with different seeds; the others ended between 3:43 and 10:17. It sees everything and reacts at once, but does not plan ahead, so this says little about how hard the game is for a person.
