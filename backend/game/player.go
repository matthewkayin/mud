package game

import (
	"log"
	"fmt"
	"slices"
	"mud/util"
	"mud/world"
)

type PlayerMenu int
const (
	PLAYER_MENU_LOGIN = iota
)

// How many world updates wimpy waits between flee attempts. Every escape attempt drops the escape chance to 0 and it
// recovers 0.1 per update, so this gap decides each retry's chance: 4 updates (12s) gives 0.4 before stickiness
const WIMPY_FLEE_INTERVAL_TICKS = 4

type Player struct {
	key string
	inbox *chan SocketMessage

	menu *Menu
	submenu Submenu

	character *world.Character
	mobHandle world.MobHandle

	isInteractingWithNpc bool
	interactingNpcHandle world.MobHandle

	isMinimapDirty bool
	isInventoryDirty bool
	// The room mobs last sent to the client, so they are only sent again when they change
	lastSentRoomMobs []SocketRoomMob
	// The character sheet last sent to the client, so it is only sent again when it changes
	lastSentCharacterSheet *SocketCharacterSheet
	// The spells last sent to the client, so they are only sent again when they change
	lastSentSpells *SocketSpells
}

func playerInit(key string, inbox *chan SocketMessage) Player {
	return Player {
		key: key,
		inbox: inbox,
		menu: nil,
		submenu: nil,
		character: nil,
	}
}

func (player *Player) isLoggedIn() bool {
	return player.character != nil
}

func (player *Player) send(message string) {
	*player.inbox <- SocketMessage { Message: &message }
}

func (player *Player) sendHeartbeat(gamestate *GameState) {
	heartbeat := SocketMessage { Message: nil }

	if player.isLoggedIn() {
		playerMob, exists := gamestate.world.Mobs.GetIfExists(player.mobHandle)
		if exists {
			// Sorted, since removing a condition reorders the mob's conditions
			conditionNames := make([]string, 0, len(playerMob.Conditions))
			for _, condition := range playerMob.Conditions {
				conditionNames = append(conditionNames, condition.Type.Name)
			}
			slices.Sort(conditionNames)
			heartbeat.Status = &SocketPlayerStatus {
				Health: playerMob.Health,
				MaxHealth: playerMob.Stat(world.STAT_MAX_HEALTH),
				Mana: playerMob.Mana,
				MaxMana: playerMob.Stat(world.STAT_MAX_MANA),
				PendingAction: playerMob.HasPendingAction,
				Conditions: conditionNames,
				Hidden: playerMob.CheckFlag(world.MOB_FLAG_HIDDEN),
			}
			if player.isMinimapDirty {
				heartbeat.Map = gamestate.GetMinimap(player.character.Room, player.character.RoomsDiscovered)
				player.isMinimapDirty = false
			}
			if player.isInventoryDirty {
				heartbeat.Equipment = getSocketEquipment(player.character)
				heartbeat.Inventory = getSocketInventory(player.character)
				player.isInventoryDirty = false
			}
			// Room mobs change too often for a dirty flag (health, targets, arrivals, and fuzzy numbers when occupants are
			// reordered), so compare against what was last sent instead
			roomMobs := getSocketRoomMobs(gamestate, &gamestate.world.Rooms[player.character.Room], playerMob)
			if !slices.Equal(roomMobs, player.lastSentRoomMobs) {
				heartbeat.RoomMobs = roomMobs
				player.lastSentRoomMobs = roomMobs
			}
			// The sheet changes in world (experience, level ups, equipment), so compare against what was last sent instead of using a dirty flag
			characterSheet := getSocketCharacterSheet(player.character)
			if player.lastSentCharacterSheet == nil || !isCharacterSheetEqual(&characterSheet, player.lastSentCharacterSheet) {
				heartbeat.Sheet = &characterSheet
				player.lastSentCharacterSheet = &characterSheet
			}
			// Spell slots change with the character's stats, so compare against what was last sent instead of using a dirty flag
			spells := getSocketSpells(player.character)
			if player.lastSentSpells == nil || !isSocketSpellsEqual(&spells, player.lastSentSpells) {
				heartbeat.Spells = &spells
				player.lastSentSpells = &spells
			}
		}
	}

	// Send the heartbeat, but if the player's inbox is full, don't send it
	// This prevents a stalled connection from blocking the game loop
	select {
		case *player.inbox <- heartbeat:
		default:
	}
}

