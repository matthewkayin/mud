# Mob actions

## Mob ownership

A `Mob` (`backend/world/mob.go`) belongs to exactly one `Character` or `Npc`, held in `Mob.Character` or `Mob.Npc`; the other is nil. `Mob.MobData` points to the owner's `MobData` (name, room, health, mana, inventory).

`Mob` methods hide the difference where both kinds of mob have an answer: `IsPlayer`, `IsEvil`, `IsHostile`, `Message` (does nothing for NPCs), `DescribeToPlayer`, `InventoryCapacity` and `GetAttacks`. Stats such as max health and deflection don't need this: both kinds of mob keep them on `MobData.Stats`, read with `Mob.Stat` (see [stats.md](stats.md)). Logic that applies to only one kind of mob, such as equipment durability or the player key, checks `mob.Character` or `mob.Npc` directly.

## Attacks

`Mob.GetAttacks` returns the attacks a mob makes in one round. An NPC makes `attacks_per_round` attacks, each dealing its `STAT_DAMAGE` with its `penetration`. A character's attacks come from `Character.GetWeapons`, which lists each weapon the character attacks with once, along with its damage, penetration and `AttacksPerRound`:

- The main hand weapon deals (its damage + `STAT_DAMAGE`) * STR / 10, rounded down.
- The off hand weapon, when the main hand isn't two-handed, deals that times `50% + min(50%, 50% * AGI / maxAgility)`, rounded down again, where `maxAgility` is a base 10 AGI scaled to `CHARACTER_MAX_LEVEL` (20). So it deals half at 0 AGI and full damage at `maxAgility` or above.
- Both come from `Character.weaponDamageWithModifiers`, which returns 0 for a slot other than the hands.
- When neither hand produced a weapon and at least one hand is free, the character attacks unarmed for STR / 2 + `STAT_DAMAGE` with no penetration.

`Character.GetAttacks` repeats each weapon's attack `AttacksPerRound` times (always 1 for now, until weapons have a speed). Anything that describes a character's weapons, such as the character sheet's `weapons`, reads `GetWeapons`, so that a weapon making several attacks is shown once.

`Mob.attackTarget` resolves one `MobAttack` (damage, penetration, and the equipment slot of the weapon, if any):

1. The deflect chance is `(target deflection - penetration) * MOB_DEFLECTION_PER_POINT` percent, clamped to 0–100.
2. A deflected attack deals `deflectionAmount` percent of its damage.
3. The target's flat resistance is subtracted, with a minimum of 1 damage.
4. An attack made with a weapon costs the weapon 1 durability (`Character.subtractDurabilityFromEquipment`). A weapon that breaks is unequipped.

Characters have no deflection or resistance of their own yet.

### Lucky rerolls

Every pass/fail check that matters to a player gives them a chance to get lucky: to-hit (as attacker and as defender), crit, deflect, escape, taunt, stealth and concentration. The rolls in `backend/world/mob_checks.go` go through two helpers:

- `Mob.rollCheckWithLuck` rolls a check for the mob. If a player fails it, they roll `CHECK_LUCKY` (`Mob.rollLucky`, LCK / 200, or 0.5% per point), and if that passes, the check is rolled once more.
- `Mob.rollContestedCheckWithLuck` is for the to-hit roll, where both sides can get lucky. The attacker gets lucky as above. If the check passes and the defender is a player, the defender rolls `CHECK_LUCKY`, and if that passes, the check is rolled once more, this time hoping for a failure (an evade).

NPCs never roll for luck. A crit still skips the deflect roll, so a player can't get lucky out of a crit.

When a reroll goes the player's way, `Mob.narrateLucky` sends "<y>Name</y> got <r>lucky</r>!" as a message of its own, before the caller narrates the outcome, so an attack with two lucky rerolls gets two. Callers only see pass or fail. A passed concentration check has no message of its own, so its lucky message is "<y>Name</y> got <r>lucky</r> and kept their concentration!". The message goes to the room, or only to the player if they're hidden when they roll (sneaking into a room, or concentrating while hidden).

Every mob (player character or NPC) has a `Mode` and a `Target` (`backend/world/mob.go`). The mode is what the mob is doing:

