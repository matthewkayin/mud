package scenarios

import (
	"testing"
)

// In testdata/trade, the Plaza (the start room) spawns a neutral Training Dummy (1000 HP, 1 damage, so combat never
// ends), and its loot is 100 Gold, an Iron Sword (doesn't stack), two Anvils (size 60 each, so a player's inventory of
// 100 only fits one) and 50 Health Potions (size 1, stack). The Alley (north) is empty.
//
// `trade with <player>` sends a request, which the receiver answers with `accept` or `reject` (or the requester takes
// back with `cancel`). In the session that follows, both players `offer` and `withdraw` items, and the items swap when
// both have typed `confirm`. Any change to an offer clears both confirmations. The session ends when either player
// leaves the room, logs out or is in combat, and offers shrink when the offered items leave the player's inventory.

// REQUEST

func TestTradeRequestAccepted(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("trade with bob")
	alice.expectSaw("You sent a trade request to Bob. If you want to cancel this request, type 'cancel'.")
	bob.expectSaw("Alice is requesting to trade. Type 'accept' or 'reject' to respond.")

	bob.do("accept")
	bob.expectSaw("You accepted Alice's trade request.")
	bob.expectSaw("Type 'help trading' to see a list of commands.")
	alice.expectSaw("Bob accepted your trade request.")
	alice.expectSaw("Type 'help trading' to see a list of commands.")

	alice.do("status")
	alice.expectSaw("You are trading with Bob.")
	alice.expectSaw("Your offer: Nothing")
	alice.expectSaw("Their offer: Nothing")
}

func TestTradeRequestRejected(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("trade with bob")
	bob.do("reject")
	bob.expectSaw("You rejected Alice's trade request.")
	alice.expectSaw("Bob rejected your trade request.")

	// The request is over, so the trade commands are gone for both of them
	bob.do("accept")
	bob.expectSaw("accept is not a legal action.")
	alice.do("cancel")
	alice.expectSaw("cancel is not a legal action.")
}

func TestTradeRequestCancelledByRequester(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("trade with bob")
	alice.do("cancel")
	alice.expectSaw("You cancelled your trade request.")
	bob.expectSaw("Alice cancelled their trade request.")

	bob.do("accept")
	bob.expectSaw("accept is not a legal action.")
}

func TestTradeRequestExpires(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("trade with bob")
	bob.tickUntilSaw("Alice's trade request expired.", 25)
	alice.expectSaw("Your trade request expired.")

	bob.do("accept")
	bob.expectSaw("accept is not a legal action.")
}

func TestTradeOnlyReceiverAnswersRequest(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("trade with bob")

	// The requester can't accept their own request
	alice.do("accept")
	alice.expectSaw("accept is not a legal action.")
	bob.expectNotSaw("accepted")

	// The receiver can't cancel the request, only reject it
	bob.do("cancel")
	bob.expectSaw("cancel is not a legal action.")

	// Neither of them can offer items before the request is accepted
	alice.do("offer gold")
	alice.expectSaw("offer is not a legal action.")
	bob.do("offer potion")
	bob.expectSaw("offer is not a legal action.")

	// The request still stands
	bob.do("accept")
	alice.expectSaw("Bob accepted your trade request.")
}

func TestTradeRefusals(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	refusals := []struct {
		command string
		message string
	}{
		{ "trade with dummy", "You cannot trade with Training Dummy because they are not a player." },
		{ "trade with self", "You can't trade with yourself." },
		{ "trade with alice", "You can't trade with yourself." },
		{ "trade with nobody", "No target in the room matches the name 'nobody'." },
		{ "trade bob", "Usage: trade with <player>" },
		{ "trade", "Usage: trade with <player>" },
	}
	for _, refusal := range refusals {
		alice.do(refusal.command)
		alice.expectSaw(refusal.message)
		alice.expectNotSaw("You sent a trade request")
		bob.expectNotSaw("is requesting to trade")
	}

	// No request is pending
	bob.do("accept")
	bob.expectSaw("accept is not a legal action.")
}

