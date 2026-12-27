# Plan 024: Working with references

**Goal:** entries that belong together feel like one thing in the editor, although each is an ordinary entry. You see what an entry points at, edit it right there, and find out what points at it.

A fresh agent reviewed the draft against the finished code. It made the plan smaller: deleting no longer offers to take other entries along.

## Seeing and following
1. **A list of references shows the rows it points at.** The form of the weapon Bolt has a small table with its six levels. Editing a cell there edits the level itself.
   - You can add, remove and reorder. Removing takes a level off the list; the entry stays.
   - A row that something else uses too says so, because a change counts there as well.
2. **A single reference has a button that goes there,** and a way back to where you were.
3. **"New" next to a reference** makes an entry and points at it. In a list, it is a copy of the last row. Its key comes from its owner, such as `bolt-7`.

## Copying
4. **Duplicating asks once, if the entry has a list of things that nothing else uses:** copy those too, or share them. Otherwise a change to the copy's levels would quietly change the original too. A single reference, such as the tower of a card, is always shared.
5. **Each of these is one step in undo,** and undo goes to the entry where you did it.

## Finding uses
6. **"Where is this used?"** lists every use in data, scenes and templates, also the sheets of sprites. Click one to go there. It also shows when an entry is used nowhere, so you know what you can delete.
7. **Rename changes the uses** in all data and in the open scene, after showing you the list. If another scene or a template uses the entry, the rename is refused, and the list takes you there. The game then starts over, as with Stop, because running scripts remember the old key.
8. **Delete is refused** while something uses the entry, as today.
9. **Keys in Go code** are found as whole texts and listed with file and line, but you change those yourself. A key that code puts together from parts is not found. Saved games keep the old key.

## Trying it on a real game
10. **`swarm` moves its weapons, their levels, upgrades, kinds of enemies and the plan of who comes when into data.** What an upgrade adds becomes plain fields. The hero's first weapon becomes a choice in the scene.
11. **It must play exactly as before.** I record a run with a fixed seed before and after and compare the two, and measure the speed with many enemies. Deleting a level or a kind while you play must not crash it.
12. **Tests and docs:** both modes, and a guide exercise: give a weapon a seventh level.

## The order
First the history, because a step gets edits to several tables that only fit together: they are checked at the end, not one by one. Then uses and rename, then the table in the form, then `swarm`.

## Not included
- **Data inside data.** It works in files and scripts, and the editor shows it as it does now. Sheets keep their animations that way, with an editor of their own.
- **Blocks,** the next plan: a list of things such as `{ kind = "explosion", radius = 2.0 }`, where the kind decides the fields. The cards of `defense` get a list of effects. A trial shows that this works in Yaegi, the same in dev and release.
- Previews, which come after blocks. Editing several rows at once.

## How you verify
1. `mise run editor swarm`: select Bolt, change the damage of level 1 in its form, press Play and see the difference.
2. Add a seventh level, then undo it once.
3. Duplicate Bolt, copy its levels too, change one, and see that the original stays the same.
4. Ask where the bat is used, and click your way there. Rename it, and undo it once.

## Decided at sign-off
- A rename is refused if a scene that is not open, or a template, uses the entry. Changing closed scenes means keeping several scenes open at once, which needs a plan of its own.

## Outcome

Built, and waits for the owner's review. Everything in the plan is there.

- **`swarm` plays exactly as before.** Two seeded runs, 8,400 updates in all, have every entity in the same place as before, in both modes. Only the pitch of the hit sound differs, which is random by design. With 300 enemies, an update takes 2 to 4% longer.
- **A run without any data** goes on: a test takes all of it away in the middle of a fight. The kinds go, and nothing crashes.
- **Trying it in a real window found a crash** that the tests had missed: undoing the entry in the last row while it was selected ended the editor. The large table of plan 022 could do that too. It comes from FluidUI's grid, and `entryGrid.fill` now avoids it.
- **The questions are sentences,** because dialogs do not show line breaks. They name at most eight or nine things and count the rest.
- **Upgrades and weapons are counted apart** in `swarm` now, so the same key in both is no problem.
- Finding uses takes about 5 ms for each selection in `swarm`, and 20 ms at worst.
- Saved games of `swarm` hold only the best run, so none are lost.
