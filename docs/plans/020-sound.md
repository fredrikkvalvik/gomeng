# Plan 020: Sound

**Goal:** a script can do everything with sound that the engine's own music does, and more, so that a game can build its own music system. Simple sounds stay one line.

```go
ctx.Play("assets/shot.wav") // as before

id := ctx.PlaySound(script.Sound{File: "assets/rain.wav", Volume: 0.4, Loop: true, Fade: 2})
if rain, ok := ctx.Sound(id); ok { // false when it is over
	rain.Pitch = 1.2
	ctx.SetSound(id, rain)
}
ctx.StopSound(id) // fades out over 2 seconds

ctx.SetGroupVolume("music", 0.3, 0.5) // quieter, over half a second
```

`Sound` has `File`, `Volume` (0 to 1), `Pitch` (0.25 to 4; 0 means 1), `Pan` (-1 to 1, a balance), `Loop`, `Group`, `Fade` (seconds, at both ends), `From` (seconds into the file where it begins) and `LoopFrom` (where it starts over, so that what is before is an intro).

## Rules

- **Ending.** A loop belongs to its entity, in its scene. When either goes, or it is stopped, it fades out. Other sounds play to their end. A sound that stands still ends at once. `Load` cuts everything.
- **Pausing.** A loop stands still when its entity does: at speed 0, unless that has `Realtime`. The `Music` component goes by real time, has no owner, and does not count among the loops.
- **Volume.** What is heard is the sound's volume × its group's × the player's setting. `SetVolume` is the setting, kept on disk. The group "music" counts for its second number, all others for the first. Each scene has its own group volumes; those of the current and the global scene are multiplied.
- **Limits.** Without `Loop`, as before: 4 alike, 24 in all, 0.04 s apart. A sound that is left out has an empty ID. There can be 24 loops.
- **Changing.** Volume, pitch, pan and group count at once, and fade at the end. Changing the rest is refused with a warning.
- **Saving.** Loops, except those that are fading out, and groups are part of `scene.State`. A file that is missing gives a warning.
- An ID is random, like that of an entity, so an old one never means another sound.

## Steps

1. All loops are mixed into one stream with one player, so that layers stay in time. The engine changes the samples for pitch and pan, gliding inside each read. Other sounds keep a player each. Buffers of 100 ms. Long files are decoded while they play. `Music` uses the same parts and works as before.
2. The calls above.
3. Reloads and saved games.
4. `gametest` shows each sound with its settings. A test script makes a cross-fade and layers without `Music`.
5. Games: hits in `swarm` vary in pitch, the cave in `quest` gets quiet wind, and its music is lowered while somebody talks.
6. Docs. The guide gets an instrument in `cards` that is played with the mouse.

## Not included

Effects such as echo, sounds with a place in the world (a script can work out volume and side), and a message when a sound ends.

## How the owner verifies

1. Build the instrument from the guide, and listen for clicks or gaps.
2. In `quest`, listen to the cave, talk to somebody and open the menu.
3. In `swarm`, listen to the hits. Everything else sounds as before.

## Outcome

Built, and waiting for the owner's review.

- **As in the file.** A sound with no settings comes out of the mixer sample for sample as it is in the file, WAV and OGG alike.
- **Layers** that start in the same update have the same place in their files after pauses, changes and reads of any size. The script `Band` in `engine/testdata/world/scripts` makes a cross-fade and layers without a `Music`.
- **Cost.** 24 short loops take under 2 % of one core. A long loop that has to be converted to 48,000 Hz takes about 2 % by itself.
- **In a real window,** with silent files and a probe: the device got a full second of sound each second, and Go's race detector found nothing. Nobody has listened yet.
- **`Sounds()` in `gametest`** gives the volume that is really heard, and has the `Music` too, so that a test can check a fade.
- **Too many loops** give a warning, because a loop that is missing is not noise that nobody hears.
- **New files:** `wind.wav` in `quest`, and `tone.wav` in `cards` for the guide. Both are computed, not recorded.
