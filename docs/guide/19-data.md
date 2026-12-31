# Data

Most games have sets of things that work alike: enemies, weapons, cards. **Data** keeps their numbers in files, one entry for each thing, so that you can add an enemy or change a price without touching code.

## A type and its file

A script file says what an entry consists of:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("potions", func() Potion { return Potion{Price: 5} })
}

// Potion is what the shop sells.
type Potion struct {
	Name  string
	Price int
	Heals int // how much health it gives back
}
```

`"potions"` is the name of the file, `data/potions.toml`. You can choose any name but `sheets`, which is for [images that move](14-images-that-move.md), `tilegroups`, for [kinds of tiles](15-maps.md#kinds-of-tiles), and `actions`, for [keys](08-text-camera-and-input.md#reacting-to-the-keyboard). The function returns what an entry has where the file says nothing, so here a potion costs 5. The struct cannot have a field called `Key`, because every entry in the file has a `key` already.

```toml
format = 1

[[entry]]
key = "small"
name = "Small potion"
heals = 10

[[entry]]
key = "large"
name = "Large potion"
price = 12
heals = 40
```

Every entry has a **key** of its own, which scenes and other entries use to refer to it. It can have the letters a to z, digits, `-` and `_`. When you rename one in the editor, everything that refers to it follows. Saved games do not, so keep the keys once players have the game. What the player reads belongs in a field such as `name`.

Fields can be numbers, text, `true` or `false`, a `script.Vec2`, other structs, and lists of all of these. The comment of a field shows in the editor [when the mouse rests on its name](03-first-script.md#say-what-a-setting-means), also at the top of its column in the table.

## Using it in a script

A script has a field that refers to an entry, and you choose the entry in the editor:

```go
type Bottle struct{ Holds script.Ref[Potion] }
```

`Get` returns the potion itself:

```go
potion, ok := b.Holds.Get()
```

`ok` is false if the field is empty or the entry is gone. What you get is a copy: changing it changes nothing else.

`script.AllData[Potion]()` returns references to all entries, in the order of the file. A shop goes through them to show what it has.

Data is ready when the first script starts. Asking for it earlier, in `init` or in a variable outside of a function, is an error.

## Pointing at another entry

An entry can refer to another one in the same way:

```go
type Monster struct {
	Name  string
	Drops script.Ref[Potion] `optional:"true"`
}
```

In the file, that is `drops = "small"`. Without the [tag](04-settings-and-overlays.md#show-a-setting-in-the-scene), every monster would have to drop something. A script asks it like its own fields:

```go
if potion, ok := monster.Drops.Get(); ok {
	ctx.Log("dropped " + potion.Name)
}
```

A `Ref` is also good for what a script remembers and for messages: it is small, and `Get` always returns the numbers as they are now.

An entry can refer to everything that a script can, such as sounds and templates, but not to an entity: it has no scene. Let the entity refer to the entry instead.

## Changing data while you play

While you develop, a saved data file counts at once. Scripts get the new numbers the next time they ask, so ask when you need them instead of keeping a copy.

If a file cannot be read, the game keeps the data it has and says which line is wrong. A field that the type does not have, a number where text belongs, or a `Ref` to nothing gives a warning in the log. The rest of the entry still counts.

## Try it: a new tower and its card

In `examples/defense`, the towers, the cards and the enemies are data. Start the game with `mise run dev defense`, and begin a new game.

First, make the Archer much stronger. In `examples/defense/data/towers.toml`, change its damage from 2 to 20 and save. The next arrow already hits that hard. Change it back when you have seen enough.

Now add a tower at the end of the same file:

```toml
[[entry]]
key = "sniper"
look = { sheet = "things", frame = 6 }
does = "shoots"
template = "tower"
range = 8
pause = 3
projectile = "shot"
shot = { sheet = "shots", frame = 3 }
effect = "burst"
damage = 25
```

`look` and `shot` choose a picture: a frame of a sheet. This tower borrows those of the Ballista. `template`, `projectile` and `effect` are the [templates](06-scripts-that-work-together.md#making-and-removing-entities) of the tower, its shots, and what shows where they hit.

Then add its card at the end of `examples/defense/data/cards.toml`:

```toml
[[entry]]
key = "sniper"
name = "Sniper"
words = "Hits hard from very far away"
look = { sheet = "things", frame = 6 }
template = "card"
cost = 2
tower = "sniper"
copies = 10
```

With 10 copies in the deck, you soon draw one. The deck is made when a game begins, so go to the main menu and start a new one. The card is also among those that you can choose after a wave.

## Try it: the same in the editor

The editor shows data as tables. If you have just done the exercise above, first take the two sniper entries out of the files again.

1. Open the game with `mise run editor defense`. Click the arrow above the list of entities. Under **Data** are **cards**, **enemies** and **towers**, and the sheets with the images.
2. Click **towers**. The table takes the place of the game, with a row for each entry and a column for each field.
3. Double-click the number under **Damage** in the row of the archer, type `20` and press Enter. Press Cmd+Z to take that back.
4. Click the row of the ballista and then the **Duplicate** button above the table. The copy, `ballista-2`, is selected, and the panel on the right shows its values.
5. In that panel, change **Key** to `sniper`, **Range** to `8`, **Pause** to `3` and **Damage** to `25`. Press Enter after each.
6. Click **cards**, then the row of the ballista, and duplicate that too. Change its **Key** to `sniper`, **Name** to `Sniper`, **Words** to `Hits hard from very far away` and **Copies** to `10`.
7. Click the button next to **Tower** and choose **sniper**. All entries of `towers` are there, so your new one is too.
8. Press Cmd+S. Both files now have the new entry.

Press **Play**, start a new game, and the card is in your deck.

Now go back to **towers** and try to delete the sniper. The editor refuses, and shows that the card uses it.

Previous: [Physics](18-physics.md) | Next: [What goes inside an entry](20-inside-an-entry.md)
