# What goes inside an entry

An entry can hold structs and lists of them. This is a weapon that gets better with every level:

```go
type Weapon struct {
	Name   string
	Levels []WeaponLevel
	// …
}

type WeaponLevel struct {
	Words  string
	Damage float64
	// …
}
```

In the file, each level is in braces:

```toml
levels = [
  { damage = 6.0, words = "Flies at the closest enemy" },
  { damage = 10.0, words = "More damage" },
]
```

What a struct in a list does not say is 0, empty or `false`.

There are three ways to put things together:

- **What belongs to one entry goes inside it.** The levels of a bolt are of no use to anything else.
- **What several entries share is an entry of its own**, and they refer to it with a `script.Ref`. Two monsters can drop the same potion, and a change to it counts for both.
- **Things of different kinds, each with its own fields, are [blocks](#things-that-each-have-their-own-fields).**

## A choice between a few words

Give the words a type with a method `Choices`:

```go
type Rarity string

func (r Rarity) Choices() []string { return []string{"common", "rare"} }
```

A field of the type `Rarity` can then be one of these, and the editor has a menu for it. For anything else in a file, you get a warning.

## A picture out of a sheet

A field of the type `script.Sprite` says what something looks like. It has the same fields as the component: an animation, or a sheet and a frame of it. In `examples/defense`, each tower and each card has one:

```go
type TowerKind struct {
	Look script.Sprite
	// …
}
```

A script gives it to an entity as it is, with `script.Set(ctx, tower.Look)`.

In a file, it looks like this: `look = { sheet = "things", frame = 6 }`. In the editor, the field shows the picture, and a click lets you choose another one from all [sheets](14-images-that-move.md).

## Things that each have their own fields

Some cards draw cards, others give energy, and some do both. Such effects need different numbers: how many cards, or how much energy. For this, an entry can have a list of **blocks**. A block is a small group of values with a kind, and the kind decides which fields it has:

```toml
effects = [
  { kind = "draw", count = 1 },
  { kind = "energy", amount = 1 },
]
```

In Go, you write an interface that says what all the kinds can do, and a struct for each kind:

```go
type CardEffect interface{ Play(ctx script.Context) }

type DrawCards struct{ Count int }

func (d DrawCards) Play(ctx script.Context) { ctx.Announce(DrawAsked{Count: d.Count}) }

func init() {
	script.RegisterBlock("draw", func() DrawCards { return DrawCards{Count: 1} })
}
```

`script.RegisterBlock` gives the kind its name in files, and the values that a new block starts with. The struct cannot have a field called `Kind`.

The field of the entry has the type of the interface, `Effects []CardEffect`, and a script goes through the list:

```go
for _, effect := range card.Effects {
	effect.Play(ctx)
}
```

Every kind with the methods of the interface can be in that list, in any order and as often as you like. A field can also hold a single block: `Effect CardEffect`. It is `nil` if the file has none, so check that before you use it.

If a file has a kind that the game does not know, you get a warning, and the game goes on without that block.

Blocks are for data files. The fields of a script and what it remembers cannot have them. Let those hold a `Ref` to the entry.

## Try it: one more level for a weapon

This is a weapon with [levels](#what-goes-inside-an-entry), in a game of your own such as [Coin Hunt](05-first-own-game.md).

1. Create `scripts/weapons.go`. The script `Shelf` shows what the levels are:

```go
package scripts

import (
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterData("weapons", func() Weapon { return Weapon{} })
	script.Register(func() script.Script { return &Shelf{} })
}

// Weapon gets better with every level.
type Weapon struct {
	Name   string
	Levels []WeaponLevel
}

// WeaponLevel is what a weapon can do at one level.
type WeaponLevel struct {
	Words  string
	Damage float64
}

// Shelf shows the levels of a weapon in the Text of its entity.
type Shelf struct{ Weapon script.Ref[Weapon] }

func (s *Shelf) ScriptName() string { return "Shelf" }

func (s *Shelf) Update(ctx script.Context, dt float64) {
	weapon, ok := s.Weapon.Get()
	if !ok {
		return
	}
	lines := []string{weapon.Name}
	for i, level := range weapon.Levels {
		lines = append(lines, fmt.Sprintf("%d: %s, %g damage", i+1, level.Words, level.Damage))
	}
	ctx.SetText(strings.Join(lines, "\n"))
}
```

2. Create `data/weapons.toml`:

```toml
format = 1

[[entry]]
key = "bow"
name = "Bow"
levels = [
  { damage = 6.0, words = "Light arrows" },
  { damage = 10.0, words = "Heavy arrows" },
]
```

3. In the editor, make a scene called `shelf`. Add an entity in the middle with a **Text** and **Script: Shelf**, choose `bow` for its **Weapon**, and press **Play**. The game shows both levels.
4. Click the arrow above the list, then **weapons** under **Data**, and click the row of the bow. The panel on the right shows its levels as a small table.
5. Click the plus above that table. The new row, 3, is a copy of the last one.
6. In that row, double-click the cell under **Words**, type `Burning arrows` and press Enter. In the same way, change **Damage** to `15`. Drag the edge of the panel to make it wider if you do not see the cell.

The game shows the third level as soon as it is there. Press Cmd+S to keep it, or Cmd+Z until it is gone.

## Try it: a card that heals

The effects of the cards in `examples/defense` are blocks. This adds a kind that gives lives back.

1. Open the game with `mise run editor defense`, click the arrow above the list, then **cards** under **Data**, and click the row of the archer. The panel on the right has a line **Effects** with a button **Add**. Its menu offers **draw** and **energy**.
2. Leave the editor open, and make the file `examples/defense/scripts/cardheal.go`:

   ```go
   package scripts

   import "github.com/fredrikkvalvik/gomeng/engine/script"

   func init() {
   	script.RegisterBlock("heal", func() Heal { return Heal{Lives: 1} })
   }

   // Heal gives lives back.
   type Heal struct{ Lives int }

   func (h Heal) Play(ctx script.Context) { ctx.Announce(Healed{Lives: h.Lives}) }

   // Healed is announced when the player gets lives.
   type Healed struct{ Lives int }
   ```

3. The script `Rules` owns the lives, so it has to listen. In `examples/defense/scripts/rules.go`, add this method:

   ```go
   func (r *Rules) Heal(ctx script.Context, healed Healed) {
   	r.state.Lives += healed.Lives
   	ctx.Announce(r.status())
   }
   ```

   Then add `script.On(r.Heal),` to the list in `Handlers`, and save.
4. Go back to the editor. The menu of **Add** now has **heal** too. Choose it, change **Lives** to `2` and press Enter.
5. Press Cmd+S, then **Play**, and start a new game. You begin with 10 lives. Drag an Archer onto the map, and you have 12.

To undo all of it, press Cmd+Z until the effect is gone, save, delete `cardheal.go`, and take the two changes out of `rules.go`.

Previous: [Data](19-data.md) | Next: [Seeing an entry while you edit it](21-previews.md)
