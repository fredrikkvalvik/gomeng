# A guide to Gomeng

Gomeng is a small engine for making games in Go, in 2D, in 3D or in a mix of both, with a visual editor. You write a game's behavior as short Go scripts, place things in a scene, and watch the game change as you edit it.

It is a hobby project at an early stage. Today it can show images, bring them to life with scripts, react to the mouse and keyboard, show menus and windows, play sound, find ways through a map, show a scene at an angle, mix 2D with 3D models, light and shadows, save, and change while it runs.

This guide explains the ideas first, then walks you through adding something to a game, and ends with how it works inside. You need to know a little Go.

## Begin

1. [Install and try Gomeng](01-install.md): install it, play a first game, and get the examples
2. [What a game is made of](02-what-a-game-is.md): know the words, and find your way in the files of a game
3. [Add something of your own](03-first-script.md): write a script, put it in a scene, and change the settings of a game
4. [Settings and overlays](04-settings-and-overlays.md): drag the settings of a script in the scene, and see what players do not see
5. [Your first own game](05-first-own-game.md): make a small game from nothing, and update its engine

## Make a game

6. [Scripts that work together](06-scripts-that-work-together.md): make and find entities, send messages, and go to another scene
7. [A larger game](07-larger-games.md): place a template many times, and sort scripts into packages
8. [Text, the camera and the mouse](08-text-camera-and-input.md): show words, move the camera, and react to the mouse and the keyboard
9. [Moving, aiming and luck](09-moving-and-luck.md): calculate with places, angles and random numbers
10. [Choosing a look](10-look.md): choose the size of the screen, how images are enlarged, fonts and units
11. [Menus and windows](11-menus.md): make buttons, a menu for a break, and a health bar
12. [Time](12-time.md): wait, animate, fade, color, and pause the game
13. [Sound](13-sound.md): play sounds and music
14. [Images that move](14-images-that-move.md): cut a sheet into frames, and play animations
15. [Maps](15-maps.md): paint a map of tiles, and find ways through it
16. [Isometric and other slanted views](16-isometric.md): show a map from an angle
17. [3D](17-3d.md): use models, light and a 3D camera, make shapes in code, and mix it all with 2D
18. [Physics](18-physics.md): let things fall, bounce and stop at walls

## Data and effects

19. [Data](19-data.md): keep the numbers of enemies, cards and the like in tables
20. [What goes inside an entry](20-inside-an-entry.md): use lists, choices, pictures and blocks in data
21. [Seeing an entry while you edit it](21-previews.md): give data a preview, draw how a shot flies, and use a workbench
22. [Explosions, fire and smoke](22-explosions.md): design effects of particles, and play them

## Extend the editor and the engine

23. [Making your own tools](23-tools.md): add buttons, sliders and brushes to the editor
24. [Components and systems of a package](24-components-and-systems.md): write a package that brings its own components
25. [Making a workbench](25-workbenches.md): give a type of data a window with your own panels
26. [Draw a map](26-draw-a-map.md): build an editor for maps with places and paths

## Finish a game

27. [Saving](27-saving.md): keep a record or a saved game
28. [Testing and exporting](28-testing-and-exporting.md): test a game, and make the files to give to players

## Look things up

29. [Working in the editor](29-editor.md): projects, panels, files, playing, the log and all shortcuts
30. [The scene and values in the editor](30-editor-scene-and-values.md): move things, look around, and fill in fields and tables
31. [The components](31-components.md): what each component of the engine does
32. [Commands and settings](32-commands-and-settings.md): what `gomeng` can do in a terminal, and your own settings for the editor
33. [How it works inside](33-how-it-works.md): in which order things happen, what takes time, and where the code is
