package game

import (
	"fmt"
	"log"
	"strings"
	"mud/util"
	"mud/world"
	"mud/bitset"
	"github.com/mmcdole/lunar"
)

type FindTargetParams struct {
	targetType world.TargetType
	userSpecifiedTarget bool
	targetWords []string
	verb string
	name string
	noun string
	validateTarget *lua.Function
}

var MenuWorld Menu

var MENU_WORLD_PARAMS = MenuNewParams {
	entries: util.MergeMaps(
		MENU_WORLD_ENTRIES_GENERAL,
		MENU_WORLD_ENTRIES_COMBAT,
		MENU_WORLD_ENTRIES_SOCIAL,
		MENU_WORLD_ENTRIES_NPCS,
		MENU_WORLD_ENTRIES_LOOK,
		MENU_WORLD_ENTRIES_ITEM,
		MENU_WORLD_ENTRIES_EQUIP,
		MENU_WORLD_ENTRIES_SPELLS,
		makeMoveEntries(),
	),
	topics: util.MergeMaps(
		MENU_WORLD_TOPICS_GENERAL,
		MENU_WORLD_TOPICS_SOCIAL,
		MENU_WORLD_TOPICS_ITEM,
		MENU_WORLD_TOPICS_SPELLS,
	),
	interceptCommand: menuWorldInterceptCommand,
}

var MENU_WORLD_TOPICS_GENERAL = map[string]MenuHelpTopic {
	// The client handles the view command itself, so the server only describes it
	"view": {
		categories: []string { "general" },
		lines: []string {
			"=== View Panel ===",
			"The panel at the bottom right of the screen is the view panel.",
			"Type 'view <mode>' to change what it shows. The modes are:",
			"  help      - explains the view panel",
			"  chat      - a history of chat messages",
			"  inventory - the items you have equipped and are carrying",
			"  mobs      - the mobs in your room, their condition and who they are targeting",
			"  stats     - your character sheet",
			"  spells    - your prepared and known spells",
			"'view equipment' also shows the inventory.",
		},
	},
	"escape": {
		categories: []string { "combat", "exploration" },
		lines: []string {
			"=== Escaping Combat ===",
			"If you attempt to leave a room while in combat, monsters can attempt to stop you. If you attempt and fail to escape repeatedly, you will have a 0% chance to escape until you wait and try again.",
		},
	},
}

var MENU_WORLD_ENTRIES_GENERAL = map[string]MenuEntry {
	"pray": {
		usage: "pray",
		description: "Pray to the gods. If a shrine is in the room, praying will restore your MP and cleanse you of all conditions.",
		categories: []string { "general" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			if playerMob.IsInCombat(gamestate.world) {
				player.send("You're in combat! You pray to the gods for your life.")
				return true
			}

			room := &gamestate.world.Rooms[player.character.Room]
			if !room.HasShrine() {
				player.send("There is no shrine here, but you take a moment to pray to the gods anyways.")
				return true
			}

			player.send("You pray at the shrine and feel the grace of the gods restore your soul.")
			playerMob.Mana = playerMob.Stat(world.STAT_MAX_MANA)
			playerMob.RemoveAllConditions(gamestate.world)
			return true
		},
	},

	"logout": {
		usage: "logout",
		description: "Logout of the world",
		categories: []string { "general" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			player.logout(gamestate)
			player.setMenuLogin(gamestate)
			return true
		},
	},
}

func menuWorldInterceptCommand(gamestate *GameState, player *Player, verb string, args []string) bool {
	room := &gamestate.world.Rooms[player.character.Room]
	interactFunction, exists := room.Interactions[verb]
	if !exists {
		return false
	}

	playerLuaHandle, ok := gamestate.world.GetMobLuaHandle(player.mobHandle)
	if !ok {
		player.send("Something went wrong. Try again?")
		return true
	}

	arg := strings.ToLower(strings.Join(args, " "))

	gamestate.world.ScriptCall(interactFunction.Value(), verb, room.State, playerLuaHandle, lua.String(arg))
	return true
}