| Mode | Started by | Notes |
| --- | --- | --- |
| `MOB_MODE_IDLE` | `SetModeIdle`, `Stop` | Doing nothing. |
| `MOB_MODE_ATTACK` | `SetModeAttack` (`attack` command, hostile NPCs) | Keeps going until the target is gone, the mob stops, or (for NPCs) the target is no longer an enemy. A bow charges first, see [Charging and concentration](#charging-and-concentration). |
| `MOB_MODE_CAST` | `SetModeCast` (`cast` command) | Checks mana each turn and counts `chargeTimer` down. On the turn it reaches 0, calls `Mob.spellcast` (which casts `spellToCast`), spends the mana if the cast succeeded, and goes idle. |
| `MOB_MODE_USE_ITEM` | `SetModeUseItem` (`use` command) | Resolves once in `Mob.update`, then goes idle. Spell scrolls also use this mode: `useItem` sets `spellToCast` to the scroll's spell and calls `Mob.spellcast`, so a scroll skips the cast mode's mana and `chargeTimer`. See [Spell scrolls](world_data.md#spell-scrolls). |
| `MOB_MODE_TAUNT` | `SetModeTaunt` (`taunt` command) | Resolves once in `Mob.update`, then goes idle. See [Threat and taunt](#threat-and-taunt). |

## Pending actions

Starting an action sets `HasPendingAction`. The client shows this as the status's `action`, which animates the prompt. `Mob.update` clears it on the mob's next turn, and that is when the action starts. An action that is still pending hasn't started yet.

## Starting and cancelling actions

Every mode a mob chooses to start must go through `Mob.beginAction`. It announces the cancellation of whatever the mob was already doing, then sets the new mode, sets the target and marks the action pending. `Mob.Stop` (the `stop` command) announces the cancellation in the same way and then goes idle.

`announceActionCancelled` messages the room only when all of these are true:

- The current action has started (`HasPendingAction` is false). A pending action is replaced without a message.
- The target is still valid (`isTargetValid`). If the target died, left the room or hid from the mob, nothing is announced.
- The mode is attack ("stopped attacking") or cast ("cancelled their spell"). Cancelling an item use is never announced.

`SetModeIdle` is the silent reset. Use it when the action ends by itself: an item use resolving, a target becoming invalid, or the mob leaving the room. `Mob.Walk` silently ends attacks and casts, because their targets are in the old room. A queued item use survives the move, and `useItem` checks its target when it resolves.

`attack` on the target the player is already attacking changes nothing and replies "You are already attacking X." This teaches players that attacks continue on their own.

## Charging and concentration

Some actions charge before they go off. `Mob.chargeTimer` is the number of the mob's turns the action takes, **counting the turn it goes off on**. Each of the mob's turns subtracts 1. While the timer is still above 0 after that, the turn is spent charging. The turn it reaches 0 (or below), the action goes off. A charge time of 1 is instant: the action goes off on the mob's next turn. A charge time of 2 charges for one turn and goes off on the turn after. `beginAction` and `SetModeIdle` set the timer to 0.

- **Bows.** `SetModeAttack` sets the timer to `MOB_BOW_CHARGE_DURATION` (2) when the mob wields a bow in its main hand (`isWieldingBow`, characters only). So a bow takes aim for one turn and fires on the next. A charging turn announces "X is taking aim..." to the room, or tells only the mob "You are taking aim..." if it's hidden. When the shot goes off, the mob is revealed, the room hears "X loosed an arrow!", and the attack resolves. Only the first shot of an attack charges. After that the timer stays at or below 0, so later rounds fire right away.
- **Spells.** `SetModeCast` sets the timer to the spell's `cast_time`. `SPELL_CAST_TIME_INSTANT` is 1, so an instant spell goes off on the caster's next turn. A spell with `cast_time = 3` announces "X is casting a spell..." on two turns and is cast on the third. The spell's description shows a cast time of 1 as "Instant" and any other cast time as its number.

Melee attacks, item uses (scrolls included) and taunts don't set the timer, so it stays at 0.

A mob is concentrating (`Mob.isConcentrating`) while `chargeTimer` is above 0 and the action is no longer pending (`HasPendingAction` is false). That is from the mob's first charging turn until the turn the action goes off. A queued action hasn't started until the mob's turn, so damage that lands before that turn never rolls. An instant spell goes off on that first turn, so it is never interrupted. A spell with a cast time of 2 rolls for damage after its charging turn: later in the same round if the caster acted first, or in the next round before the caster's turn otherwise. When a concentrating mob takes damage (`Mob.damage`, from an attack or `mob_magic_damage`), it rolls a `CHECK_CONCENTRATION` check (`rollConcentration` in `backend/world/mob_checks.go`), a contested chance of its `STAT_FOCUS` against half the damage. On a failure the room hears "X lost their concentration!", before the hit is announced, and:

- A bow's timer goes back to `MOB_BOW_CHARGE_DURATION`. The mob keeps attacking, so no cancellation is announced. The aim stays started, so it can be broken again. If the failure comes before the mob's turn in a round, it takes aim again on that turn and fires on the next.
- A spell is dropped silently with `SetModeIdle`.


Each NPC keeps a threat table (`Npc.threats`, `backend/world/npc.go`) of the mobs that have attacked it. Each hit adds its damage plus `NPC_THREAT_OFFSET` to the attacker's threat, so that the NPC remembers attacks for a while. Every tick, `Npc.update` lowers each threat by 1 and drops threats that reach 0 or whose mob is dead or gone.

`getHighestThreat` only considers threats that are alive, in the NPC's room and visible to the NPC. A threat who leaves or hides stays in the table and is picked up again if they come back or are revealed before it decays. Each tick, `shouldSwitchTargets` switches the NPC's attack to the highest threat, unless the NPC's current valid target is within `NPC_THREAT_SWITCH_PERCENT` (10%) of it, so that NPCs don't flip between targets. A hostile NPC with no target attacks the first enemy in the room.

A taunt (`MOB_MODE_TAUNT`) is made by a player against an evil (non-friendly) NPC. The `taunt <target>` command (`backend/game/menu_world_combat.go`) requires the character to have the Taunt skill (otherwise it replies "You don't know how to do that.") and an evil target, then queues the taunt as a pending action with `SetModeTaunt`. The taunt is a contested check (`rollTaunt` in `backend/world/mob_checks.go`) of the taunter's STR against the target's `STAT_FOCUS`, multiplied by `1 - tauntCooldown`. On success, `setHighestThreat` sets the taunter's threat 10% above the NPC's highest threat, plus the taunter's STR, and the NPC attacks the taunter. Every taunt, successful or not, sets the taunter's cooldown to `MOB_TAUNT_COOLDOWN_MAX`, so that an immediate retaunt can't succeed. The cooldown recovers by `MOB_TAUNT_COOLDOWN_RATE` each tick.

## Enemies and combat state

`Mob.isHostileTo(other)` answers whether a mob would fight another mob. Only NPCs have enemies: a hostile NPC is an enemy of every player, and any NPC, whatever its disposition, is an enemy of every mob it has threat on. Dead mobs are nobody's enemy, and neither is a mob the NPC can't see (a hidden mob, see [stealth.md](stealth.md)). Checks such as stealth or invisibility belong in `isHostileTo`, so that every rule below picks them up.

`Mob.IsInCombat` is true when any occupant of the mob's room is an enemy of the mob, or the mob is an enemy of any occupant. Commands that can't be used in combat (changing equipment, preparing spells) check it. Threat on a mob in another room doesn't count.

Each tick, before switching targets, `Npc.update` stops an NPC's attack if its target is no longer its enemy, announcing "stopped attacking" with `Mob.Stop`. A hostile NPC never gives up on a player, but a neutral or friendly NPC calms down once its threat on the target decays. A player who taunts a neutral NPC and then doesn't attack it loses the NPC's attention when the taunt's threat runs out.

## Escaping combat

A player who is in combat (`Mob.IsInCombat`) must roll to escape when they walk out of the room. `handleMove` checks the exit with `Mob.CanWalk`, then `Mob.Walk` (`backend/world/mob.go`) calls `Mob.RollEscape` (`backend/world/mob_checks.go`). Walking out of a room while not in combat never rolls, and NPCs never roll.

```
chance = escapeChance × (1 − stickiness / 100)
```

- `stickiness` is the highest `stickiness` (0 to 100, an NPC data field stored on `NpcData.stickiness`, see [world_data.md](world_data.md#npcs)) among the mobs in the room that are enemies of the player (in the code, `occupant.isHostileTo(player)`), worked out inside `Mob.RollEscape`. Only the stickiest enemy counts: a slime with 100 stickiness traps the player even if the other enemies have none.
- `escapeChance` (`Mob.escapeChance`, 0 to 1) is the escape cooldown. Every mob starts at `MOB_ESCAPE_CHANCE_MAX` (1). Every escape attempt, pass or fail, drops it to 0, and `Mob.update` adds `MOB_ESCAPE_CHANCE_RECOVERY_RATE` (0.1) each tick, so it's full again after 10 ticks. A player can escape a first encounter easily, but can't keep running from room to room.

The roll is a `CHECK_ESCAPE` check through `rollCheckWithLuck`, so tests can force it and a player can get lucky (see [Lucky rerolls](#lucky-rerolls)). On a failure, the player stays in the room, the action they had started (such as an attack) keeps going, and the whole room is told which monster stopped them: "<y>Name</y> tried to escape, but <y>Monster</y> stopped them." `RollEscape` returns that monster along with the result. It's the stickiest enemy, the same one whose stickiness went into the roll. The message is the same whatever caused the failure: stickiness, the escape cooldown or bad luck. On a success, the player moves as usual, with no message about the escape (other than a lucky one), and `Mob.Walk` ends their attack or cast.

### Wimpy

Players can set a health cutoff with the `wimpy` command (`backend/game/menu_world_combat.go`): `wimpy <percent>` sets it, from 1 to 100 percent of max health, `wimpy off` turns it off, and `wimpy` shows it. The cutoff is `Character.Wimpy`, a percent, where 0 means off. It's saved in the character's JSON as `Wimpy`, and saves without the field load it as 0.

At the end of a player's `Mob.update`, after their action, `Character.updateWimpy` (`backend/world/character.go`) runs. Wimpy is triggered (`Character.isWimpyTriggered`) when the player is alive, has wimpy on, has health at or below that percent of max health (`Health * 100 <= Wimpy * max health`), and is in combat (`Mob.IsInCombat`). While it's triggered:

- The player flees back the way they came (`Character.CameFrom`, set by `Mob.Walk`, not saved, north until the player moves). If they can't walk that way (`Mob.CanWalk`), a random direction they can walk is picked with `World.Random`. The player is told "You panic and flee <direction>!", then `updateWimpy` calls `Mob.Walk`, escape roll included. A successful flee is narrated like any other walk.
- After a failed escape, wimpy waits `WIMPY_FLEE_INTERVAL_TICKS` (4) updates before trying again, counted down in `Character.WimpyUpdatesUntilFlee`. Every attempt drops `escapeChance` to 0, so this gap decides each retry's chance: 4 updates of recovery gives 0.4, before stickiness. Trying every update would keep the chance near 0.
- After reaching a new room, or whenever wimpy stops being triggered, the countdown goes back to 0, so the next attempt is immediate. A player who flees into another room with hostile monsters keeps fleeing from there.
- In a room with no exits, the player is told "You want to flee, but there's nowhere to run!" on every update while wimpy is triggered, and nothing else happens.

The countdown is on `Character`, not `Player`, so it carries through logging out and reconnecting: `Player` is deleted when the connection closes, but the `Character` stays loaded in `World.Characters`. The countdown isn't saved, so it resets when the server restarts.

## Wandering

An NPC spawned with `NPC_MOVEMENT_TYPE_WANDER` (a room's `npcs` entry with `movement = world.NpcMovement.WANDER`, see [world_data.md](world_data.md)) takes a step every `NPC_MOVEMENT_STEP_DURATION` (one minute). Each tick it isn't `IsInCombat`, `Npc.update` counts down its `movementTimer`. When the timer runs out, the NPC moves with `Mob.Walk` in a random direction it can walk (`Mob.CanWalk`) into an adjacent room in the same zone as its current room, then the timer restarts. A new NPC starts with a full timer, so it doesn't move on its first update. The timer doesn't count down in combat, so a wandering NPC never walks out of a fight. `Mob.Walk` announces "X left the room." to the old room and "X entered the room." to the new one, for NPCs and players alike. A player then gets "You moved into X." and the room description (`Room.DescribeToPlayer` in `backend/world/room.go`, also used by `look` and login).
