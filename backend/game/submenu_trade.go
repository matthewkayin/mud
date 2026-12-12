package game

import (
	"fmt"
	"mud/util"
	"mud/world"
	"slices"
	"strings"
)

const SUBMENU_TRADE_REQUEST_DURATION uint32 = 60 / world.WORLD_SECONDS_PER_UPDATE

type TradeSessionStatus int
const (
	TRADE_SESSION_STATUS_REQUEST_PENDING TradeSessionStatus = iota
	TRADE_SESSION_STATUS_IN_PROGRESS
)

type Trader struct {
	name string
	handle world.MobHandle
	offer world.Inventory
	lockedIn bool
}

type TradeSession struct {
	status TradeSessionStatus
	requestExpirationTime uint32
	traderA Trader
	traderB Trader
}

type SubmenuTrade struct {
	session *TradeSession
}

// SUBMENU

func (submenu *SubmenuTrade) handleCommand(gamestate *GameState, player *Player, input string) bool {
	// Validate
	counterpartyPlayer, _, isValid := submenu.validate(gamestate, player)
	if !isValid {
		return false
	}

	if submenu.session.status == TRADE_SESSION_STATUS_REQUEST_PENDING && submenu.session.isRequester(player) {
		if strings.EqualFold(input, "cancel") {
			player.send("You cancelled your trade request.")
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> cancelled their trade request.", player.character.Name))
			submenu.endTrade(gamestate)
			return true
		}
	}

	if submenu.session.status == TRADE_SESSION_STATUS_REQUEST_PENDING && submenu.session.isReceiver(player) {
		if strings.EqualFold(input, "accept") {
			player.send(fmt.Sprintf("You accepted <y>%s's</y> trade request.", counterpartyPlayer.character.Name))
			player.send("Type 'help trading' to see a list of commands.")

			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> accepted your trade request.", player.character.Name))
			counterpartyPlayer.send("Type 'help trading' to see a list of commands.")

			submenu.session.status = TRADE_SESSION_STATUS_IN_PROGRESS
			return true
		}

		if strings.EqualFold(input, "reject") {
			player.send(fmt.Sprintf("You rejected <y>%s's</y> trade request.", counterpartyPlayer.character.Name))
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> rejected your trade request.", player.character.Name))
			submenu.endTrade(gamestate)
			return true
		}
	}

	if submenu.session.status == TRADE_SESSION_STATUS_IN_PROGRESS {
		if strings.EqualFold(input, "status") {
			trader := submenu.session.getTrader(player)
			counterparty := submenu.session.getCounterparty(player)

			player.send(fmt.Sprintf("You are trading with <y>%s</y>.", counterpartyPlayer.character.Name))
			player.send(fmt.Sprintf("Your offer: %s", trader.getOfferString()))
			player.send(fmt.Sprintf("Their offer: %s", counterparty.getOfferString()))

			if trader.lockedIn {
				player.send("You have confirmed this trade.")
			}
			if counterparty.lockedIn {
				player.send(fmt.Sprintf("<y>%s</y> has confirmed their trade.", counterparty.name))
			}

			return true
		}

		if strings.EqualFold(input, "cancel") {
			player.send("You cancelled the trade request.")
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> cancelled the trade request.", player.character.Name))
			submenu.endTrade(gamestate)
			return true
		}

		if strings.EqualFold(input, "confirm") {
			trader := submenu.session.getTrader(player)
			counterparty := submenu.session.getCounterparty(player)

			trader.lockedIn = true
			player.send("You confirmed the trade.")
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> confirmed the trade.", player.character.Name))

			if trader.lockedIn && counterparty.lockedIn {
				// Check player inventory size, counting the space their own offer frees up
				if !player.character.Inventory.HasSpaceFor(counterparty.offer.Size() - trader.offer.Size(), world.INVENTORY_CAPACITY_PLAYER) {
					player.send(fmt.Sprintf("The trade could not complete because you don't have enough room in your inventory for <y>%s's</y> offer.", counterparty.name))
					counterpartyPlayer.send(fmt.Sprintf("The trade could not complete because <y>%s</y> doesn't have enough room in their inventory for your offer.", trader.name))
					submenu.session.unlockTraders()
					return true
				}

				// Check counterparty inventory size, counting the space their own offer frees up
				if !counterpartyPlayer.character.Inventory.HasSpaceFor(trader.offer.Size() - counterparty.offer.Size(), world.INVENTORY_CAPACITY_PLAYER) {
					counterpartyPlayer.send(fmt.Sprintf("The trade could not complete because you don't have enough room in your inventory for <y>%s's</y> offer.", trader.name))
					player.send(fmt.Sprintf("The trade could not complete because <y>%s</y> doesn't have enough room in their inventory for your offer.", counterparty.name))
					submenu.session.unlockTraders()
					return true
				}

				// Make the trade
				trader.giveOfferToCounterparty(gamestate, player, counterpartyPlayer)
				counterparty.giveOfferToCounterparty(gamestate, counterpartyPlayer, player)
				submenu.endTrade(gamestate)
			}

			return true
		}

		args := strings.Split(input, " ")
		if len(args) == 0 {
			return false
		}

		if strings.EqualFold(args[0], "offer") {
			trader := submenu.session.getTrader(player)

			itemWords := args[1:]
			item, amount, err := trader.fuzzyFindInventoryItem(player, itemWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			trader.addToOffer(item, amount)
			submenu.session.unlockTraders()

			offeredItem := *item
			offeredItem.Amount = amount
			player.send(fmt.Sprintf("You offered <g>%s</g>.", offeredItem.NameWithAmount()))
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> offered <g>%s</g>.", player.character.Name, offeredItem.NameWithAmount()))

			return true
		}

		if strings.EqualFold(args[0], "withdraw") {
			trader := submenu.session.getTrader(player)

			itemWords := args[1:]
			index, amount, err := trader.fuzzyFindOfferedItem(itemWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			withdrawnItem := trader.offer.Items[index]
			withdrawnItem.Amount = amount

			trader.removeFromOffer(index, amount)
			submenu.session.unlockTraders()

			player.send(fmt.Sprintf("You withdrew <g>%s</g> from your offer.", withdrawnItem.NameWithAmount()))
			counterpartyPlayer.send(fmt.Sprintf("<y>%s</y> withdrew <g>%s</g> from their offer.", player.character.Name, withdrawnItem.NameWithAmount()))

			return true
		}
	}

	return false
}

func (submenu *SubmenuTrade) update(gamestate *GameState, player *Player) {
	submenu.validate(gamestate, player)
}

func (submenu *SubmenuTrade) onLogout(gamestate *GameState, player *Player) {
	counterparty := submenu.session.getCounterparty(player)
	counterpartyPlayer, _, exists := counterparty.getPlayer(gamestate)
	if exists {
		counterpartyPlayer.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they logged out.", player.character.Name))
	}

	submenu.endTrade(gamestate)
}

func (submenu *SubmenuTrade) onDeath(gamestate *GameState, player *Player) {
	counterparty := submenu.session.getCounterparty(player)
	counterpartyPlayer, _, exists := counterparty.getPlayer(gamestate)
	if exists {
		counterpartyPlayer.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they died.", player.character.Name))
	}

	submenu.endTrade(gamestate)
}

func (submenu *SubmenuTrade) validate(gamestate *GameState, player *Player) (*Player, *world.Mob, bool) {
	// Check that counterparty exists
	counterparty := submenu.session.getCounterparty(player)
	counterpartyPlayer, counterpartyMob, exists := counterparty.getPlayer(gamestate)
	if !exists {
		player.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they are no longer here.", counterparty.name))
		submenu.endTrade(gamestate)
		return nil, nil, false
	}

	// Check that player and counterparty are in the same room
	if counterpartyPlayer.character.Room != player.character.Room {
		player.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they are no longer here.", counterparty.name))
		counterpartyPlayer.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they are no longer here.", player.character.Name))
		submenu.endTrade(gamestate)
		return nil, nil, false
	}

	// Check that player is not in combat
	playerMob := gamestate.world.Mobs.Get(player.mobHandle)
	if playerMob.IsInCombat(gamestate.world) {
		player.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because you are in combat.", counterparty.name))
		counterpartyPlayer.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they are in combat.", player.character.Name))
		submenu.endTrade(gamestate)
		return nil, nil, false
	}

	// Check that counterparty is not in combat
	if counterpartyMob.IsInCombat(gamestate.world) {
		player.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because they are in combat.", counterparty.name))
		counterpartyPlayer.send(fmt.Sprintf("Your trade session with <y>%s</y> was cancelled because you are in combat.", player.character.Name))
		submenu.endTrade(gamestate)
		return nil, nil, false
	}

	// Check request expiration
	if submenu.session.isExpired(gamestate) {
		requesterPlayer, receiverPlayer := player, counterpartyPlayer
		if submenu.session.isReceiver(player) {
			requesterPlayer, receiverPlayer = counterpartyPlayer, player
		}
		requesterPlayer.send("Your trade request expired.")
		receiverPlayer.send(fmt.Sprintf("<y>%s's</y> trade request expired.", submenu.session.traderA.name))
		submenu.endTrade(gamestate)
		return nil, nil, false
	}

	// Validate both party's offers
	offersWereInvalid :=
		!submenu.session.traderA.validateOffer(gamestate) ||
		!submenu.session.traderB.validateOffer(gamestate)
	if offersWereInvalid {
		submenu.session.unlockTraders()
		player.send("One or more offered items has been removed from a player's inventory.")
		counterpartyPlayer.send("One or more offered items has been removed from a player's inventory.")
	}

	return counterpartyPlayer, counterpartyMob, true
}

func (submenu *SubmenuTrade) endTrade(gamestate *GameState) {
	playerA, _, exists := submenu.session.traderA.getPlayer(gamestate)
	if exists {
		playerA.submenu = nil
	}

	playerB, _, exists := submenu.session.traderB.getPlayer(gamestate)
	if exists {
		playerB.submenu = nil
	}
}

// SESSION

func initTradeSession(gamestate *GameState, playerA *Player, playerB *Player) {
	session := &TradeSession {
		status: TRADE_SESSION_STATUS_REQUEST_PENDING,
		requestExpirationTime: gamestate.world.Tick + SUBMENU_TRADE_REQUEST_DURATION,
		traderA: newTrader(playerA),
		traderB: newTrader(playerB),
	}

	playerA.submenu = &SubmenuTrade {
		session: session,
	}
	playerB.submenu = &SubmenuTrade {
		session: session,
	}
}

// Returns the trader associated with the passed-in player
func (session *TradeSession) getTrader(player *Player) *Trader {
	if player.mobHandle == session.traderA.handle {
		return &session.traderA
	} else {
		return &session.traderB
	}
}

// Returns the trader that the passed-in player is trading with
func (session *TradeSession) getCounterparty(player *Player) *Trader {
	if player.mobHandle == session.traderA.handle {
		return &session.traderB
	} else {
		return &session.traderA
	}
}

// Returns true if this player is the one who sent the trade request
func (session *TradeSession) isRequester(player *Player) bool {
	return player.mobHandle == session.traderA.handle
}

// Returns true if this player was the receiver of the trade request
func (session *TradeSession) isReceiver(player *Player) bool {
	return player.mobHandle == session.traderB.handle
}

func (session *TradeSession) isExpired(gamestate *GameState) bool {
	return session.status == TRADE_SESSION_STATUS_REQUEST_PENDING &&
		gamestate.world.Tick >= session.requestExpirationTime
}

// Clears both traders' confirmations, used whenever either offer changes
func (session *TradeSession) unlockTraders() {
	session.traderA.lockedIn = false
	session.traderB.lockedIn = false
}

// TRADER

func newTrader(player *Player) Trader {
	return Trader {
		name: player.character.Name,
		handle: player.mobHandle,
		offer: world.NewInventory(),
		lockedIn: false,
	}
}

func (trader *Trader) getPlayer(gamestate *GameState) (*Player, *world.Mob, bool) {
	mob, exists := gamestate.world.Mobs.GetIfExists(trader.handle)
	if !exists {
		return nil, nil, false
	}

	player := gamestate.getPlayerByKey(mob.Character.PlayerKey)
	if player == nil || player.submenu == nil {
		return nil, nil, false
	}

	return player, mob, true
}

// Adds amount of the passed-in inventory item to the offer.
// The offer holds copies of the player's items, matched to them by ItemId, so the
// items are not added with Inventory.AddItem (which stacks by type) and never get a new ItemId.
func (trader *Trader) addToOffer(item *world.Item, amount int32) {
	index, exists := trader.offer.FindItemById(item.Id)
	if exists {
		trader.offer.Items[index].Amount += amount
		return
	}

	offeredItem := *item
	offeredItem.Amount = amount
	trader.offer.Items = append(trader.offer.Items, offeredItem)
}

// Removes amount of the offered item at index from the offer
func (trader *Trader) removeFromOffer(index int, amount int32) {
	trader.offer.Items[index].Amount -= amount
	if trader.offer.Items[index].Amount <= 0 {
		trader.offer.Items = util.RemoveAtUnordered(trader.offer.Items, index)
	}
}

// Reconciles the offer against the players inventory, returns false if the offer did not match the inventory
func (trader *Trader) validateOffer(gamestate *GameState) bool {
	player, _, exists := trader.getPlayer(gamestate)
	if !exists {
		return false
	}

	offerIsValid := true
	// Iterate backwards so that removing an item doesn't skip the next one
	for offerIndex := len(trader.offer.Items) - 1; offerIndex >= 0; offerIndex-- {
		offeredItem := &trader.offer.Items[offerIndex]

		inventoryIndex, exists := player.character.Inventory.FindItemById(offeredItem.Id)
		if !exists {
			trader.offer.Items = util.RemoveAtUnordered(trader.offer.Items, offerIndex)
			offerIsValid = false
			continue
		}

		inventoryItem := &player.character.Inventory.Items[inventoryIndex]
		if inventoryItem.Amount < offeredItem.Amount {
			offeredItem.Amount = inventoryItem.Amount
			offerIsValid = false
		}

		// Keep the copy's condition current so the offer displays correctly
		offeredItem.Durability = inventoryItem.Durability
	}

	return offerIsValid
}

func (trader *Trader) getOfferString() string {
	// Return nothing if the offer is empty
	if len(trader.offer.Items) == 0 {
		return "Nothing"
	}

	itemNames := make([]string, 0, len(trader.offer.Items))
	for index := range len(trader.offer.Items) {
		item := &trader.offer.Items[index]
		itemNames = append(itemNames, fmt.Sprintf("<g>%s</g>", item.NameWithAmount()))
	}

	return util.CombineNames(itemNames)
}

func (trader *Trader) giveOfferToCounterparty(gamestate *GameState, player *Player, counterpartyPlayer *Player) {
	if len(trader.offer.Items) == 0 {
		counterpartyPlayer.send(fmt.Sprintf("You got nothing from <y>%s</y>.", trader.name))
	}

	for offeredIndex := range len(trader.offer.Items) {
		offeredItem := &trader.offer.Items[offeredIndex]
		index, _ := player.character.Inventory.FindItemById(offeredItem.Id)
		item := player.character.Inventory.RemoveItems(gamestate.world, index, offeredItem.Amount)
		counterpartyPlayer.character.Inventory.AddItem(item)
		player.isInventoryDirty = true
		counterpartyPlayer.isInventoryDirty = true
		counterpartyPlayer.send(fmt.Sprintf("You got <g>%s</g> from <y>%s</y>.", item.NameWithAmount(), trader.name))
	}

	counterpartyPlayer.send(fmt.Sprintf("Your trade with <y>%s</y> is complete!", trader.name))
}

// Finds an item in the player's inventory that has not yet been offered.
// Returns the item in the player's inventory and the amount to offer.
func (trader *Trader) fuzzyFindInventoryItem(player *Player, itemWords []string) (*world.Item, int32, error) {
	// Parse amount
	amount, itemWords := parseItemAmount(itemWords)
	if len(itemWords) == 0 {
		return nil, 0, fmt.Errorf("You must specify an item to offer.")
	}
	if amount == 0 || amount < INVENTORY_TRANSFER_AMOUNT_ALL {
		return nil, 0, fmt.Errorf("You must offer at least 1 item.")
	}

	// Make a copy of the players inventory
	inventory := world.Inventory {
		Items: slices.Clone(player.character.Inventory.Items),
	}

	// Remove all already offered items from that inventory
	for offerIndex := range len(trader.offer.Items) {
		offeredItem := &trader.offer.Items[offerIndex]

		// We can assume the item exists because their offer is validated on update and on handleCommand
		index, _ := inventory.FindItemById(offeredItem.Id)
		item := &inventory.Items[index]
		item.Amount -= offeredItem.Amount
		if item.Amount <= 0 {
			inventory.Items = util.RemoveAtUnordered(inventory.Items, index)
		}
	}

	// Find item
	itemIndex, result := fuzzyFindInventoryItem(&inventory, itemWords)
	if result == FUZZY_RESULT_NOT_FOUND {
		// Check to see if they have already offered the item
		index, result := fuzzyFindInventoryItem(&player.character.Inventory, itemWords)
		if result == FUZZY_RESULT_OK {
			item := &player.character.Inventory.Items[index]
			return nil, 0, fmt.Errorf("You have already offered <g>%s</g>.", item.NameWithAmount())
		}
	}
	if result != FUZZY_RESULT_OK {
		return nil, 0, fmt.Errorf("%s", fuzzyFindInventoryItemResultString(result, "your inventory", itemWords))
	}
	remainingItem := &inventory.Items[itemIndex]

	// Prevent user from transfering multiple of a non-stacking item
	if amount != 1 && !remainingItem.CanStack() {
		return nil, 0, fmt.Errorf("You can only offer 1 <g>%s</g> at once.", remainingItem.NameWithCondition())
	}

	// Handle "all" amount
	if amount == INVENTORY_TRANSFER_AMOUNT_ALL {
		amount = remainingItem.Amount
	}

	// Limit the offer to what the player has not yet offered
	if amount > remainingItem.Amount {
		return nil, 0, fmt.Errorf("You only have <g>%s</g> left to offer.", remainingItem.NameWithAmount())
	}

	// Return the item from the player's real inventory
	index, _ := player.character.Inventory.FindItemById(remainingItem.Id)
	return &player.character.Inventory.Items[index], amount, nil
}

// Finds an item in the offer. Returns its index in the offer and the amount to withdraw.
func (trader *Trader) fuzzyFindOfferedItem(itemWords []string) (int, int32, error) {
	// Parse amount
	amount, itemWords := parseItemAmount(itemWords)
	if len(itemWords) == 0 {
		return 0, 0, fmt.Errorf("You must specify an item to withdraw.")
	}
	if amount == 0 || amount < INVENTORY_TRANSFER_AMOUNT_ALL {
		return 0, 0, fmt.Errorf("You must withdraw at least 1 item.")
	}

	// Find item
	index, result := fuzzyFindInventoryItem(&trader.offer, itemWords)
	if result != FUZZY_RESULT_OK {
		return 0, 0, fmt.Errorf("%s", fuzzyFindInventoryItemResultString(result, "your offer", itemWords))
	}
	item := &trader.offer.Items[index]

	// Prevent user from transfering multiple of a non-stacking item
	if amount != 1 && !item.CanStack() {
		return 0, 0, fmt.Errorf("You can only withdraw 1 <g>%s</g> at once.", item.NameWithCondition())
	}

	// Handle "all" amount
	if amount == INVENTORY_TRANSFER_AMOUNT_ALL {
		amount = item.Amount
	}

	// Limit the withdrawal to what was offered
	if amount > item.Amount {
		return 0, 0, fmt.Errorf("You only offered <g>%s</g>.", item.NameWithAmount())
	}

	return index, amount, nil
}
