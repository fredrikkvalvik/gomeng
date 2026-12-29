# Plan 039: Linked templates

**Goal:** drag a template into a scene as many times as you like. Change the template, and every placed one changes too, except for what you set on that one yourself.

**Signed off** on 2026-12-29. A fresh agent reviewed the draft.

## How it behaves

1. **One rule for all values:** a placed template follows its template until you set a value on it. From then on it keeps that value.
2. **Position and rotation are always its own.** It starts with the template's rotation. Size follows by rule 1, and so do name, groups, layer, tint and hidden.
3. **Parts inside** can get values of their own too. Adding, removing or reordering parts and components is done in the template, or after **Unlink**, which makes ordinary entities of it. A refusal says so.
4. **You can put other entities under a placed one**, such as a flag on a tower. They belong to the scene.
5. **Templates can hold templates**, such as a health bar in every enemy. Loops are refused.
6. **`Spawn` stays as it is:** copies made while playing are not linked, and saved games do not change with a template.
7. **Nothing is lost silently.** A missing or broken template shows as a marked, empty entity with the reason. Values that no longer fit are kept and reported. The release check counts both as problems.

## In the editor

8. Drag a template from the files panel, or double-click it. It snaps like other things, and undo takes it away. A 3D template needs a 3D view.
9. A placed one has its own icon, and the buttons **Open Template**, **Unlink** and **Reset All**.
10. Each value that is its own has a mark. Click it to follow the template again.
11. **Make Template…** turns an entity, with all that moves with it, into a template and puts a linked one in its place. Undo brings the entity back, but the new file stays.
12. If a template's file changes while a scene with it is open, the scene follows and keeps your unsaved edits. A game that is playing starts over, paused.

## Under the hood

13. The scene file has only the link, the place and the values you set, also if one equals the default. Links are filled in when a file is read. Scenes without links keep their exact bytes.
14. Parts get fixed IDs, made from those of the placed one and of the part in the template.
15. Finding uses, renaming data and the release check look only at what is set in each file itself.

## Steps, each a commit

1. Reading and writing links, templates in templates, uses and the release check.
2. Edits: own values, reset, undo, duplicate, move, unlink, and the refusals.
3. The editor: dragging, icon, buttons, marks, and following changed files.
4. Make Template.
5. The rocks in `ferry` become one template. Guide, architecture and decisions.

## Done when

- Changing the rock's model or size changes all of them in `ferry`, except one with a size of its own.
- Undoing the first own value makes it follow again, and an own value can equal the default.
- Data that a placed template uses can still be renamed.
- `mise run check:full` passes, and an exported game with links runs.

## Not included

Sending a value from a scene back to its template, extra components on one placed template, templates based on another, painting tiles on a placed one, linked copies from `Spawn`, and renaming template files.

## Outcome

Built on 2026-12-29 in five commits. `mise run check:full` passes. The owner has tried it, and likes it.

**Decided while building:**

- The buttons of a placed template are icons on one line, **Template**, with their names as tooltips.
- A double click places a template in the middle of the view. To open one, there is the button on a placed one, and the menu with the scenes.
- **Make Template…** keeps the entity's ID, so that nothing loses track of it. It is refused for a placed template, and for the top of a template that is open.
- After a template's file changes, undo cannot go back to before that: the older steps have values of the old template.
- The rocks in `ferry` had five sizes. Now all but one follow the template. The owner has since added two more, and changed the sizes.

**Found on the way:** since plan 038 the files panel showed a folder that led nowhere in place of the templates. Fixed.

**Tried in the real editor**, driven by a program in a copy of the project: two rocks dropped in 3D, the template's file changed while they were open, a template made of the boat in the menu with its nine entities, the steps in the guide, the mark of an own value, and undo. An exported `ferry` starts.

**Only in unit tests:** templates in 2D scenes, templates in templates, unlinking, following everything again, and missing or broken templates. **Not tested:** the exported game on Linux and Windows, and a person doing any of it.
