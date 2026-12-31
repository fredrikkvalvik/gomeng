# 061: A package brings everything it needs

Signed off on 2026-12-31. Tried in a copy and reviewed first.

**Status:** built, waits for the owner's review.

## Goal

One package can bring a system, components, data, tools, previews and a workbench, with the same API as the scripts of a game. One line in `Host()` plugs it in. When nothing imports it any more, all it added is gone after the next build, and its data files stay.

## Today

In a dev build, a package with a system is compiled and scripts are interpreted, so there are two copies of `engine/script` with a registry each. What a compiled package registers as data, tools, previews or workbench works in release and is missing in dev, mostly without a word.

## The change

- The compiled side hands its registrations to the interpreted one when the host is made. There is still one description of types for the editor. The protocol and the editor's window do not change.
- The tools and previews of a package run compiled, called from the scripts' host as its functions are. There is no second host beside it.
- Each host has its own entries of data. One host is in use at a time: the game's, or a preview's while that runs. Only `Manager` switches, and says so with a field of its own.
- Who registered something is read from the name of a function that the author gives, as `api.Exported` does, and not from the stack.
- The editor builds again also when a package is no longer used.

## Rules for authors

1. A package with a system calls `script.Compile`, and registers the rest as a game does.
2. It names the references to its data: `type EffectRef struct{ script.Ref[Effect] }`. If games need all entries, it has a function for that.
3. It has systems and components, not scripts.

What breaks a rule is refused in both modes, with a message that says what to write.

## Steps

1. Registrations and data cross, with the refusals. Tests in both modes, over a reload.
2. Tools, previews and workbenches. The wind in the guide gets data and a workbench, and the owner tries it.
3. Building again when a package goes. Guide, architecture, decisions.

## Known limits

- The code of a package's workbench does not reload live; the editor builds again.
- An endless loop in a package's tool or preview cannot be stopped, as in its system.
- A game cannot add its own kind of block to an interface of a package.
- A preview of a package cannot use `Add` or `Announce`.

## How to try it

The wind of the guide gets data and a workbench. It is made in Coin Hunt, the game of the guide.

**To the wind, in a few minutes**

1. `mise run editor`, then **File > New Project…**, type `Coin Hunt`, and click **Create**.
2. The new game has the engine from GitHub, which does not have this plan yet. In a terminal, in the folder of the game, take the one that you work on, with the path of your own folder:

   ```sh
   go mod edit -replace github.com/fredrikkvalvik/gomeng=/path/to/gomeng
   go mod tidy
   ```

3. Do "Try it: a wind" in the guide. It needs nothing from the chapters before it.

**The new part**

1. Do "Try it: gusts for the wind" in the guide, which comes after "Try it: a workbench for the enemies".
2. In the workbench, drag the circle of **Aim** and change **Seconds**. The leaf follows while you drag.
3. With the workbench open, change `1.5` in `wind/gust.go` to `3`, and save. The editor builds again, and **Stronger** does more.
4. In `scripts/leaf.go`, add a field `Other script.Ref[wind.Gust]` to `Leaf`, and read the message in the log. Take it out again.

## Outcome

All three steps are built. Functions cross instead of a second host, as planned.

- **A preview needs a second copy of its script.** Its state is in compiled code, so the script that the engine knows hands its fields to a compiled one in every update, and takes them back. A tool needs only one function.
- **Refused in both modes, when the scripts load:** a script in such a package, a field with `script.Ref` to its data, and data with a type of a package that is not compiled, such as `trajectory.Trajectory`.
- **A block of the game in a list of a package** counts as an unknown kind in both modes. The editor does not offer it, and says so about a file that has one.
- **Refused in dev builds only:** a script that makes a `script.Ref` to data of a package, or asks for all entries with `script.AllData`. A release has one copy of everything and cannot tell who asks.
- **A component must be registered after the data that it refers to.** The message says so.
- **After a package is gone,** the editor says that the game has no type of data for its file, and warns about its components. The files stay as they are.
- **A script that is gone while an entity still has it** keeps the game from starting, as before. So take what uses the package out of a script, and not the script itself.
- **`Ref.Get` takes about a fifth longer,** because the data in use is one step further away.
- **Memory:** a function that goes from interpreted to compiled code keeps its interpreter, 90 MB for each reload. A first version did that, and `TestReloadMemory` found it.
- **In the workbench of the wind, the first view is close.** One has to zoom out to see the handle. `Preview.Around` of plan 062 is for that.

Not tried: the editor in a real window. The clicks of the guide were tried in the test editor, and the real game without a window.
