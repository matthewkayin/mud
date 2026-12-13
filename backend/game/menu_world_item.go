package game

import (
	"fmt"
	"log"
	"mud/util"
	"mud/world"
	"strings"
)

var MENU_WORLD_TOPICS_ITEM = map[string]MenuHelpTopic {
	"transfers": {
		categories: []string { "items" },
		lines: []string {
			"=== Item Transfers ===",
			"The commands 'take', 'put', 'drop', and 'give' all allow you to transfer items from one place to another. These commands all use the same syntax for referring to items. That syntax is described here.",
			"1. Item names may contain multiple words. To refer to such items, you can type the name out in full, spaces included. For example 'drop potion of health'.",
			"2. If a command requires two pieces of information, then a delimeter keyword is used. For example, to take a potion from a chest you can say 'take potion of health from chest'. In this case, the 'from' keyword is a delimeter that divides up your input between 'item words' and 'chest words'.",
			"3. Item names are fuzzy matched, so you usually don't have to type the name out in full. For example, 'take potion of health' can be replaced with 'take potion' or 'take health potion'. Notice that the order of words can be re-arranged.",
			"4. If your command is ambiguous (for example, if you typed 'take potion' and there is both a health potion and a mana potion in the room), then you will be told as much and will have to specify the item in more detail.",
			"5. If there are multiple items of the same name, you can choose which one to select by specifying a number after the item name. For example, 'take potion 2 from chest'.",
			"6. If you want to transfer multiple items at once, you can specify a number before the item name. For example, 'put 2 potion into chest'. You can also use the word 'all' as your number. For example, 'take all gold from chest' or 'drop all potion'. Note that this only works with stacking items. Non-stacking items, such as swords, must be transfered one at a time.",
		},
	},
}

