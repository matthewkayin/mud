package game

import (
	"mud/world"
	"fmt"
	"strings"
)

const SUBMENU_GIVE_DURATION uint32 = 60 / world.WORLD_SECONDS_PER_UPDATE

type SubmenuGiveParams struct {
	giverName string
	giverHandle world.MobHandle
	item world.ItemId
	amount int32
}

type SubmenuGive struct {
	params SubmenuGiveParams
	expirationTime uint32
}

func newSubmenuGive(gamestate *GameState, params SubmenuGiveParams) *SubmenuGive {
	submenu := &SubmenuGive {
		params: params,
		expirationTime: gamestate.world.Tick + SUBMENU_GIVE_DURATION,
	}

	return submenu
}

func (submenu *SubmenuGive) handleCommand(gamestate *GameState, player *Player, input string) bool {
	// Handle "yes"
	if strings.EqualFold(input, "yes") {
		// Check that the giver still exists
		giverMob, exists := submenu.getGiverMob(gamestate, player)
		if !exists {
			player.submenu = nil
			return true
		}

		// Check that giver has the item
		index, exists := giverMob.Character.Inventory.FindItemById(submenu.params.item)
		if !exists || giverMob.Character.Inventory.Items[index].Amount < submenu.params.amount {
			player.send(fmt.Sprintf("You could not accept the gift because <y>%s</y> no longer has it.", submenu.params.giverName))
			player.submenu = nil
			return true
		}

		// Check that the receiver has space for the item
		sizeDelta := giverMob.Character.Inventory.Items[index].UnitSize() * submenu.params.amount
		if !player.character.Inventory.HasSpaceFor(sizeDelta, world.INVENTORY_CAPACITY_PLAYER) {
			player.send("You could not accept the gift because you don't have enough space in your inventory.")
			gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("<y>%s</y> could not accept your gift because they don't have enough space in their inventory.", player.character.Name))
			player.submenu = nil
			return true
		}

		// Give the player the gift
		item := giverMob.Character.Inventory.RemoveItems(gamestate.world, index, submenu.params.amount)
		player.character.Inventory.AddItem(item)
		player.isInventoryDirty = true
		gamestate.markPlayerInventoryDirty(giverMob.Character.PlayerKey)
		player.send(fmt.Sprintf("You received <g>%s</g>.", item.NameWithAmount()))
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("<y>%s</y> accepted your gift.", player.character.Name))
		player.submenu = nil

		return true
	}

	// Handle "no"
	if strings.EqualFold(input, "no") {
		// Check that the giver still exists
		giverMob, exists := submenu.getGiverMob(gamestate, player)
		if !exists {
			player.submenu = nil
			return true
		}

		player.send(fmt.Sprintf("You rejected <y>%s's</y> gift.", submenu.params.giverName))
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("<y>%s</y> rejected your gift.", player.character.Name))
		player.submenu = nil

		return true
	}

	return false
}

func (submenu *SubmenuGive) update(gamestate *GameState, player *Player) {
	// Check that the giver still exists
	giverMob, exists := submenu.getGiverMob(gamestate, player)
	if !exists {
		player.submenu = nil
		return
	}

	// Check the expiration time
	if gamestate.world.Tick >= submenu.expirationTime {
		player.send(fmt.Sprintf("Your gift from <y>%s</y> timed out.", submenu.params.giverName))
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("Your gift to <y>%s</y> timed out.", player.character.Name))
		player.submenu = nil
		return
	}

	// Check player in combat
	playerMob := gamestate.world.Mobs.Get(player.mobHandle)
	if playerMob.IsInCombat(gamestate.world) {
		player.send(fmt.Sprintf("Your gift from <y>%s</y> was cancelled because you are in combat.", submenu.params.giverName))
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("Your gift to <y>%s</y> was cancelled because they are in combat.", player.character.Name))
		player.submenu = nil
		return
	}
}

func (submenu *SubmenuGive) getGiverMob(gamestate *GameState, player *Player) (*world.Mob, bool) {
	giverMob, exists := gamestate.world.Mobs.GetIfExists(submenu.params.giverHandle)
	if !exists {
		player.send(fmt.Sprintf("Your gift from <y>%s</y> was cancelled because they are no longer here.", submenu.params.giverName))
		return nil, false
	}

	if giverMob.Room != player.character.Room {
		player.send(fmt.Sprintf("Your gift from <y>%s</y> was cancelled because they are no longer here.", submenu.params.giverName))
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("Your gift to <y>%s</y> was cancelled because they are no longer here.", player.character.Name))
		return nil, false
	}

	if giverMob.IsInCombat(gamestate.world) {
		player.send(fmt.Sprintf("Your gift from <y>%s</y> was cancelled because they are in combat.", submenu.params.giverName))
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("Your gift to <y>%s</y> was cancelled because you are in combat.", player.character.Name))
		return nil, false
	}

	return giverMob, true
}

func (submenu *SubmenuGive) onLogout(gamestate *GameState, player *Player) {
	giverMob, exists := gamestate.world.Mobs.GetIfExists(submenu.params.giverHandle)
	if exists {
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("Your gift to <y>%s</y> was cancelled because they logged out.", player.character.Name))
	}
}

func (submenu *SubmenuGive) onDeath(gamestate *GameState, player *Player) {
	giverMob, exists := gamestate.world.Mobs.GetIfExists(submenu.params.giverHandle)
	if exists {
		gamestate.messagePlayer(giverMob.Character.PlayerKey, fmt.Sprintf("Your gift to <y>%s</y> was cancelled because they died.", player.character.Name))
	}
}
