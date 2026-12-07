package game

import (
	"fmt"
	"mud/world"
	"strings"
	"strconv"
)

var MENU_WORLD_TOPICS_NPCS = map[string]MenuHelpTopic {
	"shopping": {
		categories: []string { "npcs" },
		lines: []string {
			"=== Shopping ===",
			"Use the command 'shop with <npc>' to begin shopping with an NPC. Once you have initiated a shopping session, subsequent shopping commands will be forwarded to that NPC. If you leave the room or begin shopping or talking with another NPC, then your shopping session will end.",
			"While shopping, use the commands 'buy <item>' and 'sell <item>' to buy and sell items. Type 'buy list' and 'sell list' to see a list of items available to buy and sell.",
		},
	},
}

var MENU_WORLD_ENTRIES_NPCS = map[string]MenuEntry {
	"talk": {
		usage: "talk [to <npc>] [about <subject>]",
		description: "Talk to an NPC. You can initiate a conversation by typing 'talk to <npc>'. From there you can continue talking to the NPC by typing 'talk about <subject>'. The blue words in NPC dialog indicate subjects of conversation that you can have with that NPC. You can also click a blue word to talk about it.",
		categories: []string { "npcs" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) == 0 {
				return false
			}

			// Split words by 'to'. Without 'to', every word belongs to the 'about' part
			wordsBeforeTo, wordsAfterTo, userSpecifiedTo := splitArgsBy(args, "to")
			if !userSpecifiedTo {
				wordsAfterTo = wordsBeforeTo
				wordsBeforeTo = []string{}
			}
			if len(wordsBeforeTo) != 0 {
				return false
			}

			// Split words by 'about'
			targetWords, subjectWords, userSpecifiedAbout := splitArgsBy(wordsAfterTo, "about")
			if !userSpecifiedTo && !userSpecifiedAbout {
				return false
			}
			if userSpecifiedTo && len(targetWords) == 0 {
				return false
			}
			if userSpecifiedAbout && len(subjectWords) == 0 {
				return false
			}

			// Get NPC mob
			var npcMob *world.Mob
			var npcHandle world.MobHandle
			if userSpecifiedTo {
				// User specified mob, so fuzzy find
				var err error
				npcHandle, err = fuzzyFindMob(gamestate, player, targetWords)
				if err != nil {
					player.send(err.Error())
					return true
				}
				npcMob = gamestate.world.Mobs.Get(npcHandle)

				// Confirm that target is an NPC
				if !npcMob.IsNpc() {
					player.send(fmt.Sprintf("You cannot 'talk' to <y>%s</y> because they are a player. Try using the 'say' or 'tell' command instead.", npcMob.Name))
					return true
				}
			} else {
				// User did not specify mob, so get from existing handle
				var err error
				npcMob, err = playerGetInteractingNpc(gamestate, player, "talking to")
				if err != nil {
					player.send(err.Error())
					return true
				}
				npcHandle = player.interactingNpcHandle
			}

			// Determine subject
			subject := world.NPC_DIALOG_KEY_HAIL
			if userSpecifiedAbout {
				subject = strings.ToLower(strings.Join(subjectWords, " "))
			}

			// Save the player talking state
			player.isInteractingWithNpc = true
			player.interactingNpcHandle = npcHandle

			npcMob.Npc.HandleDialog(gamestate.world, player.mobHandle, player.key, subject)
			return true
		},
	},

	"shop": {
		usage: "shop with <npc>",
		description: "Begin a shopping session with an NPC. You can only shop with NPCs in the same room. To end your shopping session, simply leave the room or shop with another NPC.",
		categories: []string { "npcs" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) < 2 {
				return false
			}

			// Ensure the args start with 'with'
			if !strings.EqualFold(args[0], "with") {
				return false
			}
			targetWords := args[1:]

			// Fuzzy find target
			npcHandle, err := fuzzyFindMob(gamestate, player, targetWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// Ensure target is an NPC
			npcMob := gamestate.world.Mobs.Get(npcHandle)
			if !npcMob.IsNpc() {
				player.send(fmt.Sprintf("You cannot 'shop' with <y>%s</y> because they are a player.", npcMob.Name))
				return true
			}

			// Ensure that target is a merchant
			if !npcMob.IsMerchant() {
				player.send(fmt.Sprintf("<y>%s</y> doesn't have anything to sell.", npcMob.Name))
				return true
			}

			// Check if the player is already interacting with this NPC
			if player.isInteractingWithNpc && player.interactingNpcHandle == npcHandle {
				player.send(fmt.Sprintf("You are already shopping with <y>%s</y>. Type 'help shopping' to learn more about how to shop.", npcMob.Name))
				return true
			}

			// Save the player merchant state
			player.isInteractingWithNpc = true
			player.interactingNpcHandle = npcHandle
			player.send(fmt.Sprintf("You started shopping with <y>%s</y>. Here is a list of their wares:", npcMob.Name))
			printWaresTable(player, fmt.Sprintf("%s's Wares", npcMob.Name), npcMob.Wares())

			return true
		},
	},

	"buy": {
		usage: "buy [amount] <item>",
		description: "Buy an item from a merchant. Specify an amount to buy multiple of the same item. Typing 'buy list' shows you the list of items available to buy.",
		categories: []string { "npcs" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) == 0 {
				return false
			}

			// Get merchant mob
			npcMob, err := playerGetShoppingMerchant(gamestate, player)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// Handle 'list' case
			if len(args) == 1 && strings.EqualFold(args[0], "list") {
				printWaresTable(player, fmt.Sprintf("%s's Wares", npcMob.Name), npcMob.Wares())
				return true
			}

			// Get purchase amount
			buyAmount, err := strconv.Atoi(args[0])
			if err == nil {
				args = args[1:]
			} else {
				buyAmount = 1
			}

			// Check that buy amount is valid
			if buyAmount < 1 {
				player.send("You must specify a positive amount of items to buy.")
				return true
			}

			// Fuzzy find item to buy
			itemType, err := fuzzyFindWare(npcMob.Name, npcMob.Wares(), args)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// Check that player can afford it
			cost := itemType.Price * int32(buyAmount)
			if player.character.Inventory.AmountOf(gamestate.world.ItemGold) < cost {
				player.send(fmt.Sprintf("You don't have enough gold to buy <g>%d %s</g>.", buyAmount, itemType.Name))
				return true
			}

			// Check that player has the inventory space
			if !player.character.Inventory.HasSpaceFor(int32(buyAmount) * itemType.UnitSize(), world.INVENTORY_CAPACITY_PLAYER) {
				player.send(fmt.Sprintf("You don't have enough inventory space for <g>%d %s</g>.", buyAmount, itemType.Name))
				return true
			}

			// Charge player
			goldIndex, _ := player.character.Inventory.FindItemWithType(gamestate.world.ItemGold)
			player.character.Inventory.RemoveItems(gamestate.world, goldIndex, cost)

			// Add item to player's inventory
			if itemType.CanStack() {
				item := gamestate.world.CreateItem(world.CreateItemParams {
					ItemType: itemType,
					Amount: int32(buyAmount),
					// Durability is 0 because stackable items don't have durability
					Durability: 0,
				})
				player.character.Inventory.AddItem(item)
			} else {
				for _ = range buyAmount {
					item := gamestate.world.CreateItem(world.CreateItemParams {
						ItemType: itemType,
						Amount: 1,
						Durability: itemType.MaxDurability(),
					})
					player.character.Inventory.AddItem(item)
				}
			}

			player.send(fmt.Sprintf("You bought <g>%d %s</g> for <y>%d gold</y>.", buyAmount, itemType.Name, cost))

			return true
		},
	},

	"sell": {
		usage: "sell [amount] <item>",
		description: "Sell an item to a merchant. Specify an amount to sell multiple of the same item, but you cannot sell multiple of a non-stacking item (such as a sword) at a time. Typing 'sell list' shows you the list of items available to buy.",
		categories: []string { "npcs" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) == 0 {
				return false
			}

			// Check for merchant mob
			_, err := playerGetShoppingMerchant(gamestate, player)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// Handle 'list' case
			if len(args) == 1 && strings.EqualFold(args[0], "list") {
				printPlayerSellTable(gamestate, player)
				return true
			}

			// Get sell amount
			sellAmount, err := strconv.Atoi(args[0])
			if err == nil {
				args = args[1:]

				// Check that sell amount is valid
				if sellAmount < 1 {
					player.send("You must specify a positive amount of items to sell.")
					return true
				}
			} else if strings.EqualFold(args[0], "all") {
				sellAmount = INVENTORY_TRANSFER_AMOUNT_ALL
				args = args[1:]
			} else {
				sellAmount = 1
			}

			// Fuzzy find item to sell
			index, result := fuzzyFindInventoryItem(&player.character.Inventory, args)
			if result != FUZZY_RESULT_OK {
				player.send(fuzzyFindInventoryItemResultString(result, "your inventory", args))
				return true
			}

			// Get handle to item
			item := &player.character.Inventory.Items[index]

			// Gold is the currency, so it can't be sold
			if item.ItemType == gamestate.world.ItemGold {
				player.send("You cannot sell gold.")
				return true
			}

			// Now that we've found the item, resolve sell amount
			if sellAmount == INVENTORY_TRANSFER_AMOUNT_ALL {
				sellAmount = int(item.Amount)
			}

			// Check that they are not selling multiple of non-stacking item
			if sellAmount != 1 && !item.CanStack() {
				player.send(fmt.Sprintf("You can only sell 1 <g>%s</g> at a time.", item.Name))
				return true
			}

			// Check that they have the amount they are trying to sell
			if item.Amount < int32(sellAmount) {
				player.send(fmt.Sprintf("You only have %d <g>%s</g>.", item.Amount, item.Name))
				return true
			}

			// Read what we need from the item before removing it, since removing it moves another item into its slot
			itemName := item.Name
			goldEarned := itemSellPrice(item) * int32(sellAmount)

			// Remove item from player's inventory
			player.character.Inventory.RemoveItems(gamestate.world, index, int32(sellAmount))

			// Pay player
			gold := gamestate.world.CreateItem(world.CreateItemParams {
				ItemType: gamestate.world.ItemGold,
				Amount: goldEarned,
				Durability: 0,
			})
			player.character.Inventory.AddItem(gold)

			player.send(fmt.Sprintf("You sold <g>%d %s</g> for <y>%d gold</y>.", sellAmount, itemName, goldEarned))

			return true
		},
	},
}