// One entry per mob in the room that viewer can see, in room.Occupants order, for the client's mobs table. Uses the
// same occupants as fuzzyFindMob, so that the fuzzy numbers in the labels match what the player can target
func getSocketRoomMobs(gamestate *GameState, room *world.Room, viewer *world.Mob) []SocketRoomMob {
	visibleOccupants := room.VisibleOccupants(gamestate.world, viewer)
	labels := getRoomMobLabels(getOccupantNames(gamestate, visibleOccupants))

	labelsByHandle := make(map[world.MobHandle]string, len(visibleOccupants))
	for index, handle := range visibleOccupants {
		labelsByHandle[handle] = labels[index]
	}

	roomMobs := make([]SocketRoomMob, 0, len(visibleOccupants))
	for index, handle := range visibleOccupants {
		occupant := gamestate.world.Mobs.Get(handle)

		// Only mob targets are shown, and only when the target is in the room and visible to the viewer
		target := ""
		if occupant.Target.Type == world.MOB_TARGET_MOB {
			target = labelsByHandle[occupant.Target.Value.(world.MobHandle)]
		}

		roomMobs = append(roomMobs, SocketRoomMob {
			Name: labels[index],
			Condition: occupant.Condition().String(),
			Target: target,
		})
	}

	return roomMobs
}

// The player's character sheet, for the client's stats view
// Skills is never nil, so that a character with no skills is sent [] rather than null
func getSocketCharacterSheet(character *world.Character) SocketCharacterSheet {
	attributes := make([]SocketSheetValue, 0, world.ATTR_COUNT)
	for index := range world.ATTR_COUNT {
		attributes = append(attributes, SocketSheetValue {
			Name: index.String(),
			Value: character.Attributes.Values[index],
		})
	}

	stats := make([]SocketSheetValue, 0, world.STAT_COUNT)
	for index := range world.STAT_COUNT {
		stats = append(stats, SocketSheetValue {
			Name: index.String(),
			Value: character.Stats.Values[index],
			IsPercentage: index.IsPercentage(),
		})
	}

	characterWeapons := character.GetWeapons()
	weapons := make([]SocketSheetWeapon, 0, len(characterWeapons))
	for _, weapon := range characterWeapons {
		slotName := "Unarmed"
		if weapon.HasWeaponSlot {
			slotName = weapon.WeaponSlot.String()
		}
		if weapon.IsTwoHanded {
			slotName = "Both Hands"
		}
		weapons = append(weapons, SocketSheetWeapon {
			Slot: slotName,
			Name: weapon.ItemName,
			Damage: weapon.Damage,
			Penetration: weapon.Penetration,
			AttacksPerRound: weapon.AttacksPerRound,
		})
	}

	skills := character.Skills.ToStringArray()
	if skills == nil {
		skills = []string{}
	}

	return SocketCharacterSheet {
		Name: character.Name,
		Race: character.Race.Name,
		Class: character.Class.Name,
		Level: character.Level,
		Experience: character.ExpTowardNextLevel(),
		ExperienceToNextLevel: world.ExpToNextLevel(character.Level),
		Attributes: attributes,
		Stats: stats,
		Weapons: weapons,
		Skills: skills,
	}
}

func isCharacterSheetEqual(sheet *SocketCharacterSheet, other *SocketCharacterSheet) bool {
	return sheet.Name == other.Name &&
		sheet.Race == other.Race &&
		sheet.Class == other.Class &&
		sheet.Level == other.Level &&
		sheet.Experience == other.Experience &&
		sheet.ExperienceToNextLevel == other.ExperienceToNextLevel &&
		slices.Equal(sheet.Attributes, other.Attributes) &&
		slices.Equal(sheet.Stats, other.Stats) &&
		slices.Equal(sheet.Weapons, other.Weapons) &&
		slices.Equal(sheet.Skills, other.Skills)
}

