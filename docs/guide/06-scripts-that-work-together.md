# Scripts that work together

So far, every script minds its own entity. In this chapter, enemies come into [Coin Hunt](05-first-own-game.md): they walk across the screen, the player beats those that come close, and each one gives gold.

Create `scripts/enemies.go` in the folder of the game. The next sections explain what is in it:

```go
package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Spawner{Count: 5, Pause: 1} })
	script.Register(func() script.Script { return &Enemy{Speed: 80, Health: 1, Reward: 1} })
	script.Register(func() script.Script { return &Sword{Reach: 60, Strength: 3} })
}

// EnemyDue tells the spawner that it is time for the next enemy.
type EnemyDue struct{}

// Damage hurts the entity it is sent to.
type Damage struct{ Amount float64 }

// EnemyDied is announced by an enemy that has no health left.
type EnemyDied struct{ Reward int }

// Spawner makes a wave of enemies, and goes to a scene when all of them are beaten.
type Spawner struct {
	Template script.TemplateRef
	Count    int
	Pause    float64         // seconds between two enemies
	Next     script.SceneRef `optional:"true"`

	Made, Died int // how far the wave is
}

func (s *Spawner) ScriptName() string { return "Spawner" }

func (s *Spawner) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Make), script.On(s.CountDead)}
}

func (s *Spawner) Start(ctx script.Context) { s.Make(ctx, EnemyDue{}) }

func (s *Spawner) Make(ctx script.Context, due EnemyDue) {
	if s.Made == s.Count {
		return
	}
	s.Made++
	ctx.Spawn(s.Template, ctx.Position())
	ctx.After(s.Pause, EnemyDue{})
}

func (s *Spawner) CountDead(ctx script.Context, died EnemyDied) {
	s.Died++
	if s.Died == s.Count && s.Next.IsSet() {
		ctx.SwitchScene(s.Next)
	}
}

// Enemy walks to the left, and comes in again on the right.
type Enemy struct {
	Speed  float64 // units per second
	Health float64
	Reward int
}

func (e *Enemy) ScriptName() string { return "Enemy" }

func (e *Enemy) Handlers() []script.Handler { return []script.Handler{script.On(e.TakeDamage)} }

func (e *Enemy) Update(ctx script.Context, dt float64) {
	at := ctx.Position()
	at.X = script.Wrap(at.X-e.Speed*dt, -20, 660)
	ctx.SetPosition(at)
}

func (e *Enemy) TakeDamage(ctx script.Context, damage Damage) {
	if e.Health <= 0 {
		return
	}
	e.Health -= damage.Amount
	if e.Health <= 0 {
		ctx.Announce(EnemyDied{Reward: e.Reward})
		ctx.Destroy(ctx.Ref())
	}
}

// Sword hurts every enemy that is close to its entity.
type Sword struct {
	Reach    float64 `gizmo:"radius"`
	Strength float64 // damage per second
}

func (s *Sword) ScriptName() string { return "Sword" }

func (s *Sword) Update(ctx script.Context, dt float64) {
	for enemy := range script.All[Enemy](ctx) {
		if enemy.Position().Distance(ctx.Position()) < s.Reach {
			ctx.Send(enemy.Ref(), Damage{Amount: s.Strength * dt})
		}
	}
}
```

Then, in the editor:

1. Click the arrow above the list and then the plus. Choose **New Template**, type `enemy`, and press Enter. The template opens with one entity.
2. Set its `Position` to 320 and 180, and its `Tint` to `#ff6060`. Add a **Sprite** with the `Image` `player.png`, and **Script: Enemy**. Press Cmd+S.
3. Go back to the scene `main`. Add an entity called `Spawner` at 660, 180, just outside of the screen. Give it the **Script: Spawner**, and choose `enemy` for its `Template`.
4. Select **Player**, and add **Script: Sword**.
5. Press **Play**. Five red squares come in, one after the other. Those that come close to the player are gone.

While it plays, entities that scripts make show up at the end of the list, under **Made by scripts**. They are grouped by name, with a count. Click the arrow next to a group to open it, and select an entity to see its values, which can only be read. The button with two arrows, at the top right of the list, closes everything that is open, or opens everything if nothing is. **Stop** removes all of them.