func makeMoveEntries() map[string]MenuEntry {
	entries := make(map[string]MenuEntry)

	for directionIndex := range world.DIRECTION_COUNT {
		direction := world.Direction(directionIndex)
		entries[direction.String()] = MenuEntry {
			usage: direction.String(),
			description: fmt.Sprintf("Walk to the %s", direction.String()),
			synonyms: []string { direction.String()[:1] },
			categories: []string { "exploration" },
			handler: func (gamestate *GameState, player *Player, args []string) bool {
				if len(args) != 0 {
					return false
				}

				handleMove(gamestate, player, direction)
				return true
			},
		}
	}

	return entries
}

func handleMove(gamestate *GameState, player *Player, direction world.Direction) {
	// Get the player mob and room
	playerMob := gamestate.world.Mobs.Get(player.mobHandle)
	playerRoom := &gamestate.world.Rooms[playerMob.Room]

	// Check if there is an exit in this direction
	newRoomIndex := playerRoom.Exits[direction]
	if newRoomIndex == world.ROOM_NONE {
		player.send("There is no exit in that direction.")
		return
	}

	// If in combat, roll to escape. A failed escape leaves the player in the room, with any action they started still going
	if playerMob.IsInCombat(gamestate.world) {
		escaped, blocker := playerMob.RollEscape(gamestate.world)
		if !escaped {
			message := fmt.Sprintf("<y>%s</y> tried to escape, but couldn't get away.", playerMob.Name)
			if blocker != nil {
				message = fmt.Sprintf("<y>%s</y> tried to escape, but <y>%s</y> stopped them.", playerMob.Name, blocker.Name)
			} else {
				log.Printf("warn: %s failed to escape, but no enemy was found in the room.", playerMob.Name)
			}
			gamestate.world.MessageRoom(playerMob.Room, message)
			return
		}
	}

	// Move player
	playerMob.Move(gamestate.world, newRoomIndex)

	// Set room as discovered
	bitset.Set(player.character.RoomsDiscovered, newRoomIndex, true)
	player.isMinimapDirty = true

	// Narrate movement
	playerRoom = &gamestate.world.Rooms[playerMob.Room]
	player.send(fmt.Sprintf("You moved into <y>%s</y>.", playerRoom.Name))
	describeRoomToPlayer(gamestate, player, playerRoom)
}

func describeRoomToPlayer(gamestate *GameState, player *Player, room *world.Room) {
	// Description
	player.send(room.Description)

	// Exits
	exitNames := make([]string, 0, world.DIRECTION_COUNT)
	for directionIndex := range world.DIRECTION_COUNT {
		direction := world.Direction(directionIndex)

		if room.Exits[direction] == world.ROOM_NONE {
			continue
		}

		exitNames = append(exitNames, fmt.Sprintf("<p>%s</p>", direction.String()))
	}
	if len(exitNames) == 0 {
		player.send("This room has no exits.")
	} else {
		player.send(fmt.Sprintf("Exits: %s", util.CombineNames(exitNames)))
	}

	// Send the list of chests
	if len(room.Chests) != 0 {
		chestNames := make([]string, 0, len(room.Chests))
		for index := range len(room.Chests) {
			chestNames = append(chestNames, room.Chests[index].Name)
		}

		player.send(fmt.Sprintf("You see %s.", util.CombineNames(chestNames)))
	}

	// Describe the shrine
	if room.HasShrine() {
		player.send(room.ShrineDescription)
	}

	// Send the list of occupants
	if len(room.Occupants) > 1 {
		occupantCount := len(room.Occupants) - 1
		occupantNames := make([]string, 0, occupantCount)

		for _, handle := range room.Occupants {
			// Don't tell the player about themselves
			if handle == player.mobHandle {
				continue
			}

			mob := gamestate.world.Mobs.Get(handle)
			occupantNames = append(occupantNames, fmt.Sprintf("<y>%s</y>", mob.Name))
		}

		if len(occupantNames) != 0 {
			isString := "are"
			if len(occupantNames) == 1 {
				isString = "is"
			}

			player.send(fmt.Sprintf("%s %s here.", util.CombineNames(occupantNames), isString))
		}
	}

	// Tell them if it's a safe zone
	if room.IsSafeZone() {
		player.send("This is a <g>Safe Zone</g>. You will regain HP while you stay here.")
	}
}

