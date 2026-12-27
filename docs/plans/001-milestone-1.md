# 001: Finish milestone 1

## Where things stand
- The milestone 1 code was written before you asked for plans, so please review it as part of this one. Nothing is committed.
- Works: the same scripts run interpreted and compiled, and private state survives a reload through gob.
- Works: broken, panicking or endlessly looping scripts don't take the game down in dev builds. A compiled endless loop would still hang.
- Measured: a reload takes about 0.5 s. A small script update takes about 2 µs interpreted, 0.13 µs compiled.
- Not checked: how it looks. Both windows ran without crashing, but my screenshot missed them.

## 1. mise
- Add `mise.toml` pinning Go 1.27.2, the same version as your global config.
- Pin the `wails3` CLI there too, at 3.2.0, the release that ships FluidUI. The editor (milestone 3) will use the same version of the library.
- `mise run dev`: run the mover example with live reload.
- `mise run release`: run it with scripts compiled in.
- `mise run test`: the fast tests, in both modes. Target: under 5 seconds.
- `mise run test:full`: every test, slow ones included, with the two modes in parallel.
- `mise run lint`: formatting check, plus `go vet` in both modes.
- `mise run check`: lint and fast tests, for everyday changes.
- `mise run check:full`: lint and every test, for milestones and refactors.

## 2. testify
- Add testify v1.12.1 and convert every existing test, so there is one style.
- `require` when the test cannot go on, `assert` otherwise. No suites or mocks.
- Remove my own `must` helper. What the tests check stays the same.

### Fast and slow tests
- Fast is the default. A slow test skips itself under Go's built-in `-short` flag, which `mise run test` sets.
- Slow today: reload on save (5 s), reload memory use (11 s) and the endless loop (3 s).
- The other interpreted tests each load Yaegi again, at 0.5 s a time. They will share one load instead.
- While coding I run only the tests of the package I'm changing, then `check` once at the end.
- `check:full` runs at the end of a milestone, after a refactor, and when script loading or reloading changes.
- A new test that takes over 0.5 s must be made faster or marked slow. These rules go in `CLAUDE.md`.

## 3. Project rules and long-term memory
- Add your workflow to `CLAUDE.md`: plan, sign-off, build, review.
- Keep the agent's long-term memory in `docs/`, in git, with one job per file:
  - `brief.md`: the original goals. Already there; stays as written.
  - `decisions.md`: what we chose and why. Already there.
  - `architecture.md` (new): how the code works now, package by package. The structure table moves here from `CLAUDE.md`.
  - `status.md` (new): current milestone, what's done, what's next, known problems.
  - `plans/` (new): each signed-off plan, numbered, with a short note on how it turned out. This plan is the first.
- Every iteration updates them:
  - Plan: read `status.md`, `architecture.md` and `decisions.md` first.
  - Sign-off: save the plan in `plans/` and record new decisions.
  - Build: update `architecture.md` along with the code.
  - Review: record your findings and the outcome in the plan and `status.md`.
- An iteration isn't done until these docs match the code. `CLAUDE.md` stays short and points to them.
- Add the mise and testify rules there, and replace its list of raw commands with `mise run check`.

## 4. How you verify
- Run `mise run check:full` (this ends a milestone), then `mise run dev`: an orange square should move in a circle.
- Change the movement code in `examples/mover/scripts/mover.go` and save: it should change without a restart.
- `Speed` and `Radius` defaults won't change on save, because a reload keeps the live field values.
- Once you're happy, I make the first commit. Milestone 2 (entities, components, scenes) gets its own plan.

## Outcome

Reviewed by the owner on 2026-12-27: it works. Window captures also showed the square moving in both modes.

Finding: `check:full` already takes over 20 s, nearly all of it in three slow script reload tests.
