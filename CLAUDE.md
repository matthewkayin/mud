# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

A multi-user dungeon (MUD) with a Go game server (`backend/`, module `mud`) and a React/Vite web client (`frontend/`). The original game is Castle Recurse, built for the Recurse Center.

## Refactor in progress

The branch `kayin/mudkit-refactor` is rebuilding the project from scratch. The goal is server software that other people can configure to run their own MUD, so game-specific values (such as the game's name) come from config instead of the code.

- Commit `ae485c7` ("begin refactor") deleted the old server, client, world editor, data and most of the docs. The old implementation is at `feb5cd1` (also `main`). Read it with `git show feb5cd1:<path>` (e.g. `git show feb5cd1:backend/game/game.go`) or list it with `git ls-tree -r --name-only feb5cd1`. Use it as a reference when rebuilding a feature, not as code to restore wholesale.
- Only describe and rely on what exists in the working tree. Many things the old code had (game loop, world simulation, Lua scripting, Disco deployment, most of `docs/backend/`, `docs/deployment.md`) don't exist yet on this branch.
- When you rebuild something from the old code, update this file and `docs/` to cover it.

### Current state

- `backend/main.go` sets up logging to stdout and `logs/<timestamp>.log`, loads env, creates `saves/accounts`, and runs the HTTP server on `PORT` until SIGINT/SIGTERM. There is no game loop yet.
- `backend/env/env.go` loads `NAME`, `PORT` and the optional `ENABLE_DEBUG_AUTH` from `backend/.env` or the OS environment. `NAME` is the game's identity. `ENABLE_DEBUG_AUTH=true` allows password-less, per-tab sign-in for testing (see `docs/backend/accounts.md`).
- `backend/api/` holds `ApiState` (in-memory sessions) and username/password accounts with the `/api/auth/me`, `register`, `login` and `logout` routes (see `docs/backend/accounts.md`).
- `backend/world/` loads Lua world data (items, NPCs, races, backgrounds, rooms, including the NPCs each room spawns) from `backend/data/` and places rooms on the map using `backend/data/layout.json` (see `docs/backend/world_data.md`). Loading collects every problem in the data folder (file, field key, line, layout room index, severity) instead of stopping at the first; the server logs them all and won't start if any is an error. Consumable items are used with the `use` command, which queues `MOB_MODE_USE_ITEM` and sets `Mob.HasPendingAction` (sent to the client as the status's `action`, which animates the prompt); `Mob.update` resolves it on the next tick by calling the item's Lua `on_use`, clearing `HasPendingAction` on the mob's turn. `attack` and `stop` are in `backend/game/menu_world_combat.go`. Every action a mob starts goes through `Mob.beginAction`, which announces the cancellation of an action already in progress (see `docs/backend/mob_actions.md`). Item targets are `ItemTarget{Holder, Mob, Room, Id}` (held by a mob, a room's floor, or a room's chests), looked up by the item's instance ID with `Mob.findTargetItem`. Players find them with `fuzzyFindTargetItem`, which `look at <item> [in <location>]` also uses; when the best matches are in more than one location, it fails with `FUZZY_RESULT_AMBIGUOUS_LOCATION` and the player must add `in <location>`. `backend/scenarios/item_reach_test.go` covers which items a player can reach as a target. A `Mob` holds either a `Character` or an `Npc` pointer, and its methods (`GetAttacks`, `IsHostile`, `Message`, ...) hide which one; see `docs/backend/mob_actions.md`.
- Conditions (e.g. Poison) load from `backend/data/conditions/`, with effects such as damage over time. Lua adds and removes them with `mob_add_condition` and `mob_remove_condition` (an item's `on_use`, for example), and `Mob.update` applies their effects each tick and removes them when their time runs out. The player's condition names are sent to the client in the status's `conditions` and shown below the MP meter. An NPC's data, and any equipped item, can list `immunities` (condition names); `Mob.addCondition` silently ignores a condition the mob is immune to. `backend/scenarios/conditions_test.go` covers poison and its cure, and `backend/scenarios/immunities_test.go` covers immunities.
- Stealth: characters with the Sneak skill `hide` (and `reveal`) in `backend/game/menu_world_stealth.go`. A hidden mob (`MOB_FLAG_HIDDEN`) is left out of the room listing, fuzzy mob targeting and the client's mobs table for everyone but itself (`Mob.CanSee`), isn't a valid target, and isn't attacked or targeted by NPCs. Attacking, casting, using an item or taunting reveals it, and moving while hidden rolls stealth again in the new room. The status's `hidden` tells the client. Lua NPCs can hide with `mob_hide` and `mob_narrate_hide`. See `docs/backend/stealth.md`; `backend/scenarios/sneak_test.go` covers it.
- Level requirements: equipment and consumables can have a `required_level`, and so can spells (spellbooks and scrolls use their spell's). Equipping (`Character.EquipFromInventory`), using and learning from a spellbook (the `use` command in `backend/game/menu_world_item.go`) refuse characters below it, and `look`/`study` show it. See `docs/backend/world_data.md`; `backend/scenarios/levels_test.go` covers it.
- Shopping: `shop with <npc>` starts a session with a merchant (an NPC with `wares`), and `buy [amount] <item>` / `sell [amount|all] <item>` (and `buy list` / `sell list`) trade with it, in `backend/game/menu_world_npcs.go`. Gold is `World.ItemGold`; selling pays `itemSellPrice` (half price, rounded down), and gold can't be sold. `talk` and `shop` share one session (`Player.interactingNpcHandle`), so talking to another NPC or leaving the room ends shopping. `backend/scenarios/shop_test.go` covers it.
- Bows and concentration: `Mob.chargeTimer` counts the turns an action takes, including the turn it goes off on (1 is instant). A bow attack's first shot takes 2: it takes aim for one turn, then fires. A spell takes its `cast_time` (`SPELL_CAST_TIME_INSTANT` is 1). A mob whose `chargeTimer` is above 0 rolls `CHECK_CONCENTRATION` when it takes damage, but only once the action has started on the mob's turn (`HasPendingAction` is false), so an instant spell is never interrupted. On a failure a bow restarts its charge and a spell is dropped. A hidden archer stays hidden while aiming. See `docs/backend/mob_actions.md`; `backend/scenarios/concentration_test.go` covers it.
- Giving: `give [amount] <item> to <player>` (in `backend/game/menu_world_item.go`) doesn't move the item right away. It offers it by setting the target's `Player.submenu` to a `SubmenuGive` (`backend/game/submenu_give.go`), unless the target already has a submenu. The target answers `yes` or `no`; any other input goes on to the normal commands. `SubmenuGive.update` runs every tick and cancels the offer after `SUBMENU_GIVE_DURATION`, or when either player leaves the room, logs out or is in combat; accepting fails if the giver no longer has the item or the receiver no longer has space. Item transfers (`take`, `put`, `drop`, `give`) are all-or-nothing: `inventoryTransferFindItem` refuses an amount larger than the source holds or than fits in the destination. `backend/scenarios/give_test.go` and `backend/scenarios/inventory_transfer_test.go` cover them.
- Trading: `trade with <player>` (in `backend/game/menu_world_trade.go`) sends a request and gives both players a `SubmenuTrade` (`backend/game/submenu_trade.go`) sharing one `TradeSession`. The receiver answers `accept` or `reject`, the requester can `cancel`, and the request expires after `SUBMENU_TRADE_REQUEST_DURATION`. In the session, players `offer` and `withdraw` items (the offer holds copies matched to inventory items by ID), check `status`, `cancel`, or `confirm`; any offer change clears both confirmations, and the items swap when both have confirmed and each inventory has room after giving its own offer away. Every tick and command, `SubmenuTrade.validate` ends the session when either player leaves the room, logs out or is in combat, and shrinks offers whose items left the inventory. Unhandled input goes on to the normal commands. `backend/scenarios/trade_test.go` covers it.
- Crafting: recipes load from `backend/data/recipes/` (`backend/world/recipe.go`: a name, a `required_skill`, an optional `required_level`, and `materials` and `outputs` lists of `{ item, amount }`). Characters learn them through Lua `world.player_learn_recipe` (e.g. from an item's `on_use`), which calls `Character.LearnRecipe` to check the skill, level, already-known and safe-zone rules. `recipe info <recipe>` and `craft [amount] <recipe>` are in `backend/game/menu_world_craft.go`; crafting needs a safe zone, enough materials and inventory space for every craft. `backend/scenarios/crafting_test.go` covers it.
- NPCs spawned with `movement = world.NpcMovement.WANDER` on a room's `npcs` entry wander: once a minute out of combat, `Npc.update` moves them with `Mob.Move` to a random adjacent room in their room's `zone`. See `docs/backend/mob_actions.md` and `backend/scenarios/wandering_test.go`.
- Lucky rerolls: when a player fails a check that uses luck (to-hit on either side, crit, deflect, escape, taunt, stealth, concentration), `Mob.rollCheckWithLuck` / `Mob.rollContestedCheckWithLuck` in `backend/world/mob_checks.go` roll `CHECK_LUCKY` (LCK / 200) and, on a pass, the check again. A reroll that goes the player's way is narrated by `Mob.narrateLucky` as its own message (only to the player while hidden), so the roll functions return plain `bool`. See `docs/backend/mob_actions.md`; `backend/scenarios/lucky_test.go` covers it.
- Infusions: infusions and enchantments load from `backend/data/infusions/` (`backend/world/item_infusion.go`: a name, `compatible_with` item kinds, and effects that apply a condition on hit, grant an immunity or change stats). Each item has a temporary infusion slot, which wears off after a number of attacks, and an enchantment slot. Lua puts them on items with `world.item_grant_infusion` and `world.item_grant_enchantment` (`backend/world/script_library_item.go`). `Item.NameWithCondition` lists them after the name, as `Iron Sword (Venom)`, and they're saved by name with the character. See `docs/backend/world_data.md`; `backend/scenarios/infusions_test.go` covers their effects, wearing off and saving, and `backend/scenarios/equipment_view_test.go` covers how they're shown.
- Characters have attributes (`AttributeBlock`, VIT/STR/AGI/INT/FTH/LCK, from race and class) and every mob has stats on `MobData.Stats` (`StatBlock`: max health, deflection, resistance, ...). Characters calculate theirs from attributes and gear (not saved); NPCs copy theirs from data on spawn. See `docs/backend/stats.md`.
- `backend/lsp/` is the validation language server, run with `mud lsp <data folder>` (`go run . lsp data`). It validates the data folder, including unsaved editor buffers, with the same loader, publishes diagnostics over stdio, and answers a custom `mud/roomNames` request (see `docs/backend/lsp.md`).
- `editor/` is the VS Code extension (see `editor/README.md`). It starts `mud lsp` for the workspace's data folder and opens `layout.json` in a map view (a webview drawn on a canvas, in `editor/webview/`) that creates, deletes, moves and connects rooms, sets the start room, and assigns, creates and opens room files, by applying text edits to `layout.json`. `docs/editor.md` describes the editor as a whole.
- `backend/persist/` has `WriteJsonAtomically`, the helper all save files must be written with. Save data lives in `backend/saves/` (gitignored).
- Scenario tests live in their own package, `backend/scenarios/` (test files only). They play the game through commands and world updates against small fixture worlds in `backend/scenarios/testdata/<world>/`, each laid over the shared scripts in `backend/scenarios/testdata/base/`, using the harness in `backend/scenarios/harness_test.go`. They drive `game` through its exported API: `game.NewGameState` builds a `GameState` around an already loaded world, and `RegisterPlayer`, `RemovePlayer`, `HandleCommand` and `Update` are the game loop's event handlers, which only the goroutine that owns the game state may call. Unit tests for unexported code stay next to that code (e.g. `backend/game/fuzzy_test.go`). Every random roll in `world/` must use `World.Random`, which tests seed, and every pass/fail roll goes through `rollCheck` with a `CheckType`, whose next results tests can force with `game.pushCheckResult`, and character saves go to `World.CharacterSavesFolder`, which tests point at a temporary folder. See `docs/backend/testing.md`, which also covers when to write a scenario test versus a unit test.
- `frontend/` is a new, rewritten client (see `docs/frontend.md`). It has home, sign-in, create-account and game pages and uses the server's auth routes. The game page has an empty slot for the terminal. The sidebar's view panel shows help, chat history, the inventory (`view inventory`), the equipped gear (`view equipment`, sent in the heartbeat's `equip` when it changes: each slot's item, a weapon's damage, penetration and critical modifier from `Character.GetWeapons`, the item's own stat bonuses, and its infusions with their effects), or the mobs in the player's room (with condition, mob target and fuzzy numbers, sent by the server in the heartbeat's `mobs` when they change), or the character sheet (`view stats`, sent in the heartbeat's `sheet` when it changes), or the prepared and known spells with the spell slot count (`view spells`, sent in the heartbeat's `spells` when they change), or the names of the known recipes (`view recipes`, sent in the heartbeat's `recipes` when they change), switched with `view <mode>`, which the client handles without the server.

## Commands

CI (`.github/workflows/ci.yml`) runs the backend's `go vet` and `go test` on every pull request to `main`. Before opening a PR, run the commands below for the parts you changed.

Backend (run from `backend/`, since it reads `./.env` and writes `./logs` and `./saves` relative to the working directory):
```
go run .
go test ./...
go run . lsp data   # validation language server on stdio, see docs/backend/lsp.md
```

Editor extension (run from `editor/`):
```
npm install
npm run build       # esbuild bundles (extension and map view webview) to editor/dist
npm run typecheck
npm test            # unit tests for the layout edits, with node:test
npm run package     # writes editor/mud-editor-<version>.vsix
```

Frontend (run from `frontend/`):
```
npm install
npm run dev     # Vite on :5173, proxies /api (including /api/websocket) to MUD_BACKEND_URL, default http://localhost:7272
npm run build   # tsc -b && vite build, writes frontend/dist
npm run lint
```
The frontend uses same-origin URLs (`/api/...`, `ws(s)://<host>/api/websocket`), so it works behind the Vite proxy and when served by the game server.

## Design carried over from the old server

These rules came from the old implementation. Follow them when rebuilding the matching parts unless the refactor deliberately changes them, and check the old code at `feb5cd1` for how they were done.

- The game loop is single-threaded and owns all game and world state. HTTP handlers and websocket goroutines communicate with it only through channels. Never touch game state from an HTTP handler.
- Each websocket connection has a read loop that sends events (connect, command, disconnect) to the game loop, and a write loop that drains a per-connection inbox the game loop owns and closes.
- `world` is a pure simulation that communicates outward through events and knows nothing about players or networking.
- Persistence is JSON. Saved files reference script-loaded data by name, not by load-order ID.

## Style
Go code uses long descriptive camelCase names, `SCREAMING_SNAKE_CASE` constants/enums declared with `iota`, and `log.Printf("warn: ...")` for recoverable problems. Types should be defined at the top of the file and should not be interleved with function definitions (excepting types which are defined only within the scope of a function).

In Go code, **never** combine statements with if statements (i.e. `if _, value := myFunc(); value == 5 {}`)

Player-facing text colors used tags such as `<y>name</y>`, with rules in the old `docs/backend/text_colors.md` (`git show feb5cd1:docs/backend/text_colors.md`). When player-facing messages come back, restore that doc and follow it.

## Documentation

Documentation lives in the `docs/` folder of this repo. When making plans, always check if documentation updates should be made as a part of the work.

All documentation updates should be relevant to the work being done alongside them. If the documentation that would be updated is missing, then that documentation should be added as a part of the work (for example, if you are updating the Lua scripting on the backend but find that there is no documentation for backend Lua scripts at all, then your plan should include creating a baseline set of documentation surrounding scripting).

Documentation should not contain a history or log of decisions and changes made in the repo. Documentation should contain relevant info for developers and agents to update and understand the code in the repo. (The "Refactor in progress" section above is a temporary exception and should be removed once the refactor lands.)
