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
	// The equipment last sent to the client, so it is only sent again when it changes. Nil when none has been sent
	lastSentEquipment []SocketEquipmentSlot
	// The character sheet last sent to the client, so it is only sent again when it changes
	lastSentCharacterSheet *SocketCharacterSheet
	// The spells last sent to the client, so they are only sent again when they change
	lastSentSpells *SocketSpells
	// The known recipe names last sent to the client, so they are only sent again when they change. Nil when none have been sent
	lastSentRecipes []string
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
				heartbeat.Inventory = getSocketInventory(player.character)
				player.isInventoryDirty = false
			}
			// Weapon damage changes with the character's stats as well as their gear, so compare against what was last sent instead of using a dirty flag
			equipment := getSocketEquipment(player.character)
			if player.lastSentEquipment == nil || !isSocketEquipmentEqual(equipment, player.lastSentEquipment) {
				heartbeat.Equipment = equipment
				player.lastSentEquipment = equipment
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
			// Nil-checked separately, since slices.Equal treats nil and an empty list as equal
			recipes := getSocketRecipes(player.character)
			if player.lastSentRecipes == nil || !slices.Equal(recipes, player.lastSentRecipes) {
				heartbeat.Recipes = &recipes
				player.lastSentRecipes = recipes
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

	skills := character.Skills().ToStringArray()
	if skills == nil {
		skills = []string{}
	}

	job := ""
	if character.Job != nil {
		job = character.Job.Name
	}

	return SocketCharacterSheet {
		Name: character.Name,
		Race: character.Race.Name,
		Class: character.Class.Name,
		Job: job,
		Level: character.Level,
		Experience: character.ExpTowardNextLevel(),
		ExperienceToNextLevel: world.ExpToNextLevel(character.Level),
		Attributes: attributes,
		Stats: stats,
		Skills: skills,
	}
}

func isCharacterSheetEqual(sheet *SocketCharacterSheet, other *SocketCharacterSheet) bool {
	return sheet.Name == other.Name &&
		sheet.Race == other.Race &&
		sheet.Class == other.Class &&
		sheet.Job == other.Job &&
		sheet.Level == other.Level &&
		sheet.Experience == other.Experience &&
		sheet.ExperienceToNextLevel == other.ExperienceToNextLevel &&
		slices.Equal(sheet.Attributes, other.Attributes) &&
		slices.Equal(sheet.Stats, other.Stats) &&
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

// The names of the player's known recipes, in list order, for the client's recipes view
// Never nil, so that a character with no recipes is sent [] rather than null
func getSocketRecipes(character *world.Character) []string {
	recipes := make([]string, 0, len(character.RecipesKnown))
	for _, recipe := range character.RecipesKnown {
		recipes = append(recipes, recipe.Name)
	}

	return recipes
}

// One entry per equipment slot, for the client's equipment view
// A two-handed weapon is shown once, in a "Both Hands" main hand slot, and the off hand entry is left blank
// The unarmed attack, when the character makes one, is shown on the first empty hand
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

		equipmentSlot := SocketEquipmentSlot {
			Slot: slotName,
			Name: "",
			Weapon: nil,
			Stats: []string{},
			Infusions: []SocketEquipmentInfusion{},
		}
		if item != nil {
			equipmentSlot.Name = item.NameWithCondition()
			equipmentSlot.Stats = item.BaseStatBonuses()
			equipmentSlot.Infusions = getSocketEquipmentInfusions(item)
		}
		slots = append(slots, equipmentSlot)
	}

	for _, weapon := range character.GetWeapons() {
		socketWeapon := &SocketEquipmentWeapon {
			Damage: weapon.Damage,
			Penetration: weapon.Penetration,
			CriticalModifier: world.CriticalModifierString(weapon.CriticalMultiplier),
		}

		if weapon.HasWeaponSlot {
			slots[weapon.WeaponSlot].Weapon = socketWeapon
			continue
		}

		// The unarmed attack goes on the first empty hand
		for _, handSlot := range []world.EquipmentSlot { world.EQUIPMENT_SLOT_MAIN_HAND, world.EQUIPMENT_SLOT_OFF_HAND } {
			if slots[handSlot].Name == "" && slots[handSlot].Slot != "" {
				slots[handSlot].Weapon = socketWeapon
				break
			}
		}
	}

	return slots
}

// The item's infusions in slot order, for the client's equipment view
func getSocketEquipmentInfusions(item *world.Item) []SocketEquipmentInfusion {
	infusions := make([]SocketEquipmentInfusion, 0, world.INFUSION_SLOT_COUNT)
	for index := range world.INFUSION_SLOT_COUNT {
		infusionSlot := world.InfusionSlot(index)
		infusion := item.Infusions[infusionSlot]
		if infusion == nil {
			continue
		}

		var usesRemaining int32 = 0
		if infusionSlot == world.INFUSION_SLOT_TEMPORARY {
			usesRemaining = item.InfusionTemporaryUsesRemaining
		}

		effects := []string{}
		for effectIndex := range len(infusion.Effects) {
			effects = append(effects, infusion.Effects[effectIndex].Description()...)
		}

		infusions = append(infusions, SocketEquipmentInfusion {
			Slot: infusionSlot.DisplayString(),
			Name: infusion.Name,
			UsesRemaining: usesRemaining,
			Effects: effects,
		})
	}

	return infusions
}

func isSocketEquipmentEqual(equipment []SocketEquipmentSlot, other []SocketEquipmentSlot) bool {
	return slices.EqualFunc(equipment, other, func(slot SocketEquipmentSlot, otherSlot SocketEquipmentSlot) bool {
		isWeaponEqual := slot.Weapon == nil && otherSlot.Weapon == nil
		if slot.Weapon != nil && otherSlot.Weapon != nil {
			isWeaponEqual = *slot.Weapon == *otherSlot.Weapon
		}

		return slot.Slot == otherSlot.Slot &&
			slot.Name == otherSlot.Name &&
			isWeaponEqual &&
			slices.Equal(slot.Stats, otherSlot.Stats) &&
			slices.EqualFunc(slot.Infusions, otherSlot.Infusions, func(infusion SocketEquipmentInfusion, otherInfusion SocketEquipmentInfusion) bool {
				return infusion.Slot == otherInfusion.Slot &&
					infusion.Name == otherInfusion.Name &&
					infusion.UsesRemaining == otherInfusion.UsesRemaining &&
					slices.Equal(infusion.Effects, otherInfusion.Effects)
			})
	})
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
	room.DescribeToPlayer(gamestate.world, player.key)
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

	gamestate.worldAnnouncement(fmt.Sprintf("<y>%s</y> has left the world.", player.character.Name))

	if player.submenu != nil {
		player.submenu.onLogout(gamestate, player)
		player.submenu = nil
	}

	room := &gamestate.world.Rooms[player.character.Room]
	room.RemoveOccupant(player.mobHandle)
	gamestate.world.Mobs.Remove(player.mobHandle)
	gamestate.world.SaveCharacter(player.character)
}

func (player *Player) onDeath(gamestate *GameState) {
	gamestate.worldAnnouncement(fmt.Sprintf("<y>%s</y> has died, and death is forever. RIP.", player.character.Name))
	player.send("\n")

	if player.submenu != nil {
		player.submenu.onDeath(gamestate, player)
		player.submenu = nil
	}

	gamestate.world.RemoveCharacter(player.character)
	player.setMenuLogin(gamestate)
}
