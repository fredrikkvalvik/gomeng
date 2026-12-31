# What a game is made of

## The words

A game is made of these. They mean the same in the editor, in the files and in code.

| Word | What it is |
|---|---|
| **Entity** | One thing in the game: a tower, a button, the camera. By itself it has a name and a place. |
| **Component** | One ability of an entity. `Sprite` shows an image, and `Text` shows words. [All of them](31-components.md) are listed on a page of their own. |
| **Script** | A component that you write, in Go. The engine calls it many times a second, and it decides what its entity does. |
| **Template** | A saved entity that can be placed many times. It is what something is made of. |
| **Scene** | A place with entities in it, such as a level or a menu |
| **Entry** | The facts about one kind of thing: an archer costs 3 and shoots 4 units far |
| **Table** | A list of entries of one type, such as all towers. It is to entries what a scene is to entities. |
| **Asset** | A file made elsewhere: an image, a sound, a model |

*Data* is the word for all tables together.

An entity can have a **parent**. It then moves, turns and scales along with the parent, the way a turret follows its tank.

In the editor, you open a place, which is a scene, a template or a table. You select a thing in it, an entity or an entry, and the **Inspector** on the right shows it. Every entry also has a **workbench**: a window of its own, for working on it at length.

### Making a kind of thing

Say your game has gems, some red and some small. Three pieces make them, and each answers one question:

| Question | Answer |
|---|---|
| What is a gem made of? | A template, with a sprite and a script |
| Which kinds are there? | A table, with an entry for each |
| Which kind is this one? | A field in the script, called `Kind`, that refers to an entry |

The script has the type of the entries and the field:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("gems", func() GemKind { return GemKind{Size: 0.5, Color: "#ffffff"} })
	script.Register(func() script.Script { return &Gem{} })
}

// GemKind is what all gems of one kind have in common.
type GemKind struct {
	Size  float64
	Color script.HexColor
}

// Gem makes its entity look like its kind.
type Gem struct{ Kind script.Ref[GemKind] }

func (g *Gem) ScriptName() string { return "Gem" }

func (g *Gem) Start(ctx script.Context) {
	if kind, ok := g.Kind.Get(); ok {
		ctx.SetTint(kind.Color.Color())
		ctx.SetScale(script.Vec2{X: kind.Size, Y: kind.Size})
	}
}
```

To try it, save this as `examples/mover/scripts/gem.go`, and open that game with `mise run editor`. The next chapters explain each step, so come back later if one is unclear.

1. In the editor, click the arrow above the list. This leads to the project, which has all scenes, templates and tables.
2. Click **gems** under **Data**, then the plus above the table. In the inspector, set its `Key` to `ruby`, click the small box of its `Color`, and pick a red. Add another one with the key `pearl` and the `Size` 0.3.
3. Go back to the project. Click the plus above the list, choose **New Template**, and call it `gem`. Click its entity in the list. Click **Add component** on the right, and choose **Sprite**. Set its `Image` to `square.png`. Click **Add component** again, type `gem`, and press Enter: your script is found, and the entity gets it. The editor shows it as **Script: Gem**. Press Cmd+S.
4. Go back to the scene `main`. In the panel **Files**, choose **Templates** in the menu, and drag `gem` into the scene, twice.
5. Select each one, and choose its `Kind` in the inspector.
6. Click **Play**. Each gem looks like its kind.

To make all rubies larger, change the `Size` of that entry. To add a third kind, add an entry.

In a real game, scripts make most of the things. A script that makes one tells it in a [message](06-scripts-that-work-together.md#sending-messages) which kind it is. `examples/defense/scripts/tower.go` does both: its `Start` is for a tower that you put in the scene, and `Become` for one that a card builds.

## What a game looks like

The example game in `examples/mover` has these parts:

| File or folder | What is in it |
|---|---|
| `game.toml` | The [settings of the game](03-first-script.md#the-settings-of-a-game): its title and size, and which scene to start with |
| `main.go` | Starts the game. You never have to change it |
| `scenes/` | The scenes |
| `scripts/` | The scripts, one per file |
| `assets/` | Images, models, sounds and fonts, in folders of your own if you like |

A game can also have a `templates/` folder, which the chapter [Scripts that work together](06-scripts-that-work-together.md) explains, and a `data/` folder. In there are the frames of [images that move](14-images-that-move.md), and the [numbers](19-data.md) of things such as enemies and cards.

This is its whole scene, `scenes/main.toml`:

```toml
format = 1

[[entity]]
id = "k3f9a2"
name = "Square"
position = [320.0, 240.0]

[[entity.component]]
type = "Sprite"
image = "assets/square.png"

[[entity.component]]
type = "Script"
name = "Mover"
fields = { Radius = 120.0, Speed = 2.0 }
```

There is one entity with two components. The position counts from the top left corner, and Y grows downwards. It is in [units](10-look.md#units), and in this game a unit is one pixel. `fields` holds the settings for the script.

Previous: [Install and try Gomeng](01-install.md) | Next: [Add something of your own](03-first-script.md)
