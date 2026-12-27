# Plan 013: Time and sound (milestone 6, part 4 of 5)

**Goal:** `cards` feels alive. Cards glide instead of jumping, the pause menu really pauses, and there are sounds and music. Each of these takes a script only a few lines.

## 1. Timers
- `ctx.After(0.5, Reload{})` sends a message to the script's own entity after half a second. The handler is an ordinary `script.On` method.
- This replaces counting down in `Update`, as `waves` does in three scripts today.
- Timers carry on after a script reload and in a new version of the game. That is the risky part, because the message is the game's own type, so I try it first in the interpreter.

## 2. Animation
- One general function: `ctx.Animate("rise", 0.2, script.EaseOut, func(ctx script.Context, t float64) { ... })`. The engine calls the function on every update, with `t` going from 0 to 1 along the curve in 0.2 seconds.
- The function can change anything: a position, a color, a number in a text, the camera's place, or several at once. The engine does not know what it is.
- A curve is an ordinary function too, `func(t float64) float64`. A few come with the engine, and a game can write its own.
- `script.Mix(from, to, t)` gives the number in between, and `script.MixVec2` does the same for positions.
- The last call always has `t` at exactly 1, so things end up in the right place, and the function can start what comes next.
- The name decides what replaces what: a new "rise" on the same script stops the old one. `ctx.StopAnimation("rise")` stops it where it is.
- A function cannot be moved to a new version of the scripts. When scripts reload or the game is rebuilt, running animations therefore jump to their end first.
- Every entity gets a `Tint`: a color that everything it shows is multiplied with, children included. Its fourth channel is how much there is to see. One thing thus covers fading out, flashing red and turning gray.

## 3. Pause and game speed
- `ctx.SetSpeed(0)` pauses the game, 1 is normal, and 2 is twice as fast. At 0, `Update`, timers and animations stand still.
- The mouse, buttons and messages always work, so a pause menu can be used.
- An entity with the new `Realtime` component ignores the speed, with everything below it. A menu can then fade in while the game is paused.
- Faster means more updates, not longer ones, so nothing flies through a wall at double speed.
- Going to another scene sets the speed back to 1.

## 4. Sound
- `ctx.Play("assets/hit.wav")` plays a sound once. WAV and OGG files work.
- A `Music` component on an entity plays a file over and over. If the next scene has the same music, it carries on; if not, one fades into the other.
- Sounds and music each have a volume, which scripts can set.
- `Theme` gets a sound for buttons, so all of them click without a script.
- Many of the same sound at once are limited, so that ten hits are not a blast of noise.
- The editor is silent until you press Play. Pause and Stop there silence everything.

## 5. Examples, tests and docs
- `cards`: cards are dealt with a glide, rise smoothly and slide back. Windows fade in, the pause menu pauses, and there are sounds and music.
- `waves`: a button for double speed, and timers instead of counting.
- I make the sounds and a short piece of music with a small program, so there are no licences to think about.
- Fast tests in both modes for timers, animations, reloading halfway, speed and which sounds are asked for. The tests make no noise.
- The guide gets a chapter on time and one on sound. The working docs follow, and your review of plan 012 is recorded.

## Not included
Animated sprites, particles, ready-made chains of animations, sound that depends on where something is, and a settings menu. Volumes are not remembered between runs until saving comes in part 5.

## How you verify
1. Run `mise run editor cards` and play a turn: the cards glide, and you hear them.
2. Open the menu while cards are moving: they stop in the air, and go on when you resume.
3. Change the function that makes a card rise, save, and point at a card: it moves in the new way.
4. Run `mise run editor waves` and switch to double speed.

## Decided at sign-off

- One general function for animation, instead of one for each thing that can change. Owner's idea.
- One `Tint` instead of an opacity and a color. The owner pointed out that these are channels of the same thing. Masks and shaders wait until a game needs them.
- Music goes on while the game is paused with `SetSpeed(0)`.
- Animated sprites go into part 5.

## Outcome

Built 2026-12-27. The owner approved it and went on to part 5.

Different from the plan:

- A timer's message goes only to the script that asked for it, not to the others on its entity. `After` is refused if that script has no handler for it.
- The speed is at most 10, because every whole number is an update more.
- A card rises 14 pixels instead of 24. With 24 it left the pointer and fell down again.
- The music in `cards` is in the global scene, so all scenes share it.

Checked in the real editor with silent copies of the sounds: both examples play, the sound device opens, and scripts reload while playing. Not checked: how it sounds, and the pause menu with a real mouse.
