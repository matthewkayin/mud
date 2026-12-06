package game

import (
	"fmt"
	"strconv"
	"strings"
	"mud/world"
)

var MENU_WORLD_ENTRIES_COMBAT = map[string]MenuEntry {
	"attack": {
		usage: "attack <target>",
		description: "Attack a target in the room. Once you start attacking, your character will keep attacking until the target is dead or until you type 'stop'.",
		categories: []string { "combat" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) == 0 {
				return false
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
				player.send(fmt.Sprintf("%s is not an enemy.", targetMob.Name))
				return true
			}

			// Check that the player has hands free to attack
			if len(player.character.GetAttacks()) == 0 {
				player.send("You cannot attack. Your hands are full!")
				return true
			}

			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			if playerMob.IsAttacking(targetHandle) {
				player.send(fmt.Sprintf("You are already attacking <y>%s</y>.", targetMob.Name))
				return true
			}

			playerMob.SetModeAttack(gamestate.world, targetHandle)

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

	"wimpy": {
		usage: "wimpy [hp|off]",
		description: "Flee combat automatically when your health is low. 'wimpy <hp>' makes you try to periodically escape your current room while you are in combat and your health is below the specified value.",
		categories: []string { "combat" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) > 1 {
				return false
			}

			// Show the current setting
			if len(args) == 0 {
				if player.character.Wimpy == 0 {
					player.send("You do not automatically flee combat at any health threshold.")
				} else {
					player.send(fmt.Sprintf("You automatically flee combat when you are below %d HP.", player.character.Wimpy))
				}
				return true
			}

			// Check for "off" before parsing, since it isn't a number
			if strings.ToLower(args[0]) == "off" {
				player.character.Wimpy = 0
				player.send("You no longer automatically flee combat.")
				return true
			}

			fleeThreshold, err := strconv.Atoi(args[0])
			if err != nil {
				return false
			}

			if fleeThreshold == 0 {
				player.character.Wimpy = 0
				player.send("You no longer automatically flee combat.")
				return true
			}

			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			maxHealth := playerMob.Stat(world.STAT_MAX_HEALTH)
			if fleeThreshold < 0 || fleeThreshold > int(maxHealth) {
				player.send(fmt.Sprintf("You must specify a number between 0 and your maximum health."))
				return true
			}

			player.character.Wimpy = int32(fleeThreshold)
			player.send(fmt.Sprintf("You will automatically flee when your health is at or below %d HP.", fleeThreshold))
			return true
		},
	},
}