// The player's prepared and known spells, in list order, for the client's spells view
func getSocketSpells(character *world.Character) SocketSpells {
	prepared := make([]string, 0, len(character.SpellsPrepared))
	for _, spell := range character.SpellsPrepared {
		prepared = append(prepared, spell.Name)
	}

	known := make([]string, 0, len(character.SpellsKnown))
	for _, spell := range character.SpellsKnown {
		known = append(known, spell.Name)
	}

	return SocketSpells {
		Prepared: prepared,
		Known: known,
		Slots: int32(character.SpellSlots()),
	}
}

func isSocketSpellsEqual(spells *SocketSpells, other *SocketSpells) bool {
	return spells.Slots == other.Slots &&
		slices.Equal(spells.Prepared, other.Prepared) &&
		slices.Equal(spells.Known, other.Known)
}

// One entry per equipment slot, for the client's equipment table
// A two-handed weapon is shown once, in a "Both Hands" main hand slot, and the off hand entry is left blank
func getSocketEquipment(character *world.Character) []SocketEquipmentSlot {
	slots := make([]SocketEquipmentSlot, 0, world.EQUIPMENT_SLOT_COUNT)

	mainHandItem := character.Equipment.Get(world.EQUIPMENT_SLOT_MAIN_HAND)
	isTwoHandedWeaponEquipped := mainHandItem != nil && mainHandItem.IsTwoHandedWeapon()
	for index := range world.EQUIPMENT_SLOT_COUNT {
		slot := world.EquipmentSlot(index)
		item := character.Equipment.Get(slot)

		slotName := slot.String()
		if isTwoHandedWeaponEquipped && slot == world.EQUIPMENT_SLOT_MAIN_HAND {
			slotName = "Both Hands"
		}
		if isTwoHandedWeaponEquipped && slot == world.EQUIPMENT_SLOT_OFF_HAND {
			slotName = ""
			item = nil
		}

		itemName := ""
		if item != nil {
			itemName = item.NameWithCondition()
		}
		slots = append(slots, SocketEquipmentSlot {
			Slot: slotName,
			Name: itemName,
		})
	}

	return slots
}

// The player's inventory, for the client's inventory view
// Items is never nil, so that an empty inventory is sent as [] rather than null
func getSocketInventory(character *world.Character) *SocketInventory {
	items := make([]SocketInventoryItem, 0, len(character.Inventory.Items))
	for index := range len(character.Inventory.Items) {
		item := &character.Inventory.Items[index]
		items = append(items, SocketInventoryItem {
			Name: item.NameWithCondition(),
			Amount: item.Amount,
			Size: item.Size(),
		})
	}

	return &SocketInventory {
		Size: character.Inventory.Size(),
		Capacity: world.INVENTORY_CAPACITY_PLAYER,
		Items: items,
	}
}

func (player *Player) setMenuLogin(gamestate *GameState) {
	player.character = nil
	player.menu = &gamestate.menuLogin
	player.send("You are in the login screen.")
	player.send("Type 'help' to see a list of options.")
}

func (player *Player) setMenuWorld(gamestate *GameState) {
	// Add player character name to the list of logged in character names
	gamestate.playerCharacterNames = append(gamestate.playerCharacterNames, player.character.Name)
	gamestate.playerCharacterKeys = append(gamestate.playerCharacterKeys, player.key)

	// Send a message to the room announcing the player's login
	gamestate.worldAnnouncement(fmt.Sprintf("<y>%s</y> has joined the world.", player.character.Name))

	// Spawn player mob
	gamestate.spawnPlayerMob(player)

	// Enter world menu
	player.menu = &gamestate.menuWorld
	player.send(fmt.Sprintf("You have logged in. Welcome, <y>%s</y>.", player.character.Name))
	room := &gamestate.world.Rooms[player.character.Room]
	player.send(fmt.Sprintf("You are in <y>%s</y>.", room.Name))
	describeRoomToPlayer(gamestate, player, room)
}

