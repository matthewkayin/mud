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

			// Check if they are already hidden
			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			if playerMob.CheckFlag(world.MOB_FLAG_HIDDEN) {
				player.send("You are already hidden.")
				return true
			}

			playerMob.Hide(gamestate.world)
			return true
		},
	},

	"taunt": {
		usage: "taunt <target>",
		description: "Taunt an enemy in the room, provoking it into attacking you instead of your allies. Requires the Taunt skill.",
		categories: []string { "combat" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) == 0 {
				return false
			}

			// Check that the player knows how to taunt
			if !player.character.Skills.Has(world.SKILL_TAUNT) {
				player.send("You don't know how to do that.")
				return true
			}

			// Find target
			targetHandle, err := fuzzyFindMob(gamestate, player, args)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// Check that target is enemy
			targetMob := gamestate.world.Mobs.Get(targetHandle)
			if !targetMob.IsEvil() {
				player.send(fmt.Sprintf("<y>%s</y> is not an enemy.", targetMob.Name))
				return true
			}

			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			playerMob.SetModeTaunt(gamestate.world, targetHandle)

			return true
		},
	},

	"stop": {
		usage: "stop",
		description: "Cancel your current action, such as attacking or casting a spell.",
		categories: []string { "combat" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			playerMob.Stop(gamestate.world)

			return true
		},
	},
}