## Making and removing entities

The enemies are copies of a **template**: an entity stored in a file of its own, with everything it needs. The project has the templates below the scenes.

A script makes a copy with `Spawn`, and says where it goes. `Spawner` makes each enemy where it is itself:

```go
ctx.Spawn(s.Template, ctx.Position())
```

`Destroy` removes an entity, here the one that the script is on:

```go
ctx.Destroy(ctx.Ref())
```

`Ref` returns a reference to an entity, a `script.EntityRef`. It is the same as in a [setting](04-settings-and-overlays.md#show-a-setting-in-the-scene) that you choose in the editor, and never changes. `Spawn` returns the one of the copy. The copy can also move along with another entity: `ctx.SpawnUnder` takes the reference to its parent first.

A new entity appears once all scripts have updated, and one that is destroyed goes away at the end. [When things happen](33-how-it-works.md#when-things-happen) has the exact order.

## Finding entities

With a reference, `ctx.Entity` gives you the entity itself, so that you can read or change its position, rotation, scale, layer, tint and text, or hide it. It also says if there is one, because an enemy can be gone from one moment to the next. This is for a shot that follows an enemy, which it has in its field `Target`:

```go
target, ok := ctx.Entity(s.Target)
if !ok {
	ctx.Destroy(ctx.Ref()) // another shot was faster
	return
}
```

Keep the reference from one update to the next, and not the entity.

Where does a script get the reference from? There are four ways:

- **You choose it in the editor.** Give the script a field of the type `script.EntityRef`, and drag the entity from the list onto it. This is for what is in the same scene or template, such as the picture and the text of a card.
- **Another script tells it,** in a [message](#sending-messages).
- **`script.Find[Player](ctx)`** returns the entity with the script `Player`. It is for what there is one of.
- **`script.All[Enemy](ctx)`** goes through all entities with the script `Enemy`. That is how `Sword` looks for those that are close:

```go
for enemy := range script.All[Enemy](ctx) {
	if enemy.Position().Distance(ctx.Position()) < s.Reach {
		// …
	}
}
```

`Find` and `All` also take a [component](31-components.md), such as `script.Find[script.Camera](ctx)`. `All` then has the component too: `for lamp, light := range script.All[script.Light](ctx)`.

`ctx.Children()` returns the children of the script's own entity, and `ctx.Parent()` its parent. Other entities have these two methods as well.

## Reading and changing components

A script can read and change the components of its own entity and of others. `script.Get` returns a copy of a component. Change the copy, and hand it to `script.Set`:

```go
if eye, ok := script.Get[script.Camera](entity); ok {
	eye.Zoom = 2
	script.Set(entity, eye)
}
```

In the square brackets is the type of the component. It is called the same as in [the list of components](31-components.md), and its fields are the values that you see in the editor. `ok` is false if the entity has no such component. If you set something that cannot be, such as an image that does not exist, everything stays as it was and the log says why.

Two components are different: a `Tilemap` is read and changed [as a map](15-maps.md#reading-and-changing-a-map), and to change something in another script, [send it a message](#sending-messages).

## Sending messages

The sword has to hurt the enemies that are close. It does that with a **message**, which can be any Go type of your own:

```go
// Damage hurts the entity it is sent to.
type Damage struct{ Amount float64 }

// EnemyDied is announced by an enemy that has no health left.
type EnemyDied struct{ Reward int }
```

There are two ways to pass one on. `Send` gives it to one entity:

```go
ctx.Send(enemy.Ref(), Damage{Amount: s.Strength * dt})
```

`Announce` gives it to every script that wants to know:

```go
ctx.Announce(EnemyDied{Reward: e.Reward})
```

A script that wants messages has a method for each type, and lists those methods in `Handlers`. This is how an enemy takes damage:

```go
func (e *Enemy) Handlers() []script.Handler {
	return []script.Handler{script.On(e.TakeDamage)}
}

func (e *Enemy) TakeDamage(ctx script.Context, damage Damage) {
	// …
}
```

The type of the last argument, `Damage`, decides which messages the method gets. The sword does not know what an enemy is, so it could hurt anything that takes `Damage`.

A script can also send a message to itself, some time later. That is how `Spawner` waits between two enemies, see [Waiting](12-time.md#waiting).

If no script handles a message, the log says so.

## Going to another scene

When the whole wave is beaten, the spawner goes to the scene in its field `Next`:

```go
ctx.SwitchScene(s.Next)
```

It can be the one that is open. Choose `main` for **Next**, and the next wave comes when the last enemy is beaten.

`ctx.Quit()` ends the game, for a button in your menu. While you play in the editor, it does what closing the game's window does: the game pauses.

A scene always starts from the beginning. That raises a question: where does the gold stay?

In the **global scene**, which is always there while the others come and go. It is a scene like any other, and has a globe in the list of the project. A right click on a scene and **Make Global** gives it this role. In the [settings of the game](03-first-script.md#the-settings-of-a-game), the field **Global** says which one it is, and **None** there means that the game has no such scene.

One script, `Bank`, has the gold, and another one, `Purse`, shows it. Create `scripts/gold.go`:

```go
package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Bank{} })
	script.Register(func() script.Script { return &Purse{} })
}

// GoldChanged is announced by the bank, and GoldAsked by those who want to know.
type (
	GoldChanged struct{ Gold int }
	GoldAsked   struct{}
)

// Bank is in the global scene, and owns the gold of the player.
type Bank struct{ Gold int }

func (b *Bank) ScriptName() string { return "Bank" }

func (b *Bank) Handlers() []script.Handler {
	return []script.Handler{script.On(b.TakeReward), script.On(b.Tell)}
}

func (b *Bank) TakeReward(ctx script.Context, died EnemyDied) {
	b.Gold += died.Reward
	ctx.Announce(GoldChanged{Gold: b.Gold})
}

func (b *Bank) Tell(ctx script.Context, asked GoldAsked) {
	ctx.Announce(GoldChanged{Gold: b.Gold})
}

// Purse shows the gold in the Text of its entity.
type Purse struct{}

func (p *Purse) ScriptName() string { return "Purse" }

func (p *Purse) Handlers() []script.Handler { return []script.Handler{script.On(p.Show)} }

func (p *Purse) Start(ctx script.Context) { ctx.Announce(GoldAsked{}) }

func (p *Purse) Show(ctx script.Context, changed GoldChanged) {
	ctx.SetText(fmt.Sprintf("Gold: %d", changed.Gold))
}
```

1. In the project, make a new scene called `global`. Add an entity called `Bank` to it, with **Script: Bank**, and save.
2. Click the arrow above the list, right-click `global`, and choose **Make Global**.
3. In `main`, add an entity called `Gold` at 60, 20, with a **Text** and **Script: Purse**. Save.
4. Press **Play**. Every enemy that you beat gives gold, and it is still there in the next wave.

No other script can change the gold, so if the number is ever wrong, there is only one file to look in.

**Asking the global scene.** When a scene begins, `Purse` does not know yet how much gold there is. So it asks in its `Start`, with `GoldAsked`. The answer is the message that it listens for anyway, `GoldChanged`. It arrives in the same update. If only the one who asks should get it, put its reference into the question, such as `GoldAsked{By: ctx.Ref()}`, and answer with `ctx.Send(asked.By, …)`. [What keeps what](27-saving.md#what-keeps-what) has an example.

## Try it: a boss

1. Click the arrow above the list and then the plus. Choose **New Template**, type `boss`, and press Enter. The template opens with one entity.
2. Set its `Position` to 320 and 180, so that you can see it, and its `Scale` to 2 and 2. A copy goes where the script puts it, so the position is only for you.
3. Add a **Sprite** with the `Image` `player.png`.
4. Add the script **Enemy**, so that the sword hurts it. Set its `Health` to 5 and its `Reward` to 5.
5. Press Cmd+S, and go back to `main`.
6. Select **Spawner** in the list. Set its `Template` to `boss` and its `Count` to 1.
7. Press **Play**. One large enemy appears. Stay close to it until it is beaten, and it gives five gold.

Previous: [Your first own game](05-first-own-game.md) | Next: [A larger game](07-larger-games.md)
