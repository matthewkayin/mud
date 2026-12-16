# World Data

The game's content is loaded from the data folder, `backend/data/`, when the server starts. Most of it is Lua scripts, each returning one table. Room positions and exits are stored in `layout.json` instead.

`world.NewWorld` reads the data folder through the `fs.FS` it is given, so the same loader can run over files that aren't on disk. The server passes `os.DirFS("data")`. The validation language server (`lsp.md`) passes a filesystem that overlays unsaved editor buffers on the folder. `NewWorld` also takes the writer that scripts calling `print` write to: stdout for the server, stderr for the language server. `NewWorld` loads only the script data; the server then loads saved characters from `saves/` with `World.LoadCharacters`.

`World.RoomFileNames` maps the path of every room file that loaded, relative to `rooms/`, to its `name`. It is filled even when the layout has errors.

## Problems

Loading doesn't stop at the first bad file. `NewWorld` returns every problem it finds as a list of `ScriptProblem`s (`backend/world/script_problem.go`), along with the world. Each problem has:

- `Path`: the file it is about, relative to the data folder (or the core folder, if the folder can't be read).
- `Key`: the field it is about, if any (for example `item` in a loot entry). Problems inside `attributes`, `skills`, `details`, `interactions` and `loot` use that table's key. An unknown field's problem uses the unknown key itself.
- `Line`: the line Lua reported, for syntax errors and errors raised while the script runs. 0 otherwise.
- `RoomIndex`: for `layout.json` problems, the index of the room entry. -1 otherwise.
- `Severity`: error or warning.

A file with an error is left out of the world, so later loaders see it as missing. For example, a room whose loot names an item from a broken item file gets an "unknown item" error too. A file whose name duplicates an earlier file's is also left out. If the layout has any errors, no rooms are built.

The server logs every problem. It refuses to start if any of them is an error. Warnings don't stop it.

## Data folder

```
data/
    items/          item types
    infusions/      infusions and enchantments that can be put on equipment
    npcs/           NPC types
    races/          playable races
    backgrounds/    playable backgrounds
    rooms/          room contents
    layout.json     room positions, exits and the start room
    world.d.lua     generated LuaLS definitions for the `world` script API
```

Files load in this order: items, npcs, races, backgrounds, rooms (including the layout). A missing core folder loads as empty. A loader can refer to data loaded before it. For example, room loot tables name items. Every `.lua` file under a core folder is loaded, including files in subfolders. Other files are skipped.

Scripts run in a restricted Lua state. The base, math, string and table libraries are available, along with the `world` table (see `backend/world/script_library*.go` and the generated `world.d.lua`). Reading or creating an undefined global is an error, so declare variables `local`.

Required fields must be present. There are no defaults for them.

Unknown fields are an error, in the script's own table and in every table inside it (loot entries, chests, room NPCs, `{ min, max }` ranges, lists such as `skills`). The message names where the field is, for example `unknown field 'lot' in 'chests[2]'`. A field the loader doesn't use for that kind of data is unknown too, such as `damage` on armor. Fields whose names start with `_` are never reported, so a script can keep its own helpers and data on its table (`room._make_chest = function ... end`). A list with extra entries, or a table of fields with list entries, reports them as `unexpected entry [n]`.

`ScriptParser` (`backend/world/script_parser.go`) makes this work by recording every key the loaders read. After a script is parsed, `reportUnreadFields` reports every key no loader read. Loaders must therefore read Lua tables only through the parser (`rawGetField`, `rawGetIndex`, `rawLen`, `forEachField` and the helpers built on them), which `TestScriptParserIsTheOnlyRawTableReader` enforces, and must read all of an entry's fields before skipping it for another error, so that the error doesn't also report those fields as unknown.

## Core folders

### items

| Field | Type | Notes |
|---|---|---|
| `name` | string | Other files refer to the item by this name. |
| `description` | string | |
| `kind` | `world.ItemKind.*` | See the kinds below. |
| `price` | integer | Not negative. |
| `size` | integer | Not negative. |
| `required_level` | integer | Optional, not negative, default 0 (none). Only on equipment and `CONSUMABLE` items; spellbooks and scrolls use their spell's. The character level needed to equip or use the item. `look` shows it as "Requires level N." |

Item kinds:

| Kind | Equips to | Required skill | Extra fields |
|---|---|---|---|
| `CONSUMABLE`, `MISC` | Can't be equipped | None | None |
| `SWORD_1H`, `AXE_1H`, `HAMMER_1H`, `SIMPLE_WEAPON_1H` | Main hand, or off hand with Dual Wield | Swords, Axes, Hammers, None | Weapon |
| `SWORD_2H`, `AXE_2H`, `HAMMER_2H`, `SIMPLE_WEAPON_2H`, `BOW` | Both hands | Swords, Axes, Hammers, None, Bows | Weapon |
| `SHIELD` | Off hand | Shields | Armor |
| `CLOTHING` | Outfit | None | Armor |
| `LIGHT_ARMOR`, `HEAVY_ARMOR` | Outfit | Light Armor, Heavy Armor | Armor |
| `ACCESSORY` | Accessory | None | Armor |
| `SPELLBOOK` | Can't be equipped | None (learning checks the spell's `required_skill`) | `spell` |
| `SPELL_SCROLL` | Can't be equipped | None | `spell` |

