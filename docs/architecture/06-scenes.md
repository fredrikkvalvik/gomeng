# Scenes and templates

## Scenes

- A `Scene` holds entities in order, and a map to find one by its ID. An entity has a fixed random ID, a name, a `Transform` relative to its parent, and components. The `Layer` in the transform adds up along the parents, and `Hidden` counts for everything below. The `Tint`s of an entity and its parents are multiplied. None of these is part of its matrix. The name is for people: the editor and tests show and search it, and scripts never see it.
- A component is a plain struct. `scene.ComponentsOf[T]` finds them on an entity.
- Which types there are is in a `scene.Catalogue`, which is passed in and never changes. `EngineTypes` has those of the engine, and what a new one begins with. Files have the names of their structs; a test fails when one of those changes. `engine/api/names.go` has constants for those that several packages know, such as `api.SpriteComponent`. `With` adds those that packages have registered with `script.RegisterComponent`, for the game. `Described` adds those of which only an `api.ComponentType` is known, for the editor: their components have no `Data`, only fields. A test keeps files the same both ways.
- `Catalogue.Groups` is the only place that says which group a component is in, for who chooses one. `EngineTypes` says it for each of the engine, where it is added. A component of a package is in the group with the name of its package.
- `Catalogue.Title` is what the inspector calls a type: `2D.Sprite`. Files and errors have only `Sprite`, so an engine component can go to another group without a change to any file.
- What is optional about a component is a `script.ComponentOption` of `RegisterComponent`, which fills in its `api.ComponentType`. `WithIcon` is the first.
- Tags on the fields say their limits, also those of scripts and data: `limitsOf` in `engine/value/tag.go` reads them for all. Data with a number outside is reported by `engine/data/check.go`, and `value.Fill` leaves that field as it starts in the game. A tool gets it with `value.FillRaw`, or it would be lost when the tool stores the value. `Catalogue.Check` finds values outside them, choices that do not exist and texts that are no color, and `Catalogue.Named` the files and entries that fields name, for all types.
- `value.ComponentFields` refuses fields that a script could not get a copy of, when the package registers the type.
- `Scene` ⇄ `Document` ⇄ TOML. `Document` is the scene as plain data, which gob can store directly. Checks on the data (IDs, parents, format version) are in `FromDocument`, so every source gets them.
- What a file holds but this version cannot use gives a warning, stays in an `unknown` field, and is written back on save.

All components but `Script` and `Tilemap` are in `engine/api`, because scripts read and change them as a whole, with `script.Get` and `script.Set`. A script gets a copy, and `scriptEntity.SetComponent` runs `game.fetch` and `game.check` on it before it counts, as an edit would. None of them may have a slice or a map, because the copy would share it; a test in `engine/scene` checks that. To add a component, define it in `engine/api`, register it in `engine/scene`, and list it in `engine/script/component.go` and the symbol table. `game.animate` moves its frames on with the speed that the entity's scripts have.

## Placed templates

A template that is placed in a scene is one `[[entity]]` with a `template` in the file, its place, and an `[[entity.own]]` for each value that does not follow the template. In memory it is ordinary entities, so that the engine and scripts need to know nothing about it.

- `Decode` fills in the links, also those inside templates, and refuses none: one that is missing, broken or in a loop becomes an empty entity with a `Problem`. `Encode` writes only the link again. Values for something that the template no longer has are `Kept`, and written back. A file with links has `format = 2`; others keep their bytes.
- The entities of a template get the ID of the one at the top, a dot, and their own ID in the template.
- `Entity.Placed` says where an entity comes from and which fields are its `Own`. `IsPlace` names the fields that always are. Edits keep that up to date: `SetField` and `Rename` make a value its own, and undoing the first one makes it follow again. `Follow` in those two, and `Scene.Follow` and `FollowAll`, take the value of the template.
- What would change the parts of a placed template is refused by `inTemplate` and `withoutLink`. `Scene.Unlink` takes the links away and keeps the values.
- `Scene.MakeTemplate` and `Scene.Swap` turn an entity into a template and a linked one with the same ID.
- `Spawn` copies without links, and a `GameState` has none.
- `project.Check`, `data.UsesOf` and renames look only at values that are set in the file itself.

## Editing a scene

A `scene.Edit` is one change to a scene, as plain data: `SetField`, `Rename`, `AddEntities`, `RemoveEntity`, `MoveEntity`, `AddComponent`, `RemoveComponent`, `PaintTiles` or `ResizeTiles`. `Scene.Apply` makes it and returns the edit that undoes it; if it fails, nothing has changed. `Scene.NewEntity`, `Duplicate` and `Move` work out the edits that need more than an ID. A `SetField` with an `Item` changes one number of a vector. The others stay what they are where the edit is made, so what scripts have moved does not get into the file.

An entity has two types. An `api.EntityID` says which one is meant in the engine, the editor, files and messages, where it is plain text. An `api.EntityRef` is what a script or a field points to one with, and no text fits in it. `EntityID.Ref` and `EntityRef.ID` in `engine/api/names.go` turn one into the other.

An `api.DataID` says which entry of data is meant: its `api.TableName` and its `api.EntryKey`. Scripts and fields have a reference to an entry instead, and `RefKind.Entry` turns the text of one into a `DataID`.

A type of component has an `api.ComponentName`, and a field an `api.FieldName`. That is the name of any `api.Field`, so it can also be a key of a map. An `api.FieldPath` leads to a value inside another one, through fields and items of lists: `data.Spot.At` and `With` follow it, and problems, references and the controls of tools have one. `PathTo("Levels").At(0).Into("Damage")` makes one, and as text that is `Levels, item 1, Damage`. What people call an entity is a `scene.EntityName`.

A template is an `api.TemplateRef` and a scene an `api.SceneRef`, also for the functions that place, make or start one. Where only data says what kind of thing a field points to, its text is an `api.RefName`: `RefKind.What` has the kind, an `api.RefType`, and `engine/filekind` turns the two into the path of a file. A script has an `api.ScriptName`, which is what its method `ScriptName` returns. In a tool, `api.ToolID` is for the tool, `api.ControlID` for a control or a mark with the groups that it is in, and `api.MarkName` for what the user can select: a handle, a spot or a row. Scripts know that one as `script.MarkName`. A line cannot be selected, so its name is text. Games write the other names as text in `engine/script` and `engine/gametest`, which make the values of them.

- Removing or moving an entity includes its family: everything that moves with it. Edits store the index of each member, so an undo puts all of them back in their old places.
- An entity that gets another parent keeps its place on the screen. Its `Transform` is worked out by whoever applies the edit, because in the game the parent may have moved.
- To add a kind of edit, write its `apply`, and register the type in `protocol.go`.

Previous: [Previews, tools and thumbnails](05-previews-and-tools.md) | Next: [Running a scene](07-running-a-scene.md)
