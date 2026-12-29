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
