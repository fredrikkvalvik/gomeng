# Sound

The package `sound` plays sounds and music. A game that uses it has `sound.New()` in the list in `scripts/scripts.go`, as every new game does:

```go
func Host() *script.Host { return script.NewHost(sound.New()) }
```

`sound.Play` plays a sound once. The sound is a WAV or OGG file in `assets/`, and the script has a [setting](04-settings-and-overlays.md#show-a-setting-in-the-scene) for it. This is from the script of `examples/bird`:

```go
type Bird struct {
	Wings script.SoundRef
	// …
}
```

In the editor, **Wings** is set to `jump.wav`. In the code, the bird plays what was chosen:

```go
sound.Play(ctx, b.Wings)
```

When many things happen at once, some of the same sounds are left out, so that they do not become noise.

**Music** is the component `sound.Music`. Its `File` plays over and over while the scene runs, as loud as `Volume` says, from 0 to 1. If the next scene has the same music, it plays on; otherwise one fades into the other. Put it in the [global scene](06-scripts-that-work-together.md#going-to-another-scene), and all scenes have it.

When a script changes the `sound.Music` of an entity, the old fades into the new. An empty `File` ends it. Here, `Cave` is a field of the script with the type `script.SoundRef`:

```go
script.Set(ctx, sound.Music{File: p.Cave, Volume: 0.6})
```

Only one music plays at a time: the one in the current scene, or else the one in the global scene.

**Buttons** get their sound from the component `sound.Buttons`. It counts for its entity and everything below it, and one in the global scene counts for the whole game. So all of them click without a script.

`sound.SetVolume(ctx, 0.5, 0)` sets how loud the whole game is: first the sounds, then the music. `sound.Volume(ctx)` returns both. This is for the settings of the player, and is still there when the game is started again.

## Sounds that you can change

`sound.Start` plays a sound with settings, and returns its ID:

```go
rain := sound.Start(ctx, sound.Sound{File: w.Rain, Volume: 0.4, Loop: true, Fade: 2})
```

| Setting | What it does |
|---|---|
| `Volume` | From 0 to 1. It has to be there: without it, the sound is silent |
| `Pitch` | 2 is twice as high and as fast, and 0.5 half. From 0.25 to 4; if you leave it out, the sound is as in the file |
| `Pan` | From -1, only on the left, to 1, only on the right |
| `Loop` | Plays the sound over and over |
| `Fade` | How many seconds the sound takes to come in, and to go away when it is stopped |
| `From` | How many seconds into the file it begins |
| `LoopFrom` | How many seconds into the file a loop starts over. What is before is an introduction, heard only once |
| `Music` | It is music, so it is as loud as the player wants the music |

With the ID, you can change the sound while it plays, and stop it:

```go
if playing, ok := sound.Get(ctx, rain); ok {
	playing.Pitch = 1.2
	sound.Set(ctx, rain, playing)
}
sound.Stop(ctx, rain)
```

`ok` is false when the sound is over. `File`, `Loop`, `From` and `LoopFrom` stay as they were at the start. You hear a change after one to three tenths of a second.

A sound that loops belongs to the entity whose script started it. It fades out when that entity or its scene goes, and stands still when the game's speed is 0. Give the entity a `Realtime` component to let it go on in a pause. Other sounds always play to their end.

Sounds go on where they were after a change to a script. For that, keep the ID in an exported field, such as `Playing string`: other fields are forgotten, and the script could no longer stop its sound.

**A little variation** keeps a sound that is heard often from getting dull. Give each one a slightly different `Pitch`:

```go
sound.Start(ctx, sound.Sound{File: h.Hit, Volume: 1, Pitch: 0.9 + 0.2*rand.Float64()})
```

**Your own music.** Loops that start in the same update stay exactly in time. So you can start a tune and its drums together, the drums with the `Volume` 0, and let them be heard when a fight begins. Set `Music: true` on both, so that the player's setting for music counts for them.

## Try it: an instrument

In `bird`, make an instrument that you play with the mouse: left and right move the sound to that side, and up and down change how high it is.

1. Create `examples/bird/scripts/instrument.go`:

```go
package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

func init() {
	script.Register(func() script.Script { return &Instrument{} })
}

// Instrument plays a tone while the left button of the mouse is down.
type Instrument struct {
	Tone    script.SoundRef
	Playing string // the ID of the tone
}

func (i *Instrument) ScriptName() string { return "Instrument" }

func (i *Instrument) Update(ctx script.Context, dt float64) {
	mouse, seen := input.Pointer(ctx), view.Shown(ctx)
	if !mouse.Inside || !input.KeyHeld(ctx, script.MouseLeft) {
		if i.Playing != "" {
			sound.Stop(ctx, i.Playing)
			i.Playing = ""
		}
		return
	}
	if i.Playing == "" {
		i.Playing = sound.Start(ctx, sound.Sound{File: i.Tone, Volume: 0.5, Loop: true, Fade: 0.2})
	}
	if tone, ok := sound.Get(ctx, i.Playing); ok {
		// Both go from -1 to 1.
		right := (mouse.Position.X - seen.Center.X) / (seen.Size.X / 2)
		up := (seen.Center.Y - mouse.Position.Y) / (seen.Size.Y / 2)
		tone.Pan, tone.Pitch = right, math.Pow(2, up)
		sound.Set(ctx, i.Playing, tone)
	}
}
```

2. Run `mise run editor bird`. Click the arrow above the list of entities and then the plus. Choose **New Scene**, type `band`, and press Enter.
3. Click **+** to add an entity, and add the script **Instrument** to it. Choose `coin.wav` for its **Tone**.
4. Press **Play**, hold the mouse button on the game, and move the mouse. The coin rings over and over, and follows the mouse.

In the editor, you hear the game only while it plays. **Pause** and **Stop** silence it.

Previous: [Time](12-time.md) | Next: [Images that move](14-images-that-move.md)