// Gets the NPC the player is talking or shopping with. verbPhrase completes "You are not currently ... anyone", such as
// "talking to" or "shopping with"
func playerGetInteractingNpc(gamestate *GameState, player *Player, verbPhrase string) (*world.Mob, error) {
	if !player.isInteractingWithNpc {
		return nil, fmt.Errorf("You are not currently %s anyone.", verbPhrase)
	}

	npcMob, exists := gamestate.world.Mobs.GetIfExists(player.interactingNpcHandle)
	if !exists || npcMob.Room != player.character.Room {
		return nil, fmt.Errorf("The person you were %s is no longer here.", verbPhrase)
	}

	return npcMob, nil
}

// Gets the merchant the player is shopping with. Talking to an NPC that isn't a merchant ends the shopping session
func playerGetShoppingMerchant(gamestate *GameState, player *Player) (*world.Mob, error) {
	npcMob, err := playerGetInteractingNpc(gamestate, player, "shopping with")
	if err != nil {
		return nil, err
	}

	if !npcMob.IsMerchant() {
		return nil, fmt.Errorf("You are not currently shopping with anyone.")
	}

	return npcMob, nil
}

func printWaresTable(player *Player, title string, wares []*world.ItemType) {
	headers := []string { "Item", "Type", "Price" }
	rows := make([]string, 0, len(headers) * len(wares))
	for _, item := range wares {
		rows = append(rows, item.Name)
		rows = append(rows, item.Kind.String())
		rows = append(rows, fmt.Sprintf("%d Gold", item.Price))
	}

	printTable(player, title, headers, rows)
}

// This could be modified in the future if we want NPCs to have specific sell prices for certain items
func itemSellPrice(item *world.Item) int32 {
	return item.Price / 2
}

func printPlayerSellTable(gamestate *GameState, player *Player) {
	headers := []string { "Item", "Type", "Price" }
	rows := make([]string, 0, len(headers) * len(player.character.Inventory.Items))
	for index := range len(player.character.Inventory.Items) {
		item := &player.character.Inventory.Items[index]
		if item.ItemType == gamestate.world.ItemGold {
			continue
		}
		rows = append(rows, item.Name)
		rows = append(rows, item.Kind.String())
		rows = append(rows, fmt.Sprintf("%d Gold", itemSellPrice(item)))
	}

	printTable(player, "Your Wares", headers, rows)
}
