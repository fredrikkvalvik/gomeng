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
