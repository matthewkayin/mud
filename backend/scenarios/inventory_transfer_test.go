package scenarios

import (
	"testing"
)

// Taking, putting, dropping and giving move all of the requested amount or nothing. A transfer that asks for more than
// the source has, or more than fits in the destination, is refused without moving anything. Uses testdata/give (see
// give_test.go)

func TestTakeMoreThanTheRoomHasIsRefused(test *testing.T) {
	_, alice, _ := newGiveGame(test)

	alice.do("take 60 potion")
	alice.expectSaw("There is only 50 Health Potion in the room.")
	alice.expectNotSaw("You took")
	alice.do("look at potion in inventory")
	alice.expectSaw("There is no item called 'potion' in your inventory.")
}

func TestTakeMoreThanFitsIsRefused(test *testing.T) {
	_, alice, _ := newGiveGame(test)

	// The Anvil and the Iron Sword leave room for 38 Health Potions
	alice.do("take anvil")
	alice.expectSaw("You took Anvil from the room.")

	alice.do("take 50 potion")
	alice.expectSaw("There is not enough space in your inventory for 50 Health Potion.")
	alice.expectNotSaw("You took")
	alice.do("look at potion in inventory")
	alice.expectSaw("There is no item called 'potion' in your inventory.")

	alice.do("take 38 potion")
	alice.expectSaw("You took 38 Health Potion from the room.")
	alice.expectInventoryHas("38 Health Potion")
}

func TestDropMoreThanYouHaveIsRefused(test *testing.T) {
	_, alice, _ := newGiveGame(test)

	alice.do("drop 200 gold")
	alice.expectSaw("There is only 100 Gold in your inventory.")
	alice.expectNotSaw("You dropped")
	alice.expectGold(100)
}
