package game

import (
	"fmt"
	"strings"
)

var MENU_WORLD_TOPICS_TRADE = map[string]MenuHelpTopic{
	"trading": {
		categories: []string{"social", "items"},
		lines: []string{
			"=== Trading ===",
			"The 'trade' command allows you to trade with players in such a way that you swap items with them at the same time.",
			"To begin trading, type 'trade with <player>'. The player must be in the room with you. Typing this command will send them a trade request. The player receiving the trade request must then type either 'accept' or 'reject'. If they 'accept' your request, then the two of you will begin a trade session.",
			"Once you are in a trade session, you get access to the following trading commands:",
			"  'offer [quantity] <item>' - Offers an item from your inventory to be traded. To offer all of a specific item, use 'all' as the quantity (for example, 'offer all potion').",
			"  'withdraw [quantity] <item>' - Withdraws an offered item from the trade. To withdraw all of a specific item, use 'all' as the quantity (for example, 'withdraw all potion').",
			"  'status' - Shows the status of the trade",
			"  'cancel' - Cancels the trade",
			"  'confirm' - Confirms the trade. Trade confirmation is reset whenever either players offer changes. When both players have confirmed the trade, then the trade will complete and you will swap items.",
		},
	},
}

var MENU_WORLD_ENTRIES_TRADE = map[string]MenuEntry{
	"trade": {
		usage:       "trade with <player>",
		description: "Send a trade request to the specified player. For more info, type 'help trading'.",
		categories:  []string{"social", "items"},
		handler: func(gamestate *GameState, player *Player, args []string) bool {
			if len(args) < 2 || !strings.EqualFold(args[0], "with") {
				return false
			}

			// Fuzzy find target
			targetWords := args[1:]
			targetHandle, err := fuzzyFindMob(gamestate, player, targetWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// Check that the target is not the player
			if targetHandle == player.mobHandle {
				player.send("You can't trade with yourself.")
				return true
			}

			// Check that the target is a player
			targetMob := gamestate.world.Mobs.Get(targetHandle)
			if !targetMob.IsPlayer() {
				player.send(fmt.Sprintf("You cannot trade with <y>%s</y> because they are not a player.", targetMob.Name))
				return true
			}

			// Validate that player is free
			if player.submenu != nil {
				player.send(fmt.Sprintf("You cannot start trading with <y>%s</y> because you are busy with another request.", targetMob.Name))
				return true
			}

			// Validate that counterparty is free
			counterpartyPlayer := gamestate.getPlayerByKey(targetMob.Character.PlayerKey)
			if counterpartyPlayer.submenu != nil {
				player.send(fmt.Sprintf("You cannot start trading with <y>%s</y> because they are busy with another request.", targetMob.Name))
				return true
			}

			initTradeSession(gamestate, player, counterpartyPlayer)
			player.send(fmt.Sprintf("You sent a trade request to <y>%s</y>. If you want to cancel this request, type 'cancel'.", targetMob.Name))
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> is requesting to trade. Type 'accept' or 'reject' to respond.", player.character.Name))

			return true
		},
	},
}
