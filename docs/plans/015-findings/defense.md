# Findings from `defense`

A tower defense with a deck of cards, in `examples/defense`. Nothing in the engine stopped it from being made. Paths below are from `examples/defense/scripts`.

## 1. Missing in the engine

| What I wanted | What I did instead | Hurt | Other genres too? |
|---|---|---|---|
| Two games with a script of the same name in one test program. `script.Register` panicked with "two scripts are named Bar", because `cards` has one too. | Every script is called `Defense…` (reason in `scripts.go`) | Blocking until renamed | Yes. It will hit all four games when they are merged |
| Ask another script something and use the answer at once, such as "who is in range?" | The tower announces `AimAsked` and gets `Aimed` two rounds later. Enemies announce where they are on every update, so that the horde has a copy (`horde.go`, `tower.go`) | Awkward | Yes |
| Find entities near a place | A loop over that copy (`near` in `horde.go`) | Awkward | Yes, action games most |
| The place of an entity or the pointer as seen from another entity. A card is dragged in the hand, but dropped on the map | Adding the positions of the two (`onMap` in `card.go`). It is only right because neither has a parent and the camera never moves | Awkward | Yes: everything with a map and something `Fixed` above it |
| Cancel an `After` | A number in the message, to ignore old ones (`HintOver` in `hint.go`) | Small, but see section 2 | Yes |
| Random numbers that can be saved, so that a loaded run has the same luck | A generator of 15 lines (`dice.go`) | Small | Yes: everything with chance and saving |
| Use a template inside a scene. The three cards to choose from look like `card.toml`, but had to be written out three more times in `main.toml` | Copied entities. A change to the look of a card must be made in four places | Awkward | Yes: shops, inventories, lists |
| A bar that fills. Scripts cannot change the size of a `Panel` | A sheet with 13 frames (`assets/health.png`) | Small | Yes: health and progress |
| Know when a sprite with `Once` has played | A timer that must fit `Frames` and `Rate` (`burst.go`) | Small | Yes |
| Draw a circle for the range of a tower | A large image, scaled (`marker.go`) | Small | Some |

## 2. Awkward or surprising, and bugs

I found no bug in the engine. These cost me time or gave the game a bug:

- **Messages overtake each other.** Every answer comes one round later. A card can be moved and dropped in one update. `Aiming` went by way of `Ground` to the marker, `AimingOver` went straight there and arrived first, so the marker stayed on the map. Now both go by way of `Ground`.
- **A timer outlives its purpose.** The horde always asked for the next enemy, and stopped when there were none. If a wave was over within 1.3 seconds of its last enemy, that timer sent an enemy into the building phase, and the next wave never ended. A simulation of 28 runs found it, once. `TestDefenseShortWave` guards it.
- **Saving in the middle of a gesture.** `SaveGame` ends animations, so the game waits until the cards are dealt. It must also wait while a card is held, or the card is saved in the air (`saver.go`). `cards` does not check for that. I read this from its code and did not reproduce it.
- **Keys go through windows.** An `Area` stops the mouse, but every script gets `KeyPressed`, also behind a menu. Each of them has to check if the game is paused.
- **A look without a window.** There is no way to get a picture of a game without opening one. To check positions, I wrote a small renderer of my own, outside of the repo.

## 3. The guide

Not told:

- That script names must be unique, and that this counts across all examples in the tests.
- In which order messages arrive when one is the answer to another. "Messages arrive in the same update" is true, but not enough.
- That a `Text` can have several lines. `\n` works.
- That a timer cannot be cancelled.
- How to test a game. `examples_test.go` shows it, but its helpers are inside the engine's package, so a game outside of this repo could not use them.

Told wrong: nothing that I noticed.

## 4. What worked well

- `cards` and `waves` together had nearly every pattern I needed, and the structure carried over.
- `Path` with `Blocked` made "would this close the last way?" a single call.
- Saving the whole game took a few lines, also with towers, a deck and offers in it.
- `Stack`, `Anchor` and `Theme`: the windows were right at the first try.
- The same scripts worked in both modes without a change.
- Simulated input. A test that plays a run takes 0.4 s in release and 2.6 s in dev, so I could balance the game with dozens of runs.

## 5. How long an update takes

100 enemies and 30 towers that shoot, on an Apple M1 Max, with a budget of 16 ms:

| Build | Average | Worst single update |
|---|---|---|
| Dev | 1.0 to 1.1 ms | 3.8 to 8.1 ms |
| Release | 0.2 ms | 1.0 to 4.2 ms |

Measured with `BenchmarkDefense`, five runs in dev and four in release, of 300 updates each. The enemies are spread along the road, and about 8 shots are in the air. The towers beat 18 of the enemies meanwhile, so 82 are left at the end. Other programs were running, which probably explains part of the worst ones.

This is the time of `game.step`: scripts, messages, new and removed entities, and layout. It leaves out drawing and finding what is under the pointer.

```sh
go test -tags dev ./engine -run '^$' -bench Defense -benchtime 300x
```

## Where the game differs from its assignment

- Cards are only played before a wave, so a Fireball could not hurt anybody where it is dropped. It lies there instead, and bursts when an enemy steps on it.
- Only grass can be built on, so a whole road could never be closed. The road therefore has a gap at a river with three places to cross.
