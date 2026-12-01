package scenarios

import (
	"testing"
)

// The Pantry in testdata/conditions holds a Moldy Apple, which poisons whoever eats it for 10 updates, and an Antidote,
// which removes Poison. Poison deals 1 damage every 3 updates.

func TestConditionsAntidoteCuresPoison(test *testing.T) {
	game := newTestGame(test, "testdata/conditions", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the room's loot spawns
	game.tick(1)
	player.do("take all")
	player.expectSaw("You took")

	// Using an item resolves on the next update
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Hero has been poisoned!")

	// Poison deals damage over time
	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)
	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)

	player.do("use antidote")
	game.tick(1)
	player.expectSaw("Hero used Antidote!")
	player.expectSaw("Hero is no longer poisoned.")

	// Longer than the rest of the poison's duration, so any damage that continued would show up
	game.tick(10)
	player.expectNotSaw("damage from Poison")
}
