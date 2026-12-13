package scenarios

import (
	"testing"
)

// In testdata/item_reach, the Workshop (the start room) has 5 Whetstones and an Iron Sword on its floor, and a Tool
// Chest that holds an Iron Axe. The Hallway (north) is empty. The Whetstone is a consumable that targets an item
// (`use whetstone on <item> [in <location>]`). It accepts any item and says "The whetstone scrapes along the blade.", so
// whether it works only depends on whether its target is in the player's reach.
//
// Using an item resolves on the next update, when the game looks for the target item again. A player can reach the
// items in their inventory and equipment wherever they are, and the items on the floor and in the chests of the room
// they're in.

func TestUseOnItemInInventory(test *testing.T) {
	game, player := newItemReachGame(test)

	player.do("take sword")
	player.expectSaw("You took Iron Sword from the room.")

	player.do("use whetstone on sword in inventory")
	game.tick(1)
	player.expectSaw("Hero used Whetstone!")
	player.expectSaw("The whetstone scrapes along the blade.")
	player.expectNotSaw("But it failed!")
}

func TestUseOnEquippedItem(test *testing.T) {
	game, player := newItemReachGame(test)

	player.do("take sword")
	player.expectSaw("You took Iron Sword from the room.")
	player.do("equip sword in main hand")
	player.expectSaw("You equipped Iron Sword")

	player.do("look at sword in main hand")
	player.expectSawStartingWith("Iron Sword (")

	// The sword is no longer in the inventory, so the whetstone must find it in the player's equipment
	player.do("use whetstone on sword in main hand")
	game.tick(1)
	player.expectSaw("Hero used Whetstone!")
	player.expectSaw("The whetstone scrapes along the blade.")
	player.expectNotSaw("But it failed!")
}

func TestUseOnItemOnRoomFloor(test *testing.T) {
	game, player := newItemReachGame(test)

	player.do("use whetstone on sword in room")
	game.tick(1)
	player.expectSaw("Hero used Whetstone!")
	player.expectSaw("The whetstone scrapes along the blade.")
	player.expectNotSaw("But it failed!")
}

func TestUseOnItemInChest(test *testing.T) {
	game, player := newItemReachGame(test)

	player.do("use whetstone on axe in tool chest")
	game.tick(1)
	player.expectSaw("Hero used Whetstone!")
	player.expectSaw("The whetstone scrapes along the blade.")
	player.expectNotSaw("But it failed!")
}

func TestUseOnRoomFloorItemFailsAfterLeavingRoom(test *testing.T) {
	game, player := newItemReachGame(test)

	// The use resolves on the next update, after Hero has walked away from the sword
	player.do("use whetstone on sword in room")
	player.do("north")
	player.expectSaw("Hallway")
	game.tick(1)
	player.expectSaw("You couldn't use Whetstone because your target is gone.")
	player.expectNotSawAll("Hero used Whetstone!", "The whetstone scrapes along the blade.")

	player.do("look at sword in room")
	player.expectSaw("There is no item called 'sword' in the room.")

	// Back in the Workshop, the sword is in reach again
	player.do("south")
	player.expectSaw("Workshop")
	player.do("use whetstone on sword in room")
	game.tick(1)
	player.expectSaw("Hero used Whetstone!")
	player.expectSaw("The whetstone scrapes along the blade.")
}

func TestUseOnChestItemFailsAfterLeavingRoom(test *testing.T) {
	game, player := newItemReachGame(test)

	// The use resolves on the next update, after Hero has walked away from the chest
	player.do("use whetstone on axe in tool chest")
	player.do("north")
	player.expectSaw("Hallway")
	game.tick(1)
	player.expectSaw("You couldn't use Whetstone because your target is gone.")
	player.expectNotSawAll("Hero used Whetstone!", "The whetstone scrapes along the blade.")

	player.do("take axe from tool chest")
	player.expectSaw("No container in the room matches the name 'tool chest'.")

	// Back in the Workshop, the axe is in reach again
	player.do("south")
	player.expectSaw("Workshop")
	player.do("use whetstone on axe in tool chest")
	game.tick(1)
	player.expectSaw("Hero used Whetstone!")
	player.expectSaw("The whetstone scrapes along the blade.")
}

// HELPERS

// Logs Hero, a human warrior, in to the Workshop and picks up the Whetstones
func newItemReachGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/item_reach", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the room's loot is filled
	game.tick(1)

	player.do("take all whetstone")
	player.expectSaw("You took 5 Whetstone")

	return game, player
}
