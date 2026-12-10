package scenarios

import (
	"testing"
)

// In testdata/give, the Plaza (the start room) spawns a neutral Training Dummy (1000 HP, 1 damage, so combat never
// ends), and its loot is 100 Gold, an Iron Sword (doesn't stack), two Anvils (size 60 each, so a player's inventory of
// 100 only fits one) and 50 Health Potions (size 1, stack). The Alley (north) is empty.
//
// `give <item> to <player>` offers the item. The receiver answers `yes` or `no`, and the offer is cancelled when it times
// out, when either player leaves the room, logs out or is in combat, or when the giver no longer has the item.

func TestGiveStackAccepted(test *testing.T) {
	game, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	alice.expectSaw("You offered 10 Gold to Bob.")
	bob.expectSaw("Alice offered you 10 Gold. Type 'yes' to accept or 'no' to reject.")

	bob.do("yes")
	bob.expectSaw("You received 10 Gold.")
	alice.expectSaw("Bob accepted your gift.")

	// Both players' inventory views update on the next heartbeat
	game.tick(1)
	alice.expectInventoryView("Gold", 90)
	bob.expectInventoryView("Gold", 10)

	alice.expectGold(90)
	bob.expectGold(10)
}

func TestGiveNonStackingItemAccepted(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give sword to bob")
	alice.expectSaw("You offered Iron Sword to Bob.")
	bob.expectSaw("Alice offered you Iron Sword.")

	bob.do("yes")
	bob.expectSaw("You received Iron Sword.")
	alice.expectSaw("Bob accepted your gift.")

	bob.expectInventoryHas("Iron Sword (")
	alice.do("look at sword in inventory")
	alice.expectSaw("There is no item called 'sword' in your inventory.")
}

func TestGiveRejected(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	bob.do("no")
	bob.expectSaw("You rejected Alice's gift.")
	alice.expectSaw("Bob rejected your gift.")

	alice.expectGold(100)
	bob.expectGold(0)

	// The offer is over, so "yes" is an ordinary command again
	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	bob.expectGold(0)
}

func TestGiveRefusals(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	refusals := []struct {
		command string
		message string
	}{
		{ "give 2 sword to bob", "You can only give 1 Iron Sword at once." },
		{ "give 200 gold to bob", "There is only 100 Gold in your inventory." },
		{ "give dragon to bob", "There is no item called 'dragon' in your inventory." },
		{ "give gold to nobody", "No target in the room matches the name 'nobody'." },
		{ "give gold to self", "You can't give items to yourself." },
		{ "give gold to alice", "You can't give items to yourself." },
		{ "give gold", "Usage: give <item> to <target>" },
	}
	for _, refusal := range refusals {
		alice.do(refusal.command)
		alice.expectSaw(refusal.message)
		alice.expectNotSaw("You offered")
		bob.expectNotSaw("offered you")
	}

	// No offer is pending, for Bob or for Alice herself
	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	alice.do("yes")
	alice.expectSaw("yes is not a legal action.")
	alice.expectGold(100)
}

func TestGiveToBusyPlayer(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	alice.do("give sword to bob")
	alice.expectSaw("Bob is busy with another request.")
	bob.expectNotSaw("offered you")

	// The first offer still stands
	bob.do("yes")
	bob.expectSaw("You received 10 Gold.")
	bob.expectGold(10)
	alice.expectInventoryHas("Iron Sword (")
}

func TestGiveTimesOut(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	bob.tickUntilSaw("Your gift from Alice timed out.", 25)
	alice.expectSaw("Your gift to Bob timed out.")

	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	alice.expectGold(100)
	bob.expectGold(0)
}

func TestGiveCancelledWhenGiverLeavesRoom(test *testing.T) {
	game, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	alice.do("north")
	alice.expectSaw("Alley")

	game.tick(1)
	bob.expectSaw("Your gift from Alice was cancelled because they are no longer here.")
	alice.expectSaw("Your gift to Bob was cancelled because they are no longer here.")

	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	bob.expectGold(0)
	alice.expectGold(100)
}

