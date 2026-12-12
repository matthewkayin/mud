package game

import (
	"fmt"
	"log"
	"mud/util"
	"mud/world"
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
			player.send(fmt.Sprintf("Their offer: %s", trader.getOfferString()))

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
			counterpartyPlayer.send(fmt.Sprintf("<y>%</y> confirmed the trade.", player.character.Name))

			if trader.lockedIn && counterparty.lockedIn {

			}
		}

		args := strings.Split(input, " ")
		if len(args) == 0 {
			return false
		}

		if strings.EqualFold(args[0], "offer") {

		}

		if strings.EqualFold(args[0], "withdraw") {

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

func (trader *Trader) getOfferString() string {
	if len(trader.offer.Items) == 0 {
		return "Nothing"
	}

	itemNames := make([]string, 0, len(trader.offer.Items))
	for index := range len(trader.offer.Items) {
		itemNames = append(itemNames, fmt.Sprintf("<g>%s</g>", trader.offer.Items[index].NameWithAmount()))
	}

	return util.CombineNames(itemNames)
}
