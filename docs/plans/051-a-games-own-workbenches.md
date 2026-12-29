# Plan 051: Workbenches, part 2: a game's own, with a tower editor

**Goal:** a game or a package can make its own workbench with `script.RegisterWorkbench`. `defense` gets the first one: a tower editor, in which a whole tower is designed and tried. The rules of the game stay as they are.

The idea of both is the owner's. A throwaway world map editor tried the API, and a fresh agent reviewed the draft and ran the real towers, traps and enemies of `defense` in a preview.

## In a game or a package

```go
script.RegisterWorkbench("Tower", func(w *script.Workbench[TowerKind]) {
	w.Surface(firingRange)
	w.Panel("Parts", parts)
	w.Panel("Stats", stats)
})

func firingRange(p script.Preview, tower script.Ref[TowerKind]) { … } // a preview
func parts(t *script.Tool, k *TowerKind) { … }                        // a tool
```

1. **It opens from an entry** of that type, with the button of plan 050. A type without a workbench of its own opens as before.
2. **`Surface` is a preview,** with the same kind of function as `RegisterPreview`. Without one, it is the preview that the type has. As there, it starts over after a change is stored.
3. **`Panel` is a tool.** The order decides where panels start: left, right, bottom, then left again as another choice in the menu. After that the user moves them as in the main window. The layout is kept by the names of the workbench and its panels.
4. **Every workbench also has** the panels Fields (all fields and tools of the entry), Files and Log.
5. **All panels run in one call,** so they always agree. The tool of a field, such as the way of a shot, can be open beside them, and works on the surface.
6. **A tool knows its entry:** `t.Key()`, so it can find or make others that refer to it.
7. **A workbench can remember things** that are not the game's, such as which enemy is on the surface: `enemy := script.Remember(t, "enemy", start)`. It returns a pointer, `t.Field(enemy)` shows its normal field, and a surface reads the same with `script.Remember(p, …)`. The editor holds it, so it survives new code, and is not in the data or in undo.

## A picture out of a sheet

8. A tower's art is a number today (`look = 1`). `script.Sprite` already says which frame or animation of which sheet something shows, so `Look` and `Shot` in `defense` become that, for cards too, and its data is rewritten.
9. A field with a `Sprite`, and the component, get a picker: the picture itself, and a click opens a grid with the frames and animations of all sheets.

## The tower editor

10. **Surface:** a firing range, with the real scripts of towers, traps, shots and enemies. A template with a script of its own stands in for the map. The enemy can be dragged, and so can the range and the way of the shot. The tower stays in the middle.
11. The normal preview of a tower is the same firing range.
12. **Parts:** what it does, its art, the art of the shot, the projectile and the effect.
13. **Stats:** range, pause, damage, splash and slow, and what comes out of them: damage in a second, and how many shots each kind of enemy takes. The enemy on the surface is chosen here.
14. What a kind of tower does not use is not shown, such as the pause of a wall.
15. **Make a card:** a tower is played through a card. If none has it, a button makes one.

## Mistakes

16. A mistake in the surface or a panel shows there, and the rest goes on.
17. The scripts of a preview may take two seconds for one update. Then they are stopped, and not tried again before something is stored or the code changes. Tools have such a limit already.

## Steps, each useful alone

1. The time limit for previews.
2. The picker for sprites, and `defense` uses it.
3. The firing range, as the preview of towers.
4. Several tools at once in a window, each with its answer.
5. `RegisterWorkbench`, with `Surface`, `Panel` and `Key`.
6. `Remember`.
7. The panels of the tower editor, and the button for a card.
8. The guide: make a workbench.

Steps 4 and 5 are the largest.

## Not included: plan 052, with a map editor

- Modes for the surface (`w.Tool`), actions with shortcuts, a selection that all parts share, several things at once, the pointer as one gesture, small previews in panels, and a surface that follows each change without starting over. The prototype tried all of these, and the reviewer sees nothing here that they would change.
- Workbenches for entities, or for many entries at once, such as a dialogue.
- Upgrades for towers.

## How you verify

1. In `defense`, open the cannon in its workbench. Give it other art, another shot and another way, and watch it shoot.
2. Choose the ogre as its enemy, change the damage, and see how many shots it takes.
3. Add a tower to the table, open it, design all of it in the workbench, make its card, and play it.
4. Move the panels, close the window, open it again: they are where they were.
5. Change the text of a panel in the code while it is open.