var MENU_WORLD_ENTRIES_ITEM = map[string]MenuEntry {
	"take": {
		usage: "take <all|item> [from <container>]",
		description: "Pick up an item from the surrounding area. Type 'take <item> from <container>' to take an item from a chest or corpse. Type 'take all' or 'take all from <container>' to take all items from the room or a container.",
		categories: []string { "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			// Get item and container words
			itemWords, containerWords, userSpecifiedContainer := splitArgsBy(args, "from")
			if userSpecifiedContainer && len(containerWords) == 0 {
				return false
			}

			// Determine target inventory
			room := &gamestate.world.Rooms[player.character.Room]
			targetInventory := &room.Inventory
			containerName := "the room"
			if userSpecifiedContainer {
				chest, err := fuzzyFindChest(room, containerWords)
				if err != nil {
					player.send(err.Error())
					return true
				}

				targetInventory = chest.GetInventory(gamestate.world, player.character)
				containerName = chest.Name
			}

			// Special case, if item words is 'all', then loot the container
			if len(itemWords) == 1 && strings.EqualFold(itemWords[0], "all") {
				// Check that target inventory has items
				if len(targetInventory.Items) == 0 {
					player.send(fmt.Sprintf("%s is empty.", containerName))
					return true
				}

				// Check player inventory capactiy
				if !player.character.Inventory.HasSpaceFor(targetInventory.Size(), world.INVENTORY_CAPACITY_PLAYER) {
					player.send("You don't have enough space in your inventory for all that.")
					return true
				}

				// Build item names
				itemNames := make([]string, 0, len(targetInventory.Items))
				for len(targetInventory.Items) > 0 {
					item := targetInventory.RemoveStack(gamestate.world, len(targetInventory.Items) - 1)
					player.character.Inventory.AddItem(item)
					itemNames = append(itemNames, fmt.Sprintf("<g>%s</g>", item.NameWithAmount()))
				}

				gamestate.world.MessageRoom(player.character.Room, fmt.Sprintf("You took %s from %s.", util.CombineNames(itemNames), containerName))
				player.isInventoryDirty = true
				return true
			}

			// Inventory transfer
			result, err := gamestate.inventoryTransfer(InventoryTransferParams {
				from: InventoryTransferLocation {
					inventory: targetInventory,
					name: containerName,
					capacity: world.INVENTORY_CAPACITY_UNLIMITED,
				},
				to: InventoryTransferLocation {
					inventory: &player.character.Inventory,
					name: "your inventory",
					capacity: world.INVENTORY_CAPACITY_PLAYER,
				},
				verb: "take",
				itemWords: itemWords,
			})
			if err != nil {
				player.send(err.Error())
				return true
			}

			player.send(fmt.Sprintf("You took <g>%s</g> from %s.", result.item.NameWithAmount(), containerName))
			player.isInventoryDirty = true
			return true
		},
	},

	"put": {
		usage: "put <item> into <container>",
		description: "Puts an item from your inventory into the specified container.",
		categories: []string { "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			// Get item and container words
			itemWords, containerWords, userSpecifiedContainer := splitArgsBy(args, "into")
			if !userSpecifiedContainer || len(itemWords) == 0 || len(containerWords) == 0 {
				return false
			}

			// Find target inventory
			room := &gamestate.world.Rooms[player.character.Room]
			containerName := "the room"
			targetInventory := &room.Inventory
			if userSpecifiedContainer {
				chest, err := fuzzyFindChest(room, containerWords)
				if err != nil {
					player.send(err.Error())
					return true
				}

				targetInventory = chest.GetInventory(gamestate.world, player.character)
				containerName = chest.Name
			}

			// Transfer
			result, err := gamestate.inventoryTransfer(InventoryTransferParams {
				from: InventoryTransferLocation {
					inventory: &player.character.Inventory,
					name: "your inventory",
					capacity: world.INVENTORY_CAPACITY_PLAYER,
				},
				to: InventoryTransferLocation {
					inventory: targetInventory,
					name: containerName,
					capacity: world.INVENTORY_CAPACITY_UNLIMITED,
				},
				verb: "put",
				itemWords: itemWords,
			})
			if err != nil {
				player.send(err.Error())
				return true
			}

			gamestate.world.MessageRoom(player.character.Room, fmt.Sprintf("You put <g>%s</g> into %s.", result.item.NameWithAmount(), containerName))
			player.isInventoryDirty = true
			return true
		},
	},

	"give": {
		usage: "give <item> to <target>",
		description: "Gives an item to the target",
		categories: []string { "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			// Split args
			itemWords, targetWords, userSpecifiedTo := splitArgsBy(args, "to")
			if !userSpecifiedTo || len(itemWords) == 0 || len(targetWords) == 0 {
				return false
			}

			// Find target
			targetHandle, err := fuzzyFindMob(gamestate, player, targetWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			if targetHandle == player.mobHandle {
				player.send("You can't give items to yourself.")
				return true
			}

			// Player item transfer
			targetMob := gamestate.world.Mobs.Get(targetHandle)
			if targetMob.IsPlayer() {
				// Get target player
				targetPlayer := gamestate.getPlayerByKey(targetMob.Character.PlayerKey)
				if targetPlayer == nil {
					log.Printf("warn: mob %s IsPlayer() but their player doesn't exist.", targetMob.Name)
					player.send("Something went wrong.")
					return true
				}

				// Check that player has no submenu
				if targetPlayer.submenu != nil {
					player.send(fmt.Sprintf("<y>%s</y> is busy with another request.", targetMob.Name))
					return true
				}

				// Parse user input for the item to give
				index, amount, err := inventoryTransferFindItem(InventoryTransferParams {
					from: InventoryTransferLocation {
						inventory: &player.character.Inventory,
						name: "your inventory",
						capacity: world.INVENTORY_CAPACITY_PLAYER,
					},
					to: InventoryTransferLocation {
						inventory: &targetMob.Character.Inventory,
						name: fmt.Sprintf("<y>%s's</y> inventory", targetMob.Name),
						capacity: targetMob.InventoryCapacity(),
					},
					verb: "give",
					itemWords: itemWords,
				})
				if err != nil {
					player.send(err.Error())
					return true
				}

				// A copy of the item with the offered amount, so that messages name what was offered rather than the whole stack
				offeredItem := player.character.Inventory.Items[index]
				offeredItem.Amount = amount
				targetPlayer.submenu = newSubmenuGive(gamestate, SubmenuGiveParams {
					giverName: player.character.Name,
					giverHandle: player.mobHandle,
					item: offeredItem.Id,
					amount: amount,
				})
				player.send(fmt.Sprintf("You offered <g>%s</g> to <y>%s</y>.", offeredItem.NameWithAmount(), targetMob.Name))
				targetPlayer.send(fmt.Sprintf("<y>%s</y> offered you <g>%s</g>. Type 'yes' to accept or 'no' to reject.", player.character.Name, offeredItem.NameWithAmount()))
				return true
			}

			// NPC item transfer
			if targetMob.IsNpc() {
				player.send("Oops! NPCs cannot receive gifts yet!")
				return true
			}

			return true
		},
	},

	"drop": {
		usage: "drop <item>",
		description: "Drop an item from your inventory onto the floor",
		categories: []string { "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			room := &gamestate.world.Rooms[player.character.Room]

			// Transfer
			result, err := gamestate.inventoryTransfer(InventoryTransferParams {
				from: InventoryTransferLocation {
					inventory: &player.character.Inventory,
					name: "your inventory",
					capacity: world.INVENTORY_CAPACITY_PLAYER,
				},
				to: InventoryTransferLocation {
					inventory: &room.Inventory,
					name: "the room",
					capacity: world.INVENTORY_CAPACITY_UNLIMITED,
				},
				verb: "drop",
				itemWords: args,
			})
			if err != nil {
				player.send(err.Error())
				return true
			}

			gamestate.world.MessageRoom(player.character.Room, fmt.Sprintf("You dropped <g>%s</g>.", result.item.NameWithAmount()))
			player.isInventoryDirty = true
			return true
		},
	},

	"use": {
		usage: "use <item> [on <target>]",
		description: "Use an item",
		categories: []string { "combat", "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			// Get item words and target words
			itemWords, targetWords, userSpecifiedTarget := splitArgsBy(args, "on")
			if len(itemWords) == 0 {
				return false
			}
			if userSpecifiedTarget && len(targetWords) == 0 {
				player.send("When specifying 'on' you must specify a target.")
				return false
			}

			// Find item
			index, result := fuzzyFindInventoryItem(&player.character.Inventory, itemWords)
			if result != FUZZY_RESULT_OK {
				player.send(fuzzyFindInventoryItemResultString(result, "your inventory", itemWords))
				return true
			}

			// Get item
			item := &player.character.Inventory.Items[index]
			switch item.Kind {
				case world.ITEM_KIND_CONSUMABLE: {
					consumableData := item.Data.(world.ItemDataConsumable)

					// Check level
					if player.character.Level < item.LevelRequirement() {
						player.send(fmt.Sprintf("You must be level %d to use <g>%s</g>.", item.LevelRequirement(), item.Name))
						return true
					}

					// Find target
					target, err := findTarget(gamestate, player, FindTargetParams {
						targetType: consumableData.TargetType,
						userSpecifiedTarget: userSpecifiedTarget,
						targetWords: targetWords,
						verb: "use",
						noun: "item",
						name: item.Name,
						validateTarget: consumableData.ValidateTarget,
					})
					if err != nil {
						player.send(err.Error())
						return true
					}

					playerMob := gamestate.world.Mobs.Get(player.mobHandle)
					playerMob.SetModeUseItem(gamestate.world, item.Id, target)
				}

				case world.ITEM_KIND_SPELL_SCROLL: {
					// Any class can use a scroll, so there are no skill, prepared spell, or mana checks
					spell := item.Data.(world.ItemDataSpellScroll).Spell

					// But the spell still has a level requirement
					if player.character.Level < spell.RequiredLevel {
						player.send(fmt.Sprintf("You must be level %d to use <g>%s</g>.", spell.RequiredLevel, item.Name))
						return true
					}

					// Find target. The spell decides what can be targeted
					target, err := findTarget(gamestate, player, FindTargetParams {
						targetType: spell.TargetType,
						userSpecifiedTarget: userSpecifiedTarget,
						targetWords: targetWords,
						verb: "cast",
						noun: "spell",
						name: spell.Name,
						validateTarget: spell.ValidateTarget,
					})
					if err != nil {
						player.send(err.Error())
						return true
					}

					playerMob := gamestate.world.Mobs.Get(player.mobHandle)
					playerMob.SetModeUseItem(gamestate.world, item.Id, target)
				}

				case world.ITEM_KIND_SPELLBOOK: {
					spellbookData := item.Data.(world.ItemDataSpellbook)

					// Check skill
					if !player.character.Skills().Has(spellbookData.Spell.RequiredSkill) {
						player.send(fmt.Sprintf("You need the %s skill to learn that spell.", spellbookData.Spell.RequiredSkill.String()))
						return true
					}

					// Check level
					if player.character.Level < spellbookData.Spell.RequiredLevel {
						player.send(fmt.Sprintf("You must be level %d to learn <g>%s</g>.", spellbookData.Spell.RequiredLevel, spellbookData.Spell.Name))
						return true
					}

					// Check for already-known spell
					if player.character.HasKnownSpell(spellbookData.Spell) {
						player.send(fmt.Sprintf("You already know the spell <g>%s</g>.", spellbookData.Spell.Name))
						return true
					}

					// Check that they are in a safe zone
					room := &gamestate.world.Rooms[player.character.Room]
					if !room.IsSafeZone() {
						player.send("You must be in a safe zone to learn spells.")
						return true
					}

					player.character.SpellsKnown = append(player.character.SpellsKnown, spellbookData.Spell)
					player.character.Inventory.RemoveItem(gamestate.world, index)
					player.send(fmt.Sprintf("You learned <g>%s</g>!", spellbookData.Spell.Name))
					return true
				}

				default: {
					player.send(fmt.Sprintf("You can't use <g>%s</g>.", item.Name))
				}
			}

			return true
		},
	},
}
