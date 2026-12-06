package game

import (
	"fmt"
	"mud/world"
	"strings"
)

var MENU_WORLD_TOPICS_NPCS = map[string]MenuHelpTopic {
	"shopping": {
		categories: []string { "npcs" },
		lines: []string {
			"=== Shopping ===",
			"Use the command 'shop with <npc>' to begin shopping with an NPC. Once you have initiated a shopping session, subsequent shopping commands will be forwarded to that NPC. If you leave the room or begin shopping with another NPC, then your shopping session will end.",
			"While shopping, use the command 'list' to see a list of the merchant's wares. You can "
			"While shopping, use the commands 'buy <item>' and 'sell <item>' to buy and sell items.",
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

			// Check that we have someone to talk to
			if !player.isTalking && !userSpecifiedTo {
				player.send("You are not currently talking to anyone. Type 'talk to <npc>' to start a conversation.")
				return true
			}

			// Determine talking to handle
			npcHandle := player.talkingToNpcHandle
			if userSpecifiedTo {
				var err error
				npcHandle, err = fuzzyFindMob(gamestate, player, targetWords)
				if err != nil {
					player.send(err.Error())
					return true
				}
			}

			// Get NPC
			npcMob, exists := gamestate.world.Mobs.GetIfExists(npcHandle)
			if !exists || player.character.Room != npcMob.Room {
				player.send("The person you were talking to is no longer here.")
				return true
			}

			// Confirm that the mob is an NPC
			if !npcMob.IsNpc() {
				player.send(fmt.Sprintf("You cannot 'talk' to <y>%s</y> because they are a player. Try using the 'say' or 'tell' command instead.", npcMob.Name))
				return true
			}

			// Determine subject
			subject := world.NPC_DIALOG_KEY_HAIL
			if userSpecifiedAbout {
				subject = strings.ToLower(strings.Join(subjectWords, " "))
			}

			// Save the player talking state
			player.isTalking = true
			player.talkingToNpcHandle = npcHandle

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
			if !npcMob.IsMerchant() {
				player.send(fmt.Sprintf("You cannot shop with <y>%s</y> because they are not a merchant."))
				return true
			}

			return true
		},
	},
}
