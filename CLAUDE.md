# Gomeng

A small 2D game engine and editor in Go, made for fun and learning.

**Structure and consistency come first.** Before adding code, find where that
kind of thing already lives and follow how it is done there. If the existing
way is wrong, change it everywhere, not just in the new code.

## Long-term memory

| File | Holds |
|---|---|
| `docs/brief.md` | The original goals and milestones. Do not edit. |
| `docs/decisions.md` | What we chose and why. Wins over the brief. |
| `docs/architecture/` | How the code works now. `README.md` is the index: read it, then the pages that the task needs. It also says which package may import which |
| `docs/status.md` | Where we are, what is next, known problems |
| `docs/plans/` | Every signed-off plan, numbered, and how it turned out |

## The guide

`README.md` and `docs/guide/` are for people who have never seen the project. Update them whenever what they describe changes. A new subject goes in the page that fits, or in a new one that `docs/guide/README.md` lists. Write them for that reader:

- Say what the thing is and does. Do not contrast it with alternatives, earlier versions or rejected ideas: the reader has never heard of them. Reasons belong in `decisions.md`.
- Explain a term before using it, and start from what the reader wants to do.
- Describe only what works today, and run every command and example before writing it down.

## How we work

Work on one milestone at a time, in iterations. Do not write code before the owner has signed off on a plan for it.

1. **Plan.** Read `status.md`, `decisions.md`, the index `architecture/README.md` and then the pages of it that the task needs. Then present a plan.
2. **Sign-off.** Save the approved plan in `docs/plans/` and record new decisions.
3. **Build.** Do what the plan says, and update the pages in `architecture/` and the guide along with the code.
4. **Review.** The owner tests it. Record their findings and the outcome in the plan and `status.md`.

An iteration is not done until these docs match the code.

Commit along the way, without waiting for the review: one commit per finished step of the plan, each passing `mise run check`. Do not push unless asked.

Change files with the edit tool rather than shell scripts, so the owner can follow along. Never run `rm` on a variable or pattern that could be empty; use a new directory for scratch output instead of clearing an old one.

## Commands

mise provides the tools and runs the tasks. Add new commands as tasks in `mise.toml`.

| Command | Use |
|---|---|
| `mise run dev` | Run the `mover` example with live script reload |
| `mise run release` | Run it with scripts compiled in |
| `mise run editor` | Open the editor on it |
| `mise run editor bird` | The same with another folder in `examples`; works for `dev` and `release` too |
| `mise run fix` | Format the code and repair what the linters can |
| `mise run check` | Lint and fast tests, once at the end of a change |
| `mise run check:full` | Lint and every test: at the end of a milestone, after a refactor, or when script loading or reloading changed |
| `mise run profile` | Measure how much of the processor the editor takes, in 20 seconds; with `idle`, `playing`, `selected` or `effect` only that, and `--details` for the functions |

While coding, run only the tests of the package you are changing.

## Code

- The build tag `dev` selects dev builds; release is the default. Files for one mode end in `_dev.go` or `_release.go`.
- Behaviour that differs between modes sits behind an interface with one implementation per mode, never in scattered checks.
- `engine/value`, `engine/script` and game scripts are interpreted in dev builds. Generics are fine; `unsafe` is not.
- In interpreted code, never change a slice in place while it is a field of an `engine/api` struct: Yaegi silently loses the change. Build it in a local variable, then store it.
- A new exported name in `engine/api` also goes in the symbol table in `engine/scripting/interpreted_dev.go`.
- A value has a type of its own: no plain `string`, and no literal where such a value belongs. Only text for people stays a `string`. `mise run lint` checks every file outside `examples`; those in `cmd/typedvalues/plainstrings.go` may have a plain `string`. Never add one there.
- Return errors with context; log with `slog`, and only where the error is finally handled.
- Every exported name has a doc comment. Comments say why, not what.

## Tests

- Use testify: `require` when the test cannot go on, `assert` otherwise. No suites or mocks.
- Script behaviour is tested by the same tests in both modes. Tests for one mode only are for things the other cannot do.
- What a user does in the editor is tested with `editor/editortest`, in the package `ui_test`. The projects to open are in `testprojects_test.go`. What a function asks for must be there, or the test fails:

  ```go
  func TestChangeAField(t *testing.T) {
  	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
  		e.Entity("Square", func(square *editortest.Entity) {
  			square.Field("Speed", func(speed *editortest.Field) {
  				speed.Fill("3")
  				assert.Equal(t, 3.0, speed.InGame())
  			})
  		})
  	})
  }
  ```
- The tests of an example are in its own folder and use `engine/gametest`. Exercises in the guide are tried in a copy of the project.
- Tests are fast by default. One that takes over 0.5 s must be made faster, or marked slow with `skipIfShort`.
