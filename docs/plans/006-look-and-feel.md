# 006: Look and feel (milestone 5, part 1 of 3)

**Goal:** the editor is compact, and text fields behave like native ones as far as our own code can make them.

Milestone 5 is split into three plans: this one, editing scenes (007), and opening projects and a log panel (008).

1. **Compact look.** A FluidUI theme of our own sets control heights, text size, corners and colours in one place: rows of about 22 px with 12 px text, close to Godot's density. A slim toolbar with icon buttons, thin dividers instead of padding, and a status bar at the bottom. The inspector has narrow labels, X and Y marked in the `Vec2` fields, and component headers that stand out and fold. Errors go in a strip of their own that scrolls.
2. **Text field habits.** Escape cancels the edit. Tab moves to the next field and selects its text. Up and Down change a number by 1, or by 10 with Shift. Word and line movement, selection, undo and copy and paste are checked against what a native Mac field does; differences are fixed or listed.
3. **Tests.** Fast ones for Escape, Tab, the arrow keys and folding. Screenshots for the look.

**Changed after sign-off:** the plan had a patch to FluidUI, so that held keys repeat at the speed set in the OS. The owner decided against changing the library. Key repeat stays as it is.

**Not included:** dragging to change numbers, dockable panels, a light theme, and everything in plans 007 and 008.

**The owner verifies:** `mise run editor` looks and feels like a tool to work in. Values can be edited with only Tab, Enter, Escape and the arrow keys.

## Outcome

In progress.