Weapon and armor kinds have durability and need these fields:

| Field | Type | Notes |
|---|---|---|
| `max_durability` | integer | Not negative. An item below half its max durability is shown as "Damaged". |
| `reinforced_prefix` | string | Shown before the item's name while its durability is above its max durability, for example "Sharpened". |

Kinds with a required skill (all weapons, `SHIELD`, `LIGHT_ARMOR` and `HEAVY_ARMOR`) also need `skill_requirement`: an integer, not negative, giving the rank a character needs in the required skill to equip the item. `CLOTHING` and `ACCESSORY` don't have it.

Weapon kinds also need `damage` and `penetration`, both integers and not negative. They can also set `critical_multiplier`, the percent of damage dealt on a critical hit (100 is normal, 200 is double, 300 is triple). It defaults to 100 and can't be negative. Players see it as "Critical Modifier", the multiplier rounded down to one decimal (`CriticalModifierString`: 100 is 1.0, 121 is 1.2, 200 is 2.0), in the item's description and the character sheet.

Armor kinds also need `deflection`, `deflection_bonus` and `resistance` (integers, not negative), plus `evade_modifier`, `sneak_modifier` and `initiative_modifier` (integers). A character's stats add these up over every equipped item with armor data (see [stats.md](stats.md)).
Weapon and armor kinds can also have `immunities`: an optional array of condition names from `conditions/`, such as `{ "Poison" }`. An unknown name is a load error. While the item is equipped, its wearer is immune to those conditions (see [Condition immunities](#condition-immunities)).

Each item instance in the game has an `ItemId` that is unique while the server runs. IDs aren't saved: loaded items get new ones. Consumables and spell scrolls stack.

#### Consumables

Items with `kind = world.ItemKind.CONSUMABLE` also have:

| Field | Type | Notes |
|---|---|---|
| `target_type` | `world.TargetType.*` | What the player names after `on` in `use <item> [on <target>]`. |
| `validate_target` | function | Required when `target_type` is `ITEM` or `ARGUMENT`. `validate_target(self, target)` returns an error message string to refuse the target, or `nil` to accept it. |
| `on_use` | function | `on_use(self, target)`. Called when the item is used. |

`self` is the user's `MobHandle`. What `target` holds depends on `target_type`:

| `target_type` | `target` |
|---|---|
| `NONE` | Not passed. The player can't name a target. |
| `ALLY`, `ENEMY` | The target's `MobHandle`. Must be in the user's faction (`ALLY`) or not in it (`ENEMY`). |
| `ITEM` | The `ItemId` (an integer) of an item in the user's inventory or equipment, on the room floor, or in a container in the room. Without `in <location>`, the player's inventory, equipment and the room floor are searched. Containers are only searched when named, as in `use kit on sword in chest`. If the best matches are in more than one location (say, a sword in the inventory and one on the floor), the command fails and tells the player to add `in <location>`. A number such as `sword 2` only picks between matches in the same location. |
| `ARGUMENT` | The words after `on`, lowercased, as a string. |

Using an item is a combat action. The `use` command checks the target (calling `validate_target` if the item has it) and sets the mob to `MOB_MODE_USE_ITEM`. On the next world tick, `Mob.useItem` checks that the item and target still exist and calls `validate_target` again. Then it calls `on_use`, and if that doesn't error, removes one of the item from the user's inventory.

An item target is a `world.ItemTarget`: the item's `ItemId` and its holder, which is a mob (inventory or equipment), a room's floor, or the chests in a room. Chests are matched by searching every chest in the room for the ID, because chest indices change when corpses rot. `Mob.findTargetItem` resolves a target and also checks reach: a floor or chest item must be in the user's current room, and a mob holder other than the user must be in that room. So an item that is picked up, moved or left behind makes the queued use fail.

#### Spellbooks

Items with `kind = world.ItemKind.SPELLBOOK` have a `spell` field: the name of a spell in `spells/`. An unknown name is a load error. Using a spellbook teaches the player its spell right away and removes the book. The player must have the spell's `required_skill`, be at least its `required_level`, not already know the spell, and be in a safe zone. A spell's `required_level` is optional (integer, not negative, default 0) and is shown by `study` and by `look` on the spellbook or scroll. Learning is the only way to know a spell, so prepare and cast don't check it.

#### Spell scrolls

Items with `kind = world.ItemKind.SPELL_SCROLL` are single-use items that cast a spell. They have a `spell` field: the name of a spell in `spells/`. An unknown name is a load error. Using one needs the spell's `required_level`, but not its skill.

```lua
local item = {}

item.name = "Scroll of Firebolt"
item.description = "A single-use magic scroll that launches flames at an enemy."
item.kind = world.ItemKind.SPELL_SCROLL
item.price = 100
item.size = 1

item.spell = "Firebolt"

return item
```

The spell decides what the scroll can target. `use <scroll> [on <target>]` finds the target with the spell's `target_type` and `validate_target`, exactly as `cast <spell> [on <target>]` would, and sets the mob to `MOB_MODE_USE_ITEM`. On the next world tick, `Mob.useItem` checks that the scroll and target still exist and sets `spellToCast` to the scroll's spell and calls `Mob.spellcast`, which runs the spell's `on_cast`. If the cast succeeds, one scroll is removed. If it fails (the target is gone, or `validate_target` refuses it), the player keeps the scroll.

Anyone can use a scroll. Unlike `cast`, it doesn't need the spell's skill or the spell known or prepared, and it doesn't cost mana. It also ignores the spell's `cast_time`: it always resolves on the user's next turn, so there's no charging and no concentration check.

Players can also `look at <item> [in <location>]` to see an item's name, kind, description and weapon or armor numbers (not its durability). It finds items the same way, with `fuzzyFindTargetItem` in `backend/game/fuzzy.go`. The location is `inventory`, `room`, an equipment slot, or a container in the room. `in` (in any case) only starts a location when the words after it name one (checked by `splitArgsByItemLocation`), so names containing "in", such as a room detail "light in window", are searched whole. Without a location, `look at` tries, in order: a mob, a container, an exact room detail, an item, and then a sentence of the room description. If items match but are ambiguous, the player is told so instead of the search moving on.

Queuing an action (`SetModeUseItem`, `SetModeAttack`) sets `Mob.HasPendingAction`, and the mob's turn (`Mob.update`, once per tick) clears it before resolving the mode. The player's status heartbeat reports it as `action`, which the client shows as an animated prompt.

### npcs

An NPC's ID is its script's filename without `.lua` (`npcs/happy_cow.lua` is `happy_cow`). Rooms refer to the NPC by this ID. It must be unique across `npcs/` and its subfolders.

| Field | Type | Notes |
|---|---|---|
| `name` | string | Required. |
| `description` | string | Required. |
| `starting_disposition` | `world.NpcDisposition.*` | Required. |
| `stats` | table | Optional. Keys are `world.Stat.*`, values are integers (see [stats.md](stats.md)). Stats not given, or given as 0, are 0, except `MAX_HEALTH` (defaults to 1) and `DEFLECTION_AMOUNT` (defaults to 40, the percent of damage deflected on a successful deflect, from 1 to 100). No stat may be negative. |
| `penetration` | integer | Optional, defaults to 0. Armor penetration score. Not negative. |
| `attacks_per_round` | integer | Optional, defaults to 1. Greater than 0. Each attack deals the NPC's `world.Stat.DAMAGE` stat with `penetration`. |
| `stickiness` | integer | Optional, defaults to 0. A percent from 0 to 100 by which the NPC lowers the escape chance of players it's hostile to. Only the stickiest enemy in the room counts (see [mob_actions.md](mob_actions.md#escaping-combat)). |
| `experience_worth` | integer | Optional, defaults to 0. Not negative. |
| `immunities` | array | Optional. Names of conditions from `conditions/` the NPC is immune to, such as `{ "Poison" }`. An unknown name is a load error (see [Condition immunities](#condition-immunities)). |
| `loot` | array | Optional. Items the NPC drops, in the same format as a room's `loot`. |
| `wares` | array | Optional. Item names the NPC sells. An NPC with wares is a merchant: players `shop with` it, `buy` its wares at their `price` and `sell` it any item except gold for half its price, rounded down. |
| `init` | function | Optional. `(self)`, called when the NPC spawns. Returns the NPC's instance state table. |
| `update` | function | Optional. `(self, instance)`, called each world update with the table `init` returned. |

#### Condition immunities

`Mob.addCondition` (`backend/world/mob.go`) does nothing when the mob is immune to the condition (`Mob.isImmuneTo`): the condition isn't added or extended, and no message is sent. An NPC is immune to the conditions in its data's `immunities`. A player is immune to the conditions in the `immunities` of any item they have equipped, so removing the item ends the immunity. Any mob is immune to a condition while it has another condition with a `GRANT_IMMUNITY` effect naming it (`{ type = world.ConditionEffectType.GRANT_IMMUNITY, condition = "Poison" }`), so the immunity ends when that condition does. An unknown condition name is a load error. Becoming immune doesn't remove a condition the mob already has. `backend/scenarios/immunities_test.go` covers all three kinds.

### infusions

An infusion (`backend/world/item_infusion.go`) is a set of effects that a script puts on a piece of equipment. Infusion files load after conditions, which their effects name. Each item has two infusion slots (`InfusionSlot`): a temporary infusion, which wears off after a number of uses, and a permanent enchantment. Any infusion can go in either slot. In practice, only weapons get temporary infusions, but any gear can have an enchantment.

| Field | Type | Notes |
|---|---|---|
| `name` | string | Required. Unique across `infusions/`. Saves and scripts refer to the infusion by this name. |
| `compatible_with` | array | Required. The `world.ItemKind.*` values of the items the infusion can be put on. |
| `effects` | array | Required. Tables with a `type` (`world.InfusionEffectType.*`) and that type's fields. |

| Effect type | Fields | Effect while the item is equipped |
|---|---|---|
| `APPLY_CONDITION` | `condition`, `apply_duration`, `apply_chance` (a percent) | Each hit made with the weapon rolls `CHECK_APPLY_CONDITION` at `apply_chance` (with a lucky reroll for players) to give the target the condition for `apply_duration` ticks. |
| `GRANT_IMMUNITY` | `condition` | The wearer is immune to the condition (see [Condition immunities](#condition-immunities)). |
| `STAT_CHANGE` | `stats` (keys are `world.Stat.*`) | Added to the item's stat bonuses (`Item.getStatBonuses`). |

```lua
local infusion = {}

infusion.name = "Venom"
infusion.compatible_with = { world.ItemKind.SWORD_1H, world.ItemKind.SIMPLE_WEAPON_1H }
infusion.effects = {
    { type = world.InfusionEffectType.APPLY_CONDITION, condition = "Poison", apply_duration = 30, apply_chance = 25 },
}

return infusion
```

Scripts add infusions with `world.item_grant_infusion(holder, item_id, infusion, uses)` (temporary) and `world.item_grant_enchantment(holder, item_id, infusion)`, usually from the `on_use` of a consumable with `target_type = world.TargetType.ITEM`. The item must be in the player's inventory or equipment, and its kind must be in the infusion's `compatible_with` (an incompatible item is a script error). A consumable's `validate_target` can refuse an incompatible item up front with `world.item_accepts_infusion(holder, item_id, infusion)`. Either one replaces an infusion already in that slot, and the character's stats are recalculated, so an enchantment on worn gear takes effect right away. Each hit made with the weapon (not a dodged attack) uses up one of the temporary infusion's uses, and the infusion is removed when they run out. `backend/scenarios/infusions_test.go` covers infusions and enchantments.

`Item.NameWithCondition` lists the item's infusions after its name, in slot order, as `Damaged Iron Sword (Venom, Keen)`. `look` lists each infusion with its effects, and so does the client's equipment view. A character save stores each item's infusion names and its remaining temporary uses.

### races and backgrounds

Races and backgrounds have the same fields. A new character's attributes and skills are the sum of its race's and its background's.

| Field | Type | Notes |
|---|---|---|
| `name` | string | Save files refer to the race or background by this name. |
| `description` | string | |
| `attributes` | table | Keys are `world.Attribute.*`, values are integers. |
| `skills` | table | Keys are `world.Skill.*`, values are integers. |

### rooms

A room file describes what is in a room, not where the room is. `layout.json` places room files on the map.

| Field | Type | Notes |
|---|---|---|
| `name` | string | Required. |
| `description` | string | Required. |
| `details` | table | Optional. Maps a detail name to the text shown when a player looks at it. |
| `interactions` | table | Optional. Maps a lowercase verb to a function `(state, player, arg)` that runs when a player in the room types that verb. |
| `reset` | function | Optional. Called each time the room resets, every 5 minutes. |
| `loot` | array | Optional. Items the room restocks on reset. It is a list of entries, even with one entry: `loot = { { item = "Bread", amount = 12, drop_chance_percent = 100 } }`. Each entry has `item` (an item name), `amount` (an integer or `{ min, max }`), `drop_chance_percent`, and an optional `durability_percent` (an integer or `{ min, max }`, defaults to 100). It is a percent of the item's `max_durability` and can be above 100, which gives a reinforced item (shown with its `reinforced_prefix`). |
| `zone` | string | Optional. The room's zone. `"safe"` makes the room a safe zone, where mobs regain 1 HP every update. Wandering NPCs only move between rooms in the same zone. |
| `npcs` | array | Optional. NPCs that spawn in the room. Each entry has `id` (an NPC id), an optional `respawn_duration` in world updates (defaults to 5 minutes) and an optional `movement` (`world.NpcMovement.*`, defaults to `STATIONARY`). A `WANDER` NPC moves to a random adjacent room in the same zone once a minute while it isn't in combat (see [mob_actions.md](mob_actions.md#wandering)). Each NPC spawns when the server starts and respawns in its spawn room after it is gone. |

Rooms with a `reset` function get a `state` table, which is passed to their interactions.

## layout.json

`layout.json` holds the map: where each room is, which rooms connect, and where new characters start. Editors write it, so it is plain JSON rather than Lua.

```json
{
    "start": { "x": 0, "y": 0, "z": 0 },
    "rooms": [
        { "position": { "x": 0, "y": 0, "z": 0 }, "path": "presentation_space.lua", "exits": ["west", "up"] },
        { "position": { "x": -1, "y": 0, "z": 0 }, "path": "kitchen.lua", "exits": ["east"] }
    ]
}
```

- `start`: the position of the room new characters start in.
- `rooms`: one entry per room on the map.
  - `position`: integer `x`, `y`, `z`. North is `-y`, east is `+x`, up is `+z`. A room's position is its identity. Save files refer to rooms by position, so moving a room moves any character standing in it.
  - `path`: the room's Lua file, relative to `rooms/` (for example `kitchen.lua`).
  - `exits`: directions from `north`, `east`, `south`, `west`, `up`, `down`. Each one leads to the room next to this one in that direction.

All fields are required, and unknown fields are an error. The layout is also invalid if:

- two rooms share a position,
- `start` isn't the position of a room,
- an exit isn't a valid direction, or is listed twice on the same room,
- an exit leads to a position with no room,
- an exit has no matching exit back. Exits are two-way, so a room's `east` exit needs a `west` exit on the room to its east,
- a room's `path` is empty, or isn't a room file that loaded.

The same room file can be used by more than one room. Each copy gets its own inventory and state. Because this is usually a mistake, it is reported as a warning.

Rooms are indexed in the order they appear in `rooms`.

The loader is in `backend/world/layout.go` (parsing and validation) and `backend/world/room_parse.go` (building the rooms).