func TestGiveCancelledWhenReceiverLeavesRoom(test *testing.T) {
	game, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	bob.do("north")
	bob.expectSaw("Alley")

	game.tick(1)
	bob.expectSaw("Your gift from Alice was cancelled because they are no longer here.")
	alice.expectSaw("Your gift to Bob was cancelled because they are no longer here.")

	bob.do("south")
	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	bob.expectGold(0)
	alice.expectGold(100)
}

func TestGiveCancelledWhenReceiverLogsOut(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	bob.do("logout")
	alice.expectSaw("Your gift to Bob was cancelled because they logged out.")

	// Logging back in doesn't bring the offer back
	bob.login("Bob")
	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	alice.expectGold(100)
}

func TestGiveCancelledWhenGiverLogsOut(test *testing.T) {
	game, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	alice.disconnect()

	game.tick(1)
	bob.expectSaw("Your gift from Alice was cancelled because they are no longer here.")

	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	bob.expectGold(0)
}

func TestGiveCancelledWhenReceiverEntersCombat(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	bob.do("attack dummy")
	bob.tickUntilSaw("Your gift from Alice was cancelled because you are in combat.", 30)
	alice.expectSaw("Your gift to Bob was cancelled because they are in combat.")

	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	bob.expectGold(0)
}

func TestGiveCancelledWhenGiverEntersCombat(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	alice.do("attack dummy")
	bob.tickUntilSaw("Your gift from Alice was cancelled because they are in combat.", 30)
	alice.expectSaw("Your gift to Bob was cancelled because you are in combat.")

	bob.do("yes")
	bob.expectSaw("yes is not a legal action.")
	bob.expectGold(0)
}

func TestGiveFailsWhenGiverNoLongerHasEnough(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 60 gold to bob")
	alice.do("drop 50 gold")
	alice.expectSaw("You dropped 50 Gold.")

	bob.do("yes")
	bob.expectSaw("You could not accept the gift because Alice no longer has it.")
	alice.expectNotSaw("accepted your gift")
	alice.expectGold(50)
	bob.expectGold(0)
}

func TestGiveFailsWhenGiverNoLongerHasItem(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give sword to bob")
	alice.do("drop sword")
	alice.expectSaw("You dropped Iron Sword.")

	bob.do("yes")
	bob.expectSaw("You could not accept the gift because Alice no longer has it.")
	bob.do("look at sword in inventory")
	bob.expectSaw("There is no item called 'sword' in your inventory.")
}

func TestGiveRefusedWhenReceiverHasNoSpace(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	bob.do("take anvil")
	bob.expectSaw("You took Anvil from the room.")
	alice.do("take anvil")
	alice.expectSaw("You took Anvil from the room.")

	alice.do("give anvil to bob")
	alice.expectSaw("There is not enough space in Bob's inventory for Anvil.")
	bob.expectNotSaw("offered you")
}

func TestGiveFailsWhenReceiverRunsOutOfSpace(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("take anvil")
	alice.do("give anvil to bob")
	bob.expectSaw("Alice offered you Anvil.")

	// Bob fills his inventory while the offer is pending
	bob.do("take anvil")
	bob.expectSaw("You took Anvil from the room.")

	bob.do("yes")
	bob.expectSaw("You could not accept the gift because you don't have enough space in your inventory.")
	alice.expectSaw("Bob could not accept your gift because they don't have enough space in their inventory.")
	alice.expectInventoryHas("Anvil")
}

// HELPERS

// Logs Alice and Bob, both human warriors, in to the Plaza. Alice picks up the 100 Gold and the Iron Sword
func newGiveGame(test *testing.T) (*testGame, *testClient, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/give", 1)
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

	return game, alice, bob
}

// Fails unless the inventory view the server last sent the client holds exactly amount of the item called name
func (client *testClient) expectInventoryView(name string, amount int32) {
	client.testgame.t.Helper()

	if client.lastInventory == nil {
		client.testgame.t.Fatalf("%s expected an inventory view with %d %s, but the server never sent one.", client.key, amount, name)
	}
	for _, item := range client.lastInventory.Items {
		if item.Name == name {
			if item.Amount != amount {
				client.testgame.t.Fatalf("%s expected an inventory view with %d %s, but it has %d.", client.key, amount, name, item.Amount)
			}
			return
		}
	}
	client.testgame.t.Fatalf("%s expected an inventory view with %d %s, but it has none.", client.key, amount, name)
}
