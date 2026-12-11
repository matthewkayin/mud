# Stealth

A mob can hide, so that the other mobs in its room can't see it. The code is in `backend/world/mob.go` (`Hide`, `NarrateHide`, `Reveal`, `CanSee`), `backend/world/mob_checks.go` (`rollStealth`) and `backend/game/menu_world_stealth.go` (the `hide` and `reveal` commands).

## Hidden mobs

A hidden mob has `MOB_FLAG_HIDDEN` set in its flags (`Mob.CheckFlag`, `Mob.SetFlag`). The flag isn't saved, so a character always enters the world visible.

`Mob.CanSee(other)` is false when `other` is hidden and isn't the mob itself. A hidden mob always sees itself, and everyone else sees everything it can. Visibility goes through `CanSee`, so new rules about who can see whom belong there:

- `Room.VisibleOccupants(world, viewer)` lists the occupants a viewer can see. The room description's list of occupants, `fuzzyFindMob` (so `look at`, `attack`, `cast ... on` and every other command that targets a mob) and the client's mobs table (`getSocketRoomMobs`) all use it. The mobs table and `fuzzyFindMob` share the same list, so the table's fuzzy numbers always match what the player can type. A hidden mob still finds itself with `self` or by name.
- `isTargetValid` is false for a target the mob can't see. An attack or a spell on a mob that hides before it resolves silently goes idle on the attacker's next turn.
- `isHostileTo` is false for a mob the NPC can't see. A hostile NPC won't pick a hidden player as its target, and a hidden mob next to an NPC that has threat on it isn't in combat (`IsInCombat`).
- `Npc.getHighestThreat` skips hidden threats but keeps them in the threat table. An NPC whose target hides switches to its next highest visible threat, and the hidden mob's remaining threat counts again once it is revealed.

## Hiding and revealing

`Mob.Hide` stops the mob's current action (silently, with `SetModeIdle`) and rolls the stealth check. On success the mob is hidden. On failure it stays visible and its `escapeChance` resets to 0. `Mob.NarrateHide` calls `Hide` and tells the room "X disappeared into the shadows." or "X tried to hide, but they were detected!".

The `hide` command requires the Sneak skill ("You don't know how to do that." otherwise) and refuses when the player is already hidden. It resolves instantly in the handler, and works in combat. `reveal` clears the flag and announces "X is no longer hidden.", or replies "You are not hidden right now.".

`Mob.Reveal` clears the flag and announces it. `Mob.update` calls it when an attack, cast, item use or taunt resolves, so these actions always reveal the mob. Commands that resolve instantly in their handlers (looking, taking items, talking) don't.

A bow attack reveals the mob when the arrow is loosed, not while the mob takes aim (see [Charging and concentration](mob_actions.md#charging-and-concentration)). While aiming, a hidden mob stays hidden and untargetable, and only it is told "You are taking aim...", so the room isn't tipped off.

Lua can hide a mob, for example as part of an NPC's behavior, with `world.mob_hide(mob)`, which says nothing, or `world.mob_narrate_hide(mob)`, which uses the same messages as the `hide` command. Both return whether the mob is now hidden.

## Moving while hidden

`Mob.Walk` doesn't announce a hidden mob leaving or entering. Instead, the mob rolls the stealth check against the new room (`rollHide`, which unlike `Hide` keeps a queued action). On failure it becomes visible and the room hears "X tried to sneak into the room, but they were detected!".

## The stealth check

`rollStealth` rolls a `CHECK_STEALTH` check. For each enemy in the room, it works out a contested chance of the hider's `STAT_STEALTH` against the enemy's `STAT_FOCUS`, weighted by `CHECK_STEALTH_WEIGHT`, the hider's `escapeChance` and the enemy's `alertness`. The check uses the lowest of those chances. With no enemy in the room, hiding always succeeds without a roll.

Only enemies count as observers: mobs on the other side of `IsEvil`. Players, and friendly NPCs, are never enemies of a player, so they never count against a player's stealth. Counting them would penalize a thief for bringing a high-focus character in their party. For an evil NPC that hides, the observers are the players and friendly NPCs in the room.
