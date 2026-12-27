# 003: Scene core (milestone 2)

**Goal:** the mover example loads its square from a scene file, and a scene survives save and load unchanged.

1. **One value type, no JSON.** `api.Value` is self-describing: bool, int, float, string, list or struct. `engine/value` converts Go structs to and from it, for both components and script fields. It replaces the JSON text in `api.Field`.
2. **Entities and components** in a new package, `engine/scene`. An entity has a short random ID, a name, a transform relative to its parent, an optional parent, and components. Components are plain structs registered by name: `Sprite` and `Script` for now. The package does not import Ebitengine.
3. **Scene files in TOML**, with a format version and a fixed output order. Unknown components and fields give a warning and are kept on save. The same data round-trips through gob, for restarts and saves later.
4. **Engine:** `engine.Config` takes a scene path instead of entities. PNG sprites are drawn with parent transforms. `Context` stays as it is; positions are relative to the parent.
5. **Tests:** TOML and gob round trips, stable output, unknown data, parent transforms, bad files. Value conversion in both modes.

**Not included:** changing entities from scripts, switching scenes, drawing order, anything for the editor.

**The owner verifies:** `mise run check:full`; `mise run dev`; change `Radius` in the scene file and restart; add a child entity and see it follow.

## Outcome

Done. The owner moved on to milestone 3 without reporting problems.

Finding: map fields came out in random order in dev builds, because Yaegi loses in-place changes to slices inside compiled structs. Fixed, and the rule is in `CLAUDE.md`.
