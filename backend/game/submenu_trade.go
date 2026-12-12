package game

import (
	"fmt"
	"mud/util"
	"mud/world"
	"strings"
	"slices"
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
	offer map[world.ItemId]int32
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
			player.send(fmt.Sprintf("Your offer: %s", trader.getOfferString(player)))
			player.send(fmt.Sprintf("Their offer: %s", counterparty.getOfferString(counterpartyPlayer)))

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
			itemId, amount, err := trader.fuzzyFindInventoryItem(player, itemWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			// If offer[itemId] doesn't yet exist, then this statement will behave the same as offer[itemId] = amount
			trader.offer[itemId] += amount

			// player.send(fmt.Sprintf("You offered <g>%s</g>.", ))

			return true
		}

		if strings.EqualFold(args[0], "withdraw") {
			trader := submenu.session.getTrader(player)

			itemWords := args[1:]
			itemId, amount, err := trader.fuzzyFindOfferedItem(player, itemWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			trader.offer[itemId] -= amount
			if trader.offer[itemId] == 0 {
				delete(trader.offer, itemId)
			}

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
		player.send(fmt.Sprintf("<y>%s's</y> trade request expired.", counterparty.name))
		counterpartyPlayer.send("Your trade request expired.")
		submenu.endTrade(gamestate)
		return nil, nil, false
	}

	// Validate both party's offers
	offersWereInvalid :=
		!submenu.session.traderA.validateOffer(gamestate) ||
		!submenu.session.traderB.validateOffer(gamestate)
	if offersWereInvalid {
		submenu.session.traderA.lockedIn = false
		submenu.session.traderB.lockedIn = false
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
	if playerA.submenu != nil {
		playerA.send(fmt.Sprintf("You cannot start trading with <y>%s</y> because you are busy with another request.", playerB.character.Name))
		return
	}

	if playerB.submenu != nil {
		playerA.send(fmt.Sprintf("You cannot start trading with <y>%s</y> because they are busy with another request.", playerB.character.Name))
		return
	}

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

	playerA.send(fmt.Sprintf("You sent a trade request to <y>%s</y>. If you want to cancel this request, type 'cancel'.", playerB.character.Name))
	playerB.send(fmt.Sprintf("<y>%s</y> is requesting to trade. Type 'accept' or 'reject' to respond.", playerA.character.Name))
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

// TRADER

func newTrader(player *Player) Trader {
	return Trader {
		name: player.character.Name,
		handle: player.mobHandle,
		offer: make(map[world.ItemId]int32),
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

// Reconciles the offer against the players inventory, returns false if the offer did not match the inventory
func (trader *Trader) validateOffer(gamestate *GameState) bool {
	player, _, exists := trader.getPlayer(gamestate)
	if !exists {
		return false
	}

	offerIsValid := true
	for itemId, amount := range trader.offer {
		index, exists := player.character.Inventory.FindItemById(itemId)
		if !exists {
			delete(trader.offer, itemId)
			offerIsValid = false
		}

		item := &player.character.Inventory.Items[index]
		if item.Amount < amount {
			trader.offer[itemId] = amount
			offerIsValid = false
		}
	}

	return offerIsValid
}

// Converts the offer mapping into an inventory object
func (trader *Trader) getOfferInventory(player *Player) world.Inventory {
	inventory := world.NewInventory()

	for itemId, _ := range trader.offer {
		// We can assume the items exist because we always validate on update and at the start of handleCommand
		index, _ := player.character.Inventory.FindItemById(itemId)
		item := player.character.Inventory.Items[index]
		inventory.Items = append(inventory.Items, item)
	}

	return inventory
}

func (trader *Trader) getOfferString(player *Player) string {
	// Return nothing if the offer is empty
	if len(trader.offer) == 0 {
		return "Nothing"
	}

	// Get a player handle
	offerInventory := trader.getOfferInventory(player)
	itemNames := make([]string, 0, len(offerInventory.Items))
	for index := range len(offerInventory.Items) {
		item := &offerInventory.Items[index]
		itemNames = append(itemNames, fmt.Sprintf("<g>%s</g>", item.NameWithAmount()))
	}

	return util.CombineNames(itemNames)
}

func (trader *Trader) fuzzyFindInventoryItem(player *Player, itemWords []string) (world.ItemId, int32, error) {
	// Parse amount
	amount, itemWords := parseItemAmount(itemWords)
	if len(itemWords) == 0 {
		return 0, 0, fmt.Errorf("You must specify an item to offer.")
	}

	// Make a copy of the players inventory
	inventory := world.Inventory {
		Items: slices.Clone(player.character.Inventory.Items),
	}

	// Remove all already offered items from that inventory
	for itemId, offeredAmount := range trader.offer {
		// We can assume the item exists because their offer is validated on update and on handleCommand
		index, _ := inventory.FindItemById(itemId)
		item := &inventory.Items[index]
		item.Amount -= offeredAmount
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
			return 0, 0, fmt.Errorf("You have already offered <g>%s</g>.", item.NameWithAmount())
		}
	}
	if result != FUZZY_RESULT_OK {
		return 0, 0, fmt.Errorf("%s", fuzzyFindInventoryItemResultString(result, "your inventory", itemWords))
	}
	item := &inventory.Items[itemIndex]

	// Prevent user from transfering multiple of a non-stacking item
	if amount != 1 && !item.CanStack() {
		return 0, 0, fmt.Errorf("You can only offer 1 <g>%s</g> at once.", item.NameWithCondition())
	}

	// Handle "all" amount
	if amount == INVENTORY_TRANSFER_AMOUNT_ALL {
		amount = item.Amount
	}

	// Return found item
	return item.Id, item.Amount, nil
}

func (trader *Trader) fuzzyFindOfferedItem(player *Player, itemWords []string) (world.ItemId, int32, error) {
	// Parse amount
	amount, itemWords := parseItemAmount(itemWords)
	if len(itemWords) == 0 {
		return 0, 0, fmt.Errorf("You must specify an item to offer.")
	}

	// Get offer inventory
	offerInventory := trader.getOfferInventory(player)

	// Find item
	index, result := fuzzyFindInventoryItem(&offerInventory, itemWords)
	if result != FUZZY_RESULT_OK {
		return 0, 0, fmt.Errorf("%s", fuzzyFindInventoryItemResultString(result, "your offer", itemWords))
	}
	item := &offerInventory.Items[index]

	// Prevent user from transfering multiple of a non-stacking item
	if amount != 1 && !item.CanStack() {
		return 0, 0, fmt.Errorf("You can only offer 1 <g>%s</g> at once.", item.NameWithCondition())
	}

	// Handle "all" amount
	if amount == INVENTORY_TRANSFER_AMOUNT_ALL {
		amount = item.Amount
	}

	// Return found item
	return item.Id, item.Amount, nil
}
