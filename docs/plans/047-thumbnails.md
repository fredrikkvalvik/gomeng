# Plan 047: Thumbnails

**Goal:** models and templates have a small picture wherever one chooses them: in the panel Files, in the pickers, and while dragging one into the scene. Today only images do.

A fresh agent drew all 40 templates of the examples and the 9 models of `ferry` in a copy of the project. Together they took a quarter of a second, and 47 of 49 could be recognised at once.

1. **The game draws them,** by a fixed rule: a 3D model from the side and a little above, with a light from the side, and 2D straight on. The picture fits what there is to see, with nothing behind it.
2. **A template is drawn as it is saved, without its scripts.** So it is quick, and nothing in it can happen.
3. **One at a time, only what is in view,** and not while the game plays. The usual icon stands there until then, and stays for what shows nothing, such as a template that is only a sound.
4. **They stay up to date.** The game says which files it used for a picture, and it is drawn again when one of them changes.
5. **They are kept in memory and drawn again each time the editor opens.** The owner's idea was to keep them under a hash. That is worth adding when a project is so large that one has to wait; the hash is then made from the contents of all files used.
6. **In the editor,** the three places that ask if a file is an image become one, so everything that shows files gets the pictures.

## Not included

Pictures for entries of data, choosing the angle, the small list of Cmd+P, where a picture of 16 pixels says less than the icon, and pictures kept on disk.

## How you verify

1. Run `mise run editor ferry`, open the panel Files, and see the models and templates.
2. Change an image that a template uses, and see its picture change.
3. Drag a template into the scene, and see its picture under the pointer.

## Outcome

Built as planned.

- A picture fits what is really drawn, not the box around it: images often have empty edges.
- A change of a sheet draws all pictures of models and templates again, because the game cannot tell which sheet was used. They come one by one, so it is not noticed.
- A change of only the themes in the global scene does not draw buttons and panels again. They are right when the editor opens the next time.
- Something that a template shows only through a script is not in its picture, such as the text of `number` in `swarm`, which shows a 0. `pausemenu` in `climb` is off when it is saved, so it keeps the icon.

**Measured** on an M1 Max: 48 models and templates of seven examples take 148 ms together, from 1 to 10 ms each.

**Tried in the real editor:** `ferry` with its models and templates in the panel Files, a new image for `folk`, whose picture followed within three seconds, and dragging `isle` into the scene. **By tests only:** the change of a sheet, another project, and a game that starts anew before it has answered. The picker in the inspector uses the same cards, but was not looked at.