func TestTradeWithBusyPlayer(test *testing.T) {
	game, alice, bob := newTradeGame(test)
	carol := game.connect("carol")
	carol.createCharacter("Carol", "human", "warrior")
	carol.login("Carol")

	alice.do("trade with bob")

	// Bob already has a request
	carol.do("trade with bob")
	carol.expectSaw("You cannot start trading with Bob because they are busy with another request.")
	bob.expectNotSaw("Carol is requesting to trade")

	bob.do("accept")

	// Alice is already in a session
	alice.do("trade with carol")
	alice.expectSaw("You cannot start trading with Carol because you are busy with another request.")
	carol.expectNotSaw("Alice is requesting to trade")

	// A player in a trade session can't be offered a gift either
	carol.do("take potion")
	carol.expectSaw("You took Health Potion")
	carol.do("give potion to bob")
	carol.expectSaw("Bob is busy with another request.")

	// The session is unaffected
	alice.do("status")
	alice.expectSaw("You are trading with Bob.")
}

// SESSION

func TestTradeSwapCompletes(test *testing.T) {
	game, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	alice.expectSaw("You offered 10 Gold.")
	bob.expectSaw("Alice offered 10 Gold.")
	alice.do("offer sword")
	alice.expectSaw("You offered Iron Sword")
	bob.expectSaw("Alice offered Iron Sword")
	bob.do("offer 5 potion")
	bob.expectSaw("You offered 5 Health Potion")
	alice.expectSaw("Bob offered 5 Health Potion")

	alice.do("confirm")
	alice.expectSaw("You confirmed the trade.")
	bob.expectSaw("Alice confirmed the trade.")

	// Nothing has moved until both confirm
	alice.expectGold(100)

	bob.do("confirm")
	bob.expectSaw("You confirmed the trade.")
	bob.expectSaw("You got 10 Gold from Alice.")
	bob.expectSaw("You got Iron Sword")
	bob.expectSaw("Your trade with Alice is complete!")
	alice.expectSaw("You got 5 Health Potion")
	alice.expectSaw("Your trade with Bob is complete!")

	alice.expectGold(90)
	bob.expectGold(10)
	bob.expectInventoryHas("Iron Sword (")
	alice.do("look at sword in inventory")
	alice.expectSaw("There is no item called 'sword' in your inventory.")
	alice.expectInventoryHas("5 Health Potion")
	bob.expectInventoryHas("15 Health Potion")

	game.tick(1)
	alice.expectInventoryView("Gold", 90)
	bob.expectInventoryView("Gold", 10)

	// The session is over
	alice.do("offer gold")
	alice.expectSaw("offer is not a legal action.")
	bob.do("confirm")
	bob.expectSaw("confirm is not a legal action.")
}

func TestTradeOneSidedOffer(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	bob.do("confirm")
	alice.do("confirm")
	alice.expectSaw("You got nothing from Bob.")
	alice.expectSaw("Your trade with Bob is complete!")
	bob.expectSaw("You got 10 Gold from Alice.")

	alice.expectGold(90)
	bob.expectGold(10)
}

func TestTradeOfferAmounts(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	alice.expectSaw("You offered 10 Gold.")

	// Only what hasn't been offered yet can be added
	alice.do("offer 95 gold")
	alice.expectSaw("You only have 90 Gold left to offer.")

	// Offering more of an item adds to the same offer
	alice.do("offer all gold")
	alice.expectSaw("You offered 90 Gold.")
	alice.do("status")
	alice.expectSaw("Your offer: 100 Gold")

	alice.do("offer gold")
	alice.expectSaw("You have already offered 100 Gold.")

	refusals := []struct {
		command string
		message string
	}{
		{ "offer 2 sword", "You can only offer 1 Iron Sword" },
		{ "offer dragon", "There is no item called 'dragon' in your inventory." },
		{ "offer", "You must specify an item to offer." },
		{ "offer 0 sword", "You must offer at least 1 item." },
		{ "offer -3 sword", "You must offer at least 1 item." },
	}
	for _, refusal := range refusals {
		alice.do(refusal.command)
		alice.expectSaw(refusal.message)
		bob.expectNotSaw("Alice offered")
	}

	alice.do("status")
	alice.expectSaw("Your offer: 100 Gold")
}