func findTarget(gamestate *GameState, player *Player, params FindTargetParams) (world.MobTarget, error) {
	switch params.targetType {
		case world.TARGET_TYPE_NONE: {
			if params.userSpecifiedTarget {
				return world.MobTarget{}, fmt.Errorf("%s is not a single-target %s. You cannot %s it 'on' someone.", params.name, params.noun, params.verb)
			}

			return world.MobTarget {
				Type: world.MOB_TARGET_NONE,
				Value: nil,
			}, nil
		}

		case world.TARGET_TYPE_ALLY, world.TARGET_TYPE_ENEMY: {
			if !params.userSpecifiedTarget {
				return world.MobTarget{}, fmt.Errorf("%s is a single-target %s. You must specify a target.", params.name, params.noun)
			}

			targetHandle, err := fuzzyFindMob(gamestate, player, params.targetWords)
			if err != nil {
				return world.MobTarget{}, err
			}

			targetMob := gamestate.world.Mobs.Get(targetHandle)
			if params.targetType == world.TARGET_TYPE_ALLY && targetMob.IsEvil() {
				return world.MobTarget{}, fmt.Errorf("You can only %s that %s on allies.", params.verb, params.noun)
			}

			if params.targetType == world.TARGET_TYPE_ENEMY && !targetMob.IsEvil() {
				return world.MobTarget{}, fmt.Errorf("You can only %s that %s on enemies.", params.verb, params.noun)
			}

			return world.MobTarget {
				Type: world.MOB_TARGET_MOB,
				Value: targetHandle,
			}, nil
		}

		case world.TARGET_TYPE_ITEM: {
			if !params.userSpecifiedTarget {
				return world.MobTarget{}, fmt.Errorf("%s targets an item. You must specify an item in your inventory, your equipment, or the room to target.", params.name)
			}

			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			room := &gamestate.world.Rooms[player.character.Room]
			itemWords, locationWords, userSpecifiedLocation := splitArgsByItemLocation(room, params.targetWords)
			_, itemTarget, err := fuzzyFindTargetItem(gamestate, player, itemWords, locationWords, userSpecifiedLocation)
			if err != nil {
				return world.MobTarget{}, err
			}

			// Validate item
			target := world.MobTarget {
				Type: world.MOB_TARGET_ITEM,
				Value: itemTarget,
			}
			err = playerMob.ValidateTarget(gamestate.world, world.MobValidateTargetParams {
				Hook: params.validateTarget,
				Target: target,
				Verb: params.verb,
				Name: params.name,
				Noun: params.noun,
			})
			if err != nil {
				return world.MobTarget{}, err
			}

			return target, nil
		}

		case world.TARGET_TYPE_ARGUMENT: {
			if !params.userSpecifiedTarget || len(params.targetWords) == 0 {
				return world.MobTarget{}, fmt.Errorf("You must specify an argument to %s that %s.", params.verb, params.noun)
			}

			// Validate argument
			argument := strings.ToLower(strings.Join(params.targetWords, " "))
			playerMob := gamestate.world.Mobs.Get(player.mobHandle)
			err := playerMob.ValidateTarget(gamestate.world, world.MobValidateTargetParams {
				Hook: params.validateTarget,
				Target: world.MobTarget {
					Type: world.MOB_TARGET_ARGUMENT,
					Value: argument,
				},
				Verb: params.verb,
				Name: params.name,
				Noun: params.noun,
			})
			if err != nil {
				return world.MobTarget{}, err
			}

			return world.MobTarget {
				Type: world.MOB_TARGET_ARGUMENT,
				Value: argument,
			}, nil
		}

		default: {
			log.Printf("warn: target type %d is not handled in findTarget()", params.targetType)
			return world.MobTarget{}, fmt.Errorf("Something strange happened.")
		}
	}
}