// Removes the player from the world and saves their character
func (player *Player) logout(gamestate *GameState) {
	// Remove player character name from the list of logged in character names
	index := slices.Index(gamestate.playerCharacterKeys, player.key)
	if index != -1 {
		gamestate.playerCharacterNames = util.RemoveAtUnordered(gamestate.playerCharacterNames, index)
		gamestate.playerCharacterKeys = util.RemoveAtUnordered(gamestate.playerCharacterKeys, index)
	} else {
		log.Printf("warn: on logout, player key %s not found in playerCharacterKeys.", player.key)
	}

	room := &gamestate.world.Rooms[player.character.Room]
	room.RemoveOccupant(player.mobHandle)
	gamestate.world.Mobs.Remove(player.mobHandle)
	gamestate.worldAnnouncement(fmt.Sprintf("<y>%s</y> has left the world.", player.character.Name))
	gamestate.world.SaveCharacter(player.character)
}

// Called after every world update. If wimpy is triggered, tries to flee through a random exit, then waits
// WIMPY_FLEE_INTERVAL_TICKS updates before trying again. Fleeing goes through handleMove, so it rolls to escape like a
// typed move
func (player *Player) updateWimpy(gamestate *GameState) {
	if !player.isWimpyTriggered(gamestate) {
		if player.isLoggedIn() {
			player.character.WimpyUpdatesUntilFlee = 0
		}
		return
	}

	// Wait out the interval since the last attempt
	if player.character.WimpyUpdatesUntilFlee > 0 {
		player.character.WimpyUpdatesUntilFlee--
	}
	if player.character.WimpyUpdatesUntilFlee > 0 {
		return
	}

	// Collect the exits that exist
	playerMob := gamestate.world.Mobs.Get(player.mobHandle)
	room := &gamestate.world.Rooms[playerMob.Room]
	exits := make([]world.Direction, 0, world.DIRECTION_COUNT)
	for directionIndex := range world.DIRECTION_COUNT {
		direction := world.Direction(directionIndex)
		if room.Exits[direction] == world.ROOM_NONE {
			continue
		}

		exits = append(exits, direction)
	}
	if len(exits) == 0 {
		player.send("You want to flee, but there's nowhere to run!")
		return
	}

	// Flee through a random exit
	direction := exits[gamestate.world.Random.IntN(len(exits))]
	roomBeforeFleeing := playerMob.Room
	player.send(fmt.Sprintf("You panic and flee <p>%s</p>!", direction.String()))
	handleMove(gamestate, player, direction)

	// After a failed escape, wait before trying again. After reaching a new room, the first attempt there is immediate
	playerMob = gamestate.world.Mobs.Get(player.mobHandle)
	if playerMob.Room == roomBeforeFleeing {
		player.character.WimpyUpdatesUntilFlee = WIMPY_FLEE_INTERVAL_TICKS
	} else {
		player.character.WimpyUpdatesUntilFlee = 0
	}
}

// Wimpy triggers when the player is in the world, alive, has wimpy on, has health at or below the cutoff, and is in combat
func (player *Player) isWimpyTriggered(gamestate *GameState) bool {
	if !player.isLoggedIn() {
		return false
	}

	if player.character.Wimpy <= 0 {
		return false
	}

	if player.character.Health <= 0 || player.character.Health > player.character.Wimpy {
		return false
	}

	playerMob := gamestate.world.Mobs.Get(player.mobHandle)
	return playerMob.IsInCombat(gamestate.world)
}

func (player *Player) onDeath(gamestate *GameState) {
	gamestate.worldAnnouncement(fmt.Sprintf("<y>%s</y> has died, and death is forever. RIP.", player.character.Name))
	player.send("\n")
	gamestate.world.RemoveCharacter(player.character)
	player.setMenuLogin(gamestate)
}
