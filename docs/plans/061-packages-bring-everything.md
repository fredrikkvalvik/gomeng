# 061: A package brings everything it needs

Signed off on 2026-12-31. Tried in a copy and reviewed first.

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
