package game

import (
	"fmt"
	"mud/world"
)

var MENU_WORLD_ENTRIES_STEALTH = map[string]MenuEntry {
	"hide": {
		usage: "hide",
		description: "Attempt to hide in the room. Once you are hidden, you will remain hidden until you take a revealing action (such as attacking or casting a spell). You remain hidden when you move into adjacent rooms, but there is a chance that the enemies in the new room will see you.",
		categories: []string { "combat", "stealth" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) != 0 {
				return false
			}

			// Check if they know how to sneak
			if player.character.Skills.Has(world.SKILL_SNEAK) {
				player.send("You don't know how to do that.")
				return true
			}

			// Check if they are already hidden
			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			if playerMob.CheckFlag(world.MOB_FLAG_HIDDEN) {
				player.send("You are already hidden.")
				return true
			}

			// Try to hide
			hidden := playerMob.Hide(gamestate.world)
			if hidden {
				gamestate.world.MessageRoom(playerMob.Room, fmt.Sprintf("<y>%s</y> tried to hide, but they were detected!", playerMob.Name))
			} else {
				gamestate.world.MessageRoom(playerMob.Room, fmt.Sprintf("<y>%s</y> disappeared into the shadows.", playerMob.Name))
			}

			return true
		},
	},

	"reveal": {
		usage: "reveal",
		description: "If you are hidden, reveals yourself to others in the room.",
		categories: []string { "combat", "stealth" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) != 0 {
				return false
			}

			// Check if they are already hidden
			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			if !playerMob.CheckFlag(world.MOB_FLAG_HIDDEN) {
				player.send("You are not hidden right now.")
				return true
			}

			// Reveal the player
			playerMob.Reveal(gamestate.world)
			return true
		},
	},
}