func TestTradeWithdraw(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 50 gold")
	alice.do("offer sword")

	alice.do("withdraw 20 gold")
	alice.expectSaw("You withdrew 20 Gold from your offer.")
	bob.expectSaw("Alice withdrew 20 Gold from their offer.")
	alice.do("status")
	alice.expectSaw("Your offer: ")
	alice.expectSaw("Their offer: Nothing")

	alice.do("withdraw 40 gold")
	alice.expectSaw("You only offered 30 Gold.")

	alice.do("withdraw all gold")
	alice.expectSaw("You withdrew 30 Gold from your offer.")

	alice.do("withdraw gold")
	alice.expectSaw("There is no item called 'gold' in your offer.")
	alice.do("withdraw")
	alice.expectSaw("You must specify an item to withdraw.")
	alice.do("withdraw 0 sword")
	alice.expectSaw("You must withdraw at least 1 item.")
	alice.do("withdraw 2 sword")
	alice.expectSaw("You can only withdraw 1 Iron Sword")

	alice.do("withdraw sword")
	alice.expectSaw("You withdrew Iron Sword")
	alice.do("status")
	alice.expectSaw("Your offer: Nothing")

	// Withdrawn items don't move when the trade completes
	alice.do("confirm")
	bob.do("confirm")
	bob.expectSaw("Your trade with Alice is complete!")
	alice.expectGold(100)
	bob.expectGold(0)
	alice.expectInventoryHas("Iron Sword (")
}

func TestTradeStatus(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	bob.do("offer 3 potion")
	alice.do("confirm")

	alice.do("status")
	alice.expectSaw("You are trading with Bob.")
	alice.expectSaw("Your offer: 10 Gold")
	alice.expectSaw("Their offer: 3 Health Potion")
	alice.expectSaw("You have confirmed this trade.")
	alice.expectNotSaw("Bob has confirmed their trade.")

	bob.do("status")
	bob.expectSaw("You are trading with Alice.")
	bob.expectSaw("Your offer: 3 Health Potion")
	bob.expectSaw("Their offer: 10 Gold")
	bob.expectNotSaw("You have confirmed this trade.")
	bob.expectSaw("Alice has confirmed their trade.")
}

func TestTradeOfferChangeResetsConfirmation(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	alice.do("confirm")

	// Bob changing his offer clears Alice's confirmation, so his confirm doesn't complete the trade
	bob.do("offer 5 potion")
	bob.do("confirm")
	bob.expectNotSaw("complete")
	alice.expectNotSaw("complete")

	alice.do("status")
	alice.expectNotSaw("You have confirmed this trade.")
	alice.expectSaw("Bob has confirmed their trade.")

	// Withdrawing clears confirmations too
	alice.do("withdraw 5 gold")
	bob.do("status")
	bob.expectNotSaw("You have confirmed this trade.")

	alice.do("confirm")
	bob.do("confirm")
	bob.expectSaw("Your trade with Alice is complete!")
	alice.expectGold(95)
	bob.expectGold(5)
}

func TestTradeCancelledDuringSession(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	bob.do("offer 5 potion")
	alice.do("confirm")

	bob.do("cancel")
	bob.expectSaw("You cancelled the trade request.")
	alice.expectSaw("Bob cancelled the trade request.")

	alice.do("confirm")
	alice.expectSaw("confirm is not a legal action.")
	alice.expectGold(100)
	bob.expectGold(0)
	bob.expectInventoryHas("20 Health Potion")
}

// CANCELLATION AND VALIDATION

func TestTradeCancelledWhenPlayerLeavesRoom(test *testing.T) {
	game, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	bob.do("north")
	bob.expectSaw("Alley")

	game.tick(1)
	alice.expectSaw("Your trade session with Bob was cancelled because they are no longer here.")
	bob.expectSaw("Your trade session with Alice was cancelled because they are no longer here.")

	bob.do("south")
	bob.do("confirm")
	bob.expectSaw("confirm is not a legal action.")
	alice.expectGold(100)
}

func TestTradeCancelledWhenPlayerLogsOut(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	bob.do("logout")
	alice.expectSaw("Your trade session with Bob was cancelled because they logged out.")

	alice.do("confirm")
	alice.expectSaw("confirm is not a legal action.")

	// Logging back in doesn't bring the session back
	bob.login("Bob")
	bob.do("confirm")
	bob.expectSaw("confirm is not a legal action.")
	alice.expectGold(100)
}

func TestTradeCancelledWhenPlayerDisconnects(test *testing.T) {
	game, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.disconnect()

	// disconnect only collects the disconnecting client's messages, so Bob's arrive with the next step
	game.tick(1)
	bob.expectSaw("Your trade session with Alice was cancelled because they logged out.")

	bob.do("confirm")
	bob.expectSaw("confirm is not a legal action.")
}

func TestTradeRequestCancelledWhenRequesterLogsOut(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("trade with bob")
	alice.do("logout")
	bob.expectSaw("Your trade session with Alice was cancelled because they logged out.")

	bob.do("accept")
	bob.expectSaw("accept is not a legal action.")
}

func TestTradeCancelledWhenPlayerEntersCombat(test *testing.T) {
	_, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 10 gold")
	bob.do("attack dummy")
	alice.tickUntilSaw("Your trade session with Bob was cancelled because they are in combat.", 30)
	bob.expectSaw("Your trade session with Alice was cancelled because you are in combat.")

	alice.do("confirm")
	alice.expectSaw("confirm is not a legal action.")
	alice.expectGold(100)
}

func TestTradeOfferShrinksWhenItemDropped(test *testing.T) {
	game, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer 50 gold")
	alice.do("confirm")

	// Trading commands fall through to the normal ones
	alice.do("drop 60 gold")
	alice.expectSaw("You dropped 60 Gold.")

	game.tick(1)
	alice.expectSaw("One or more offered items has been removed from a player's inventory.")
	bob.expectSaw("One or more offered items has been removed from a player's inventory.")

	bob.do("status")
	bob.expectSaw("Their offer: 40 Gold")
	bob.expectNotSaw("Alice has confirmed their trade.")

	alice.do("confirm")
	bob.do("confirm")
	bob.expectSaw("You got 40 Gold from Alice.")
	alice.expectGold(0)
	bob.expectGold(40)
}

func TestTradeOfferRemovedWhenItemDropped(test *testing.T) {
	game, alice, bob := newTradeGame(test)
	startTrade(alice, bob)

	alice.do("offer sword")
	alice.do("drop sword")
	alice.expectSaw("You dropped Iron Sword.")

	game.tick(1)
	bob.expectSaw("One or more offered items has been removed from a player's inventory.")

	bob.do("status")
	bob.expectSaw("Their offer: Nothing")
}

func TestTradeRefusedWhenNoSpace(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("take anvil")
	alice.expectSaw("You took Anvil from the room.")
	bob.do("take anvil")
	bob.expectSaw("You took Anvil from the room.")

	startTrade(alice, bob)
	alice.do("offer anvil")
	alice.do("confirm")
	bob.do("confirm")
	bob.expectSaw("The trade could not complete because you don't have enough room in your inventory for Alice's offer.")
	alice.expectSaw("The trade could not complete because Bob doesn't have enough room in their inventory for your offer.")
	bob.expectNotSaw("You got")

	// Both confirmations are cleared, and the session goes on
	bob.do("status")
	bob.expectSaw("Their offer: Anvil")
	bob.expectNotSaw("You have confirmed this trade.")
	bob.expectNotSaw("Alice has confirmed their trade.")

	alice.expectInventoryHas("Anvil")
}

func TestTradeSwapFitsAfterGivingAway(test *testing.T) {
	_, alice, bob := newTradeGame(test)

	alice.do("take anvil")
	alice.expectSaw("You took Anvil from the room.")
	bob.do("take anvil")
	bob.expectSaw("You took Anvil from the room.")

	// Each inventory only has room for one Anvil, but each gives one away
	startTrade(alice, bob)
	alice.do("offer anvil")
	alice.do("offer 10 gold")
	bob.do("offer anvil")
	alice.do("confirm")
	bob.do("confirm")
	bob.expectSaw("Your trade with Alice is complete!")
	alice.expectSaw("Your trade with Bob is complete!")

	alice.expectInventoryHas("Anvil")
	bob.expectInventoryHas("Anvil")
	bob.expectGold(10)
}

// HELPERS

// Logs Alice and Bob, both human warriors, in to the Plaza. Alice picks up the 100 Gold and the Iron Sword, and Bob
// picks up 20 Health Potions
func newTradeGame(test *testing.T) (*testGame, *testClient, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/trade", 1)
	alice := game.connect("alice")
	alice.createCharacter("Alice", "human", "warrior")
	alice.login("Alice")
	bob := game.connect("bob")
	bob.createCharacter("Bob", "human", "warrior")
	bob.login("Bob")

	// Wait for the first update so that the NPCs spawn and the room's loot is filled
	game.tick(1)

	alice.do("take all gold")
	alice.expectSaw("You took 100 Gold from the room.")
	alice.do("take sword")
	alice.expectSaw("You took Iron Sword from the room.")
	bob.do("take 20 potion")
	bob.expectSaw("You took 20 Health Potion")

	return game, alice, bob
}

// Requester sends receiver a trade request, which receiver accepts
func startTrade(requester *testClient, receiver *testClient) {
	requester.testgame.t.Helper()

	requester.do("trade with " + receiver.key)
	receiver.do("accept")
	requester.expectSaw("accepted your trade request.")
}
